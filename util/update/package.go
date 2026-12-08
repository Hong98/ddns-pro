package update

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"runtime"
	"strings"

	"github.com/Hong98/ddns-pro/util"
	"github.com/Hong98/ddns-pro/util/semver"
)

const maxUpdateDownloadBytes int64 = 100 << 20 // 100 MB

// Self 更新 ddns-pro 到最新版本（如果可用）。
func Self(version string) {
	// 如果不为语义化版本立即退出
	v, err := semver.NewVersion(version)
	if err != nil {
		log.Printf("Cannot update because: %v", err)
		return
	}

	latest, found, err := detectLatest("Hong98/ddns-pro")
	if err != nil {
		log.Printf("Error happened when detecting latest version: %v", err)
		return
	}
	if !found {
		log.Printf("Cannot find any release for %s/%s", runtime.GOOS, runtime.GOARCH)
		return
	}
	if v.GreaterThanOrEqual(latest.Version) {
		log.Printf("Current version (%s) is the latest", version)
		return
	}

	exe, err := os.Executable()
	if err != nil {
		log.Printf("Cannot find executable path: %v", err)
		return
	}

	if err = to(latest.URL, latest.ChecksumURL, latest.Name, exe); err != nil {
		log.Printf("Error happened when updating binary: %v", err)
		return
	}

	log.Printf("Success update to v%s", latest.Version.String())
}

// to 从 assetURL 下载可执行文件，校验 SHA-256 后替换当前的可执行文件。
func to(assetURL, checksumURL, assetFileName, cmdPath string) error {
	if checksumURL == "" {
		return errors.New("release does not provide checksums.txt for verification")
	}

	expectedHex, err := fetchExpectedSHA256(checksumURL, assetFileName)
	if err != nil {
		return err
	}

	src, err := downloadAssetFromURL(assetURL)
	if err != nil {
		return err
	}
	defer src.Close()

	assetBytes, err := io.ReadAll(io.LimitReader(src, maxUpdateDownloadBytes+1))
	if err != nil {
		return err
	}
	if int64(len(assetBytes)) > maxUpdateDownloadBytes {
		return fmt.Errorf("downloaded asset exceeds %d bytes limit", maxUpdateDownloadBytes)
	}

	sum := sha256.Sum256(assetBytes)
	actualHex := hex.EncodeToString(sum[:])
	if !strings.EqualFold(actualHex, expectedHex) {
		return fmt.Errorf("checksum mismatch for %s: got %s, want %s", assetFileName, actualHex, expectedHex)
	}

	return decompressAndUpdate(bytes.NewReader(assetBytes), assetFileName, cmdPath)
}

func fetchExpectedSHA256(checksumURL, assetFileName string) (string, error) {
	rc, err := downloadAssetFromURL(checksumURL)
	if err != nil {
		return "", fmt.Errorf("failed to download checksums: %w", err)
	}
	defer rc.Close()

	data, err := util.ReadLimitedBody(rc)
	if err != nil {
		return "", fmt.Errorf("failed to read checksums: %w", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[1] == assetFileName {
			return fields[0], nil
		}
	}
	return "", fmt.Errorf("checksum for %s not found in checksums.txt", assetFileName)
}

func downloadAssetFromURL(assetURL string) (rc io.ReadCloser, err error) {
	scheme, ok := util.ValidateOutboundURL(assetURL, false)
	if !ok || scheme != "https" {
		return nil, fmt.Errorf("disallowed update URL: %s", util.SanitizeURLForLog(assetURL))
	}
	client := *util.CreateHTTPClient()
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if err := util.SafeCheckRedirect(req, via); err != nil {
			return err
		}
		if req.URL == nil || !strings.EqualFold(req.URL.Scheme, "https") {
			return errors.New("disallowed non-HTTPS redirect during update")
		}
		return nil
	}
	resp, err := client.Get(assetURL)
	if err != nil {
		return nil, fmt.Errorf("could not download release from %s: %v", util.SanitizeURLForLog(assetURL), util.SanitizeError(err))
	}
	if resp.StatusCode >= 300 {
		resp.Body.Close()
		return nil, fmt.Errorf("could not download release from %s. Response code: %d", util.SanitizeURLForLog(assetURL), resp.StatusCode)
	}

	return resp.Body, nil
}
