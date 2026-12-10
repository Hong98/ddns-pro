package web

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
)

// MemoryLogs 内存中的日志
type MemoryLogs struct {
	mu     sync.RWMutex
	MaxNum int      // 保存最大条数
	Logs   []string // 日志
}

func (mlogs *MemoryLogs) Write(p []byte) (n int, err error) {
	mlogs.mu.Lock()
	defer mlogs.mu.Unlock()

	mlogs.Logs = append(mlogs.Logs, string(p))
	// 处理日志数量
	if len(mlogs.Logs) > mlogs.MaxNum {
		mlogs.Logs = mlogs.Logs[len(mlogs.Logs)-mlogs.MaxNum:]
	}
	return len(p), nil
}

func (mlogs *MemoryLogs) snapshot() []string {
	mlogs.mu.RLock()
	defer mlogs.mu.RUnlock()

	cp := make([]string, len(mlogs.Logs))
	copy(cp, mlogs.Logs)
	return cp
}

func (mlogs *MemoryLogs) clear() {
	mlogs.mu.Lock()
	defer mlogs.mu.Unlock()

	mlogs.Logs = mlogs.Logs[:0]
}

var mlogs = &MemoryLogs{MaxNum: 300}

// 初始化日志
func init() {
	log.SetOutput(io.MultiWriter(mlogs, os.Stdout))
	// log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
}

// Logs web
func Logs(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	logs, _ := json.Marshal(mlogs.snapshot())
	writer.Write(logs)
}

// ClearLog
func ClearLog(writer http.ResponseWriter, request *http.Request) {
	mlogs.clear()
	returnOK(writer, "ok", nil)
}
