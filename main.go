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

	"github.com/fatih/color"
	"github.com/schollz/progressbar/v3"
)

type FileHash struct {
	Path string
	Hash string
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run main.go \"<path-to-src-directory>\" \"<path-to-dest-directory>\"")
		return
	}
	source := os.Args[1]
	dest := os.Args[2]
	sourceMap, err := handleFiles(source)
	if err != nil {
		color.Red(err.Error())
		return
	}
	destMap, err := handleFiles(dest)
	if err != nil {
		color.Red(err.Error())
		return
	}
	toCopy, toUpdate, toDelete := CompareScans(sourceMap, destMap)
	total := len(toCopy) + len(toUpdate) + len(toDelete)
	bar := progressbar.Default(int64(total))
	color.Green("[КОПИРОВАНИЕ]")
	for _, file := range toCopy {
		err = CopyFile(filepath.Join(source, file), filepath.Join(dest, file))
		bar.Add(1)
		if err != nil {
			color.Red(err.Error())
		}
	}
	color.Yellow("[ОБНОВЛЕНИЕ]")
	for _, file := range toUpdate {
		err = CopyFile(filepath.Join(source, file), filepath.Join(dest, file))
		bar.Add(1)
		if err != nil {
			color.Red(err.Error())
		}
	}
	color.Red("[УДАЛЕНИЕ]")
	for _, file := range toDelete {
		err = DeleteFile(filepath.Join(dest, file))
		bar.Add(1)
		if err != nil {
			color.Red(err.Error())
		}
	}

}

func handleFiles(path string) (map[string]string, error) {
	result := make(map[string]string)
	files, err := ListFiles(path)
	if err != nil {
		fmt.Printf("Error listing files: %s\n", err)
		return nil, err
	}
	tasks := make(chan string, 10)
	results := make(chan FileHash, 10)
	var wg sync.WaitGroup
	for i := 0; i < runtime.NumCPU(); i++ {
		wg.Add(1)
		go func() {
			for task := range tasks {
				hash, _ := HashFile(filepath.Join(path, task))
				results <- FileHash{task, hash}
			}
			wg.Done()
		}()
	}
	var readerWg sync.WaitGroup
	readerWg.Add(1)
	go func() {
		defer readerWg.Done()
		for hash := range results {
			result[hash.Path] = hash.Hash
		}
	}()
	for _, file := range files {
		tasks <- file
	}
	close(tasks)
	wg.Wait()
	close(results)
	readerWg.Wait()
	return result, nil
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

func CompareScans(source, dest map[string]string) (toCopy, toUpdate, toDelete []string) {
	toCopy = make([]string, 0)
	toUpdate = make([]string, 0)
	toDelete = make([]string, 0)
	for key, srcHash := range source {
		if destHash, exists := dest[key]; !exists {
			toCopy = append(toCopy, key)
		} else if srcHash != destHash {
			toUpdate = append(toUpdate, key)
		}
	}
	for key, _ := range dest {
		if _, exists := source[key]; !exists {
			toDelete = append(toDelete, key)
		}
	}
	return toCopy, toUpdate, toDelete
}

func CopyFile(src, dest string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()
	if err = os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}
	dstFile, err := os.Create(dest)
	defer dstFile.Close()
	_, err = io.Copy(dstFile, srcFile)
	if err != nil {
		return err
	}
	return nil
}

func DeleteFile(path string) error {
	return os.Remove(path)
}
