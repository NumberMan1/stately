package wal

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// WALEntry 代表一条将要写入日志的记录。
type WALEntry struct {
	Timestamp time.Time `json:"timestamp"`
	FromState any       `json:"from_state"`
	ToState   any       `json:"to_state"`
	Event     any       `json:"event"`
}

// WriteAheadLog 结构负责管理日志文件。
type WriteAheadLog struct {
	file *os.File
}

// NewWriteAheadLog 创建一个新的 WAL 实例。
func NewWriteAheadLog(filePath string) (*WriteAheadLog, error) {
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open WAL file '%s': %w", filePath, err)
	}
	return &WriteAheadLog{file: file}, nil
}

// WriteEntry 将一条转换记录序列化为 JSON 并写入日志文件。
func (w *WriteAheadLog) WriteEntry(from any, to any, event any) error {
	entry := WALEntry{
		Timestamp: time.Now().UTC(),
		FromState: from,
		ToState:   to,
		Event:     event,
	}

	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("failed to marshal WAL entry: %w", err)
	}

	if _, err := w.file.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("failed to write to WAL file: %w", err)
	}

	// 调用 Sync() 确保数据被真正刷新到磁盘，这是实现可靠性的关键。
	if err := w.file.Sync(); err != nil {
		return fmt.Errorf("failed to sync WAL file to disk: %w", err)
	}

	return nil
}

// Close 关闭文件句柄。
func (w *WriteAheadLog) Close() error {
	return w.file.Close()
}
