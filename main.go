package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: code-compressor <file>")
		return
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	original := 0
	compressed := 0
	removed := 0
	for scanner.Scan() {
		line := scanner.Text()
		original += len(line)
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") {
			removed++
			continue
		}
		compressed += len(trimmed)
	}
	fmt.Println("Code Compressor Report")
	fmt.Println("======================")
	fmt.Printf("Original size:    %d bytes\n", original)
	fmt.Printf("Compressed size:  %d bytes\n", compressed)
	fmt.Printf("Lines removed:    %d (blanks/comments)\n", removed)
	if original > 0 {
		fmt.Printf("Compression:      %.1f%%\n", float64(compressed)/float64(original)*100)
	}
}