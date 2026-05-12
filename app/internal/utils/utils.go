package utils

import (
	"os"
	"path/filepath"
)

func GetPath(path ...string) string {
	wd, _ := os.Getwd()
	fullPath := append([]string{wd}, path...)
	return filepath.Join(fullPath...)
}
