package synchronize

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/fatih/color"
	"github.com/schollz/progressbar/v3"
)

func Synchronize(toCopy, toUpdate, toDelete []string, source, dest string) []error {
	total := len(toCopy) + len(toUpdate) + len(toDelete)
	if total == 0 {
		color.Green("Everything is up-to-date")
		return nil
	}
	errList := make([]error, 0)
	bar := progressbar.Default(int64(total))
	if len(toCopy) > 0 {
		color.Green("[COPYING]")
		errList = append(errList, process(toCopy, bar, func(file string) error {
			return CopyFile(filepath.Join(source, file), filepath.Join(dest, file))
		})...)
	}
	if len(toUpdate) > 0 {
		color.Yellow("[UPDATING]")
		errList = append(errList, process(toUpdate, bar, func(file string) error {
			return CopyFile(filepath.Join(source, file), filepath.Join(dest, file))
		})...)
	}
	if len(toDelete) > 0 {
		color.Red("[DELETING]")
		errList = append(errList, process(toDelete, bar, func(file string) error {
			return os.Remove(filepath.Join(dest, file))
		})...)
	}

	return errList
}

func process(files []string, bar *progressbar.ProgressBar, callback func(file string) error) []error {
	var err error
	errList := make([]error, 0)
	for _, file := range files {
		err = callback(file)
		bar.Add(1)
		if err != nil {
			errList = append(errList, fmt.Errorf("error of processing file %s: %w", file, err))
		}
	}
	return errList
}

func CopyFile(src, dest string) (err error) {
	if err = os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".sync-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err = io.Copy(tmp, srcFile); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}
	if err = os.Chmod(tmpName, srcInfo.Mode().Perm()); err != nil {
		return err
	}
	if err = os.Chtimes(tmpName, time.Now(), srcInfo.ModTime()); err != nil {
		return err
	}
	return os.Rename(tmpName, dest)
}
