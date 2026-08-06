package main

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	// 造一段假“图片”数据，编码再解码应能还原
	orig := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 1, 2, 3, 4}
	enc := base64.StdEncoding.EncodeToString(orig)

	// 模拟解码分支：直接走解码逻辑
	dir := t.TempDir()
	txtPath := filepath.Join(dir, "t.txt")
	os.WriteFile(txtPath, []byte(enc), 0644)

	data, err := base64.StdEncoding.DecodeString(trimSpace(enc))
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != len(orig) {
		t.Fatalf("长度不等: %d vs %d", len(data), len(orig))
	}
	for i := range orig {
		if data[i] != orig[i] {
			t.Fatalf("第 %d 字节还原错", i)
		}
	}
}

func TestIndexBase64(t *testing.T) {
	s := "data:image/png;base64,ABCDEF"
	if i := indexBase64(s); i != len("data:image/png;base64,") {
		t.Fatalf("定位前缀失败: %d", i)
	}
	if i := indexBase64("没有前缀"); i != -1 {
		t.Fatalf("无前缀应返回 -1，实际 %d", i)
	}
}
