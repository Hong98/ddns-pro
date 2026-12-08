// Based on https://github.com/creativeprojects/go-selfupdate/blob/v1.1.1/release.go

package update

import "github.com/Hong98/ddns-pro/util/semver"

// Latest 表示当前操作系统和架构的最新 release asset。
type Latest struct {
	//Name 是 asset 的文件名
	Name string
	// URL 是 release 上传文件的 URL
	URL string
	// ChecksumURL 是 checksums.txt 的 URL
	ChecksumURL string
	// version 是解析后的 *Version
	Version *semver.Version
}

func newLatest(asset *Asset, checksumURL string, ver *semver.Version) *Latest {
	latest := &Latest{
		Name:        asset.name,
		URL:         asset.url,
		ChecksumURL: checksumURL,
		Version:     ver,
	}

	return latest
}
