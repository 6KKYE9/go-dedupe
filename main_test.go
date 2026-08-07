package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGroupDuplicates(t *testing.T) {
	dir := t.TempDir()
	// 两个内容相同，一个不同
	os.WriteFile(filepath.Join(dir, "a"), []byte("same"), 0644)
	os.WriteFile(filepath.Join(dir, "b"), []byte("same"), 0644)
	os.WriteFile(filepath.Join(dir, "c"), []byte("other"), 0644)

	groups, _ := groupDuplicates([]string{
		filepath.Join(dir, "a"),
		filepath.Join(dir, "b"),
		filepath.Join(dir, "c"),
	})
	if len(groups) != 1 {
		t.Fatalf("期望 1 组重复，实际 %d", len(groups))
	}
	if len(groups[0]) != 2 {
		t.Fatalf("该组应有 2 个文件，实际 %d", len(groups[0]))
	}
}

func TestGroupDuplicatesMissing(t *testing.T) {
	_, skipped := groupDuplicates([]string{"不存在的文件"})
	if len(skipped) != 1 {
		t.Fatal("缺失文件应被记录为跳过")
	}
}
