package wal

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// TestNewWriteAheadLog 测试 WAL 文件的创建。
func TestNewWriteAheadLog(t *testing.T) {
	// 案例 1: 成功创建
	tmpfile, err := os.CreateTemp("", "wal_test_*.log")
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	wal, err := NewWriteAheadLog(tmpfile.Name())
	if err != nil {
		t.Fatalf("预期 NewWriteAheadLog 不会出错, 但得到 %v", err)
	}
	if wal == nil || wal.file == nil {
		t.Fatal("预期得到一个有效的 WriteAheadLog 实例, 但得到 nil")
	}
	wal.Close()

	// 案例 2: 无效路径 (尝试在目录上创建)
	_, err = NewWriteAheadLog(os.TempDir())
	if err == nil {
		t.Fatal("预期在目录路径上创建 WAL 时会出错, 但没有得到错误")
	}
}

// TestWriteEntry 测试向 WAL 写入单个条目。
func TestWriteEntry(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "wal_test_*.log")
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}
	filePath := tmpfile.Name()
	defer os.Remove(filePath)

	wal, err := NewWriteAheadLog(filePath)
	if err != nil {
		t.Fatalf("创建 WAL 失败: %v", err)
	}

	from, to, event := "StateA", "StateB", "Event1"
	err = wal.WriteEntry(from, to, event)
	if err != nil {
		t.Fatalf("WriteEntry 失败: %v", err)
	}
	wal.Close()

	// 验证文件内容
	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("读取 WAL 文件失败: %v", err)
	}

	if len(content) == 0 {
		t.Fatal("写入后 WAL 文件为空")
	}

	var entry WALEntry
	// 内容末尾有一个换行符, 在反序列化之前需要修剪它
	err = json.Unmarshal([]byte(strings.TrimSpace(string(content))), &entry)
	if err != nil {
		t.Fatalf("从文件反序列化 WAL 条目失败: %v", err)
	}

	if entry.FromState != from || entry.ToState != to || entry.Event != event {
		t.Errorf("条目内容不匹配。得到 %+v, 想要 from=%s, to=%s, event=%s", entry, from, to, event)
	}
}

// TestMultipleWriteEntries 测试写入多个条目以确保追加模式正常工作。
func TestMultipleWriteEntries(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "wal_test_*.log")
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}
	filePath := tmpfile.Name()
	defer os.Remove(filePath)

	wal, err := NewWriteAheadLog(filePath)
	if err != nil {
		t.Fatalf("创建 WAL 失败: %v", err)
	}

	// 写入第一个条目
	wal.WriteEntry("A", "B", "E1")
	// 写入第二个条目
	wal.WriteEntry("B", "C", "E2")
	wal.Close()

	// 验证文件内容
	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("读取 WAL 文件失败: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	if len(lines) != 2 {
		t.Fatalf("预期 WAL 文件中有 2 行, 但得到 %d", len(lines))
	}

	var entry1, entry2 WALEntry
	json.Unmarshal([]byte(lines[0]), &entry1)
	json.Unmarshal([]byte(lines[1]), &entry2)

	if entry1.FromState != "A" || entry2.FromState != "B" {
		t.Error("多次写入的内容不正确")
	}
}
