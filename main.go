// go-dedupe 按内容 SHA-256 找出重复文件，列出每组重复项。
// 给定若干文件路径，输出内容相同的文件分组。
package main

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"io"
	"os"
)

// hashFile 计算文件内容的 SHA-256 十六进制串。
func hashFile(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// groupDuplicates 把内容相同的文件路径归到一组，只返回多于一个的组。
func groupDuplicates(files []string) ([][]string, []string) {
	sums := map[string][]string{}
	var skipped []string
	for _, p := range files {
		h, err := hashFile(p)
		if err != nil {
			skipped = append(skipped, p)
			continue
		}
		sums[h] = append(sums[h], p)
	}
	var groups [][]string
	for _, ps := range sums {
		if len(ps) > 1 {
			groups = append(groups, ps)
		}
	}
	return groups, skipped
}

func main() {
	flag.Parse()
	files := flag.Args()
	if len(files) < 2 {
		fmt.Fprintln(os.Stderr, "用法: go-dedupe <文件1> <文件2> ...")
		os.Exit(1)
	}
	groups, skipped := groupDuplicates(files)
	for _, p := range skipped {
		fmt.Fprintf(os.Stderr, "跳过 %s\n", p)
	}
	for i, ps := range groups {
		fmt.Printf("重复组 #%d:\n", i+1)
		for _, p := range ps {
			fmt.Printf("  %s\n", p)
		}
	}
	if len(groups) == 0 {
		fmt.Println("未发现重复文件")
	}
}
