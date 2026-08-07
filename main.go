package main

import (
	"encoding/base64"
	"flag"
	"fmt"
	"os"
	"strings"
)

// 把文件转成一段 base64 文本（图片、任意二进制都行），反过来也能还原
func main() {
	decode := flag.Bool("d", false, "解码：把 base64 文本还原成文件")
	urlSafe := flag.Bool("url", false, "用 URL-safe 字母表（把 +/ 换成 -_，方便放 URL）")
	line := flag.Int("line", 0, "每多少字符换一行（0 表示不换行）")
	outPath := flag.String("o", "", "编码时把 base64 结果写到这个文件；不给就打到标准输出")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "用法: go-b64img 文件   或   go-b64img -d 文本.txt 输出文件")
		os.Exit(2)
	}

	enc := base64.StdEncoding
	if *urlSafe {
		enc = base64.URLEncoding
	}

	if *decode {
		txt, err := os.ReadFile(args[0])
		if err != nil {
			fmt.Printf("读文本失败: %v\n", err)
			os.Exit(1)
		}
		// 容忍 data:image/...;base64, 这种前缀，并自动判断 URL-safe
		s := string(txt)
		if i := indexBase64(s); i >= 0 {
			s = s[i:]
		}
		s = strings.TrimSpace(s)
		dec := enc
		if strings.ContainsAny(s, "-_") && !strings.ContainsAny(s, "+/") {
			dec = base64.URLEncoding
		}
		data, err := dec.DecodeString(strings.ReplaceAll(s, "\n", ""))
		if err != nil {
			fmt.Printf("base64 解码失败: %v\n", err)
			os.Exit(1)
		}
		out := "out.bin"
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

	var b strings.Builder
	for _, path := range args {
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Printf("%s: 读不到 (%v)\n", path, err)
			continue
		}
		encStr := enc.EncodeToString(data)
		if *line > 0 {
			encStr = wrapAt(encStr, *line)
		}
		b.WriteString("== ")
		b.WriteString(path)
		b.WriteString(" ==\n")
		b.WriteString(encStr)
		b.WriteByte('\n')
	}
	result := b.String()
	if *outPath != "" {
		if err := os.WriteFile(*outPath, []byte(result), 0644); err != nil {
			fmt.Printf("写文件失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("已写出 %s\n", *outPath)
		return
	}
	fmt.Print(result)
}

// wrapAt 每隔 n 个字符插一个换行
func wrapAt(s string, n int) string {
	var b strings.Builder
	for i, r := range s {
		if i > 0 && i%n == 0 {
			b.WriteByte('\n')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func indexBase64(s string) int {
	const marker = "base64,"
	i := strings.Index(s, marker)
	if i < 0 {
		return -1
	}
	return i + len(marker)
}
