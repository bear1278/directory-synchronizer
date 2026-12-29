package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/bear1278/directory-synchronizer/internal/plan"
	"github.com/bear1278/directory-synchronizer/internal/scan"
	"github.com/bear1278/directory-synchronizer/internal/synchronize"
	"github.com/bear1278/directory-synchronizer/internal/validation"
	"github.com/fatih/color"
)

func main() {
	if len(os.Args) < 3 {
		color.Red("Usage: %s \"<path-to-src-directory>\" \"<path-to-dest-directory>\"", os.Args[0])
		os.Exit(1)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	source := os.Args[1]
	dest := os.Args[2]
	if err := validation.Validate(source, dest); err != nil {
		color.Red("Error: %v", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(dest, 0755); err != nil {
		color.Red("Error of creating destination directory: %v", err)
		os.Exit(1)
	}
	sourceMap, destMap, err := scan.Scan(ctx, source, dest)
	if err != nil {
		color.Red("Error of scanning source and dest: %v", err)
		os.Exit(1)
	}
	toCopy, toUpdate, toDelete := plan.Plan(sourceMap, destMap)
	errList := synchronize.Synchronize(toCopy, toUpdate, toDelete, source, dest)
	if errList != nil {
		for _, e := range errList {
			color.Red("%v", e)
		}
		if len(errList) != 0 {
			os.Exit(1)
		}
	}
}
