package validation

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func Validate(src, dest string) error {
	info, err := os.Stat(src)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%q does not exist", src)
		}
		return err
	}
	if !info.IsDir() {
		return errors.New("source is not a directory")
	}

	src, err = normalize(src)
	if err != nil {
		return err
	}
	dest, err = normalize(dest)
	if err != nil {
		return err
	}

	if destInfo, err := os.Stat(dest); err == nil {
		if !destInfo.IsDir() {
			return errors.New("destination is not a directory")
		}
		if srcInfo, err := os.Stat(src); err == nil && os.SameFile(srcInfo, destInfo) {
			return errors.New("source and destination cannot be the same")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	if samePath(src, dest) {
		return errors.New("source and destination cannot be the same")
	}
	if isSubDir(src, dest) {
		return errors.New("destination cannot be inside source")
	}
	if isSubDir(dest, src) {
		return errors.New("source cannot be inside destination")
	}
	return nil
}

func samePath(a, b string) bool {
	a = filepath.Clean(a)
	b = filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func isSubDir(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	if rel == "." {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func normalize(p string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved, nil
	}
	var tail []string
	current := abs
	for {
		parent := filepath.Dir(current)
		if parent == current {
			return abs, nil
		}
		tail = append([]string{filepath.Base(current)}, tail...)
		current = parent
		if resolved, err := filepath.EvalSymlinks(current); err == nil {
			parts := append([]string{resolved}, tail...)
			return filepath.Join(parts...), nil
		}
	}
}
