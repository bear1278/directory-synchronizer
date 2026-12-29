package scan

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"golang.org/x/sync/errgroup"
)

const (
	workers = 4
)

type Task struct {
	IsSource bool
	Dir      string
	Path     string
	Hash     string
}

func Scan(ctx context.Context, source, dest string) (map[string]string, map[string]string, error) {
	tasks := make(chan Task, 10)
	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		defer close(tasks)
		if err := listFiles(ctx, source, true, tasks); err != nil {
			return fmt.Errorf("scan source %q: %w", source, err)
		}
		if err := listFiles(ctx, dest, false, tasks); err != nil {
			return fmt.Errorf("scan destination %q: %w", dest, err)
		}
		return nil
	})
	hashes := make(chan Task, 10)
	sourceMap := make(map[string]string)
	destMap := make(map[string]string)
	hashFiles(ctx, tasks, hashes, g)
	go func() { // закрытие канала после завершения всех воркеров
		_ = g.Wait()
		close(hashes)
	}()
	for h := range hashes {
		if h.IsSource {
			sourceMap[h.Path] = h.Hash
		} else {
			destMap[h.Path] = h.Hash
		}
	}
	if err := g.Wait(); err != nil {
		return nil, nil, fmt.Errorf("error : %w", err)
	}
	return sourceMap, destMap, nil
}

func listFiles(ctx context.Context, rootPath string, isSource bool, tasks chan Task) error {
	return filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			relPath, err := filepath.Rel(rootPath, path)
			if err != nil {
				return err
			}
			select {
			case tasks <- Task{
				IsSource: isSource,
				Dir:      rootPath,
				Path:     relPath,
			}:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	})
}

func hashFiles(ctx context.Context, tasks, results chan Task, g *errgroup.Group) {
	for i := 0; i < workers; i++ {
		g.Go(func() error {
			for task := range tasks {
				hash, err := hashFile(filepath.Join(task.Dir, task.Path))
				if err != nil {
					return fmt.Errorf("hash file %q: %w", filepath.Join(task.Dir, task.Path), err)
				}
				task.Hash = hash
				select {
				case results <- task:
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			return nil
		})
	}
}

func hashFile(filePath string) (result string, err error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()
	hasher := sha256.New()
	if _, err = io.Copy(hasher, file); err != nil {
		return "", err
	}
	bytes := hasher.Sum(nil)
	return hex.EncodeToString(bytes), nil
}
