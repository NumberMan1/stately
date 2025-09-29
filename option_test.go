package stately

import (
	"os"
	"testing"
)

func TestWithWAL_Successful(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "wal_test_*.log")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name()) // 清理临时文件

	transitions := []Transition{{From: "A", Event: "E1", To: "B"}}
	sm, err := NewStateMachine("A", transitions, WithWAL(tmpfile.Name()))

	if err != nil {
		t.Fatalf("NewStateMachine with WAL option failed: %v", err)
	}
	if sm.wal == nil {
		t.Fatal("expected state machine's wal field to be non-nil")
	}

	err = sm.ProcessEvent("E1")
	if err != nil {
		t.Fatalf("ProcessEvent with WAL failed: %v", err)
	}

	sm.Close()

	info, err := tmpfile.Stat()
	if err != nil {
		t.Fatalf("failed to stat temp file: %v", err)
	}
	if info.Size() == 0 {
		t.Error("expected WAL file to have content, but it was empty")
	}
}

func TestWithWAL_FileError(t *testing.T) {
	// 提供一个无效的路径（例如，一个目录）
	_, err := NewStateMachine("A", []Transition{}, WithWAL(os.TempDir()))
	if err == nil {
		t.Fatal("expected an error when creating WAL with a directory path, but got nil")
	}
}
