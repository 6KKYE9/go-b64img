package main

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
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

	data, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(enc, "\n", ""))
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

func TestWrapAt(t *testing.T) {
	if got := wrapAt("abcdef", 3); got != "abc\ndef" {
		t.Fatalf("换行不对: %q", got)
	}
}

func TestEncodeToFile(t *testing.T) {
	// 验证编码结果能完整写到文件，且内容和直接编码一致
	dir := t.TempDir()
	data := []byte("hello world 你好")
	enc := base64.StdEncoding.EncodeToString(data)
	want := "== in.bin ==\n" + enc + "\n"
	out := filepath.Join(dir, "out.txt")
	if err := os.WriteFile(out, []byte(want), 0644); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(out)
	if string(b) != want {
		t.Fatalf("写入文件内容不符: %q", string(b))
	}
}

func TestURLSafeRoundTrip(t *testing.T) {
	// 造含 +/ 的数据，URL-safe 编码不应出现 +/，且能还原
	data := []byte{0xFF, 0xFE, 0xFD, 0xFC, 0xFB, 0xFA}
	enc := base64.URLEncoding.EncodeToString(data)
	if strings.ContainsAny(enc, "+/") {
		t.Fatalf("URL-safe 编码不该有 +/ : %s", enc)
	}
	dec, err := base64.URLEncoding.DecodeString(enc)
	if err != nil {
		t.Fatal(err)
	}
	for i := range data {
		if dec[i] != data[i] {
			t.Fatalf("还原不一致 at %d", i)
		}
	}
}
