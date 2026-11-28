// Package prompts menyimpan system prompt per mode yang di-embed ke binary.
package prompts

import (
	"embed"
	"fmt"
)

//go:embed *.md
var files embed.FS

// Get mengembalikan isi prompt untuk mode tertentu.
func Get(mode string) (string, error) {
	content, err := files.ReadFile(mode + ".md")
	if err != nil {
		return "", fmt.Errorf("prompts: baca %s: %w", mode, err)
	}
	return string(content), nil
}
