package stately

import (
	"fmt"
	// 修正 #1：更新为正确的导入路径
	"github.com/NumberMan1/stately/internal/wal"
)

// walWriter 是一个内部接口，用于解耦 StateMachine 和具体的 WAL 实现。
type walWriter interface {
	// 修正 #2：将方法签名中的类型改为 any，以匹配 wal.go 中的实现
	WriteEntry(from any, to any, event any) error
	Close() error
}

// Option 是一个函数类型，用于配置 StateMachine。
type Option func(*StateMachine) error

// WithWAL 是一个选项函数，用于为状态机启用预写日志（WAL）功能。
// 传入的 filePath 是日志文件的路径。
func WithWAL(filePath string) Option {
	return func(sm *StateMachine) error {
		walInstance, err := wal.NewWriteAheadLog(filePath)
		if err != nil {
			return fmt.Errorf("failed to initialize WAL: %w", err)
		}
		// 现在 walInstance 完美符合 walWriter 接口，可以成功赋值
		sm.wal = walInstance
		return nil
	}
}
