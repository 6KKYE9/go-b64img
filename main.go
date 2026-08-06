package main

import (
	"encoding/base64"
	"flag"
	"fmt"
	"os"
	"strings"
)

// 把图片文件转成一段 base64 文本（方便贴进 HTML/JSON）
// 反过来也能把 base64 文本还原成图片文件
func main() {
	decode := flag.Bool("d", false, "解码：把 base64 文本还原成图片文件")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "用法: go-b64img 图片.png   或   go-b64img -d 文本.txt 输出.png")
		os.Exit(2)
	}

	if *decode {
		txt, err := os.ReadFile(args[0])
		if err != nil {
			fmt.Printf("读文本失败: %v\n", err)
			os.Exit(1)
		}
		// 容忍 data:image/...;base64, 这种前缀
		s := string(txt)
		if i := indexBase64(s); i >= 0 {
			s = s[i:]
		}
		data, err := base64.StdEncoding.DecodeString(trimSpace(s))
		if err != nil {
			fmt.Printf("base64 解码失败: %v\n", err)
			os.Exit(1)
		}
		out := "out.png"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, data, 0644); err != nil {
			fmt.Printf("写文件失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("已写出 %s (%d 字节)\n", out, len(data))
		return
	}

	for _, path := range args {
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Printf("%s: 读不到 (%v)\n", path, err)
			continue
		}
		enc := base64.StdEncoding.EncodeToString(data)
		fmt.Printf("== %s ==\n%s\n", path, enc)
	}
}

func indexBase64(s string) int {
	const marker = "base64,"
	i := strings.Index(s, marker)
	if i < 0 {
		return -1
	}
	return i + len(marker)
}

func trimSpace(s string) string {
	return strings.TrimSpace(s)
}
