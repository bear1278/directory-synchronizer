package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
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
		hash, err := HashFile(filepath.Join(path, file))
		if err != nil {
			fmt.Printf("Error hashing file %s: %s\n", file, err)
		} else {
			fmt.Printf("%s: %s\n", file, hash)
		}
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

func HashFile(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hasher := sha256.New()
	if _, err = io.Copy(hasher, file); err != nil {
		return "", err
	}
	result := hasher.Sum(nil)
	return hex.EncodeToString(result), nil
}
