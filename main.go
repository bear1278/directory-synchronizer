package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go \"<path-to-directory>\"")
		return
	}
	path := os.Args[1]
	result, err := ListFiles(path)
	if err != nil {
		fmt.Printf("Error listing files: %s\n", err)
		return
	}
	for _, file := range result {
		fmt.Printf("%s\n", file)
	}
}

func ListFiles(rootPath string) ([]string, error) {
	result := make([]string, 0)
	err := filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			relPath, err := filepath.Rel(rootPath, path)
			if err != nil {
				return err
			}
			result = append(result, relPath)
		}
		return nil
	})
	return result, err
}
