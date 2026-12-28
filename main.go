package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

type FileHash struct {
	Path string
	Hash string
}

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
	tasks := make(chan string, 10)
	results := make(chan FileHash, 10)
	var wg sync.WaitGroup
	for i := 0; i < runtime.NumCPU(); i++ {
		wg.Add(1)
		go func() {
			for task := range tasks {
				hash, err := HashFile(task)
				if err == nil {
					results <- FileHash{task, hash}
				}
			}
			wg.Done()
		}()
	}
	var readerWg sync.WaitGroup
	readerWg.Add(1)
	go func() {
		defer readerWg.Done()
		for hash := range results {
			fmt.Printf("%s: %s\n", hash.Path, hash.Hash)
		}
	}()
	for _, file := range result {
		tasks <- filepath.Join(path, file)
	}
	close(tasks)

	wg.Wait()
	close(results)
	readerWg.Wait()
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
