# Directory Synchronizer

A small command-line tool written in Go that mirrors one directory into another. It scans both the source and the destination, compares files by their SHA-256 hashes and copies, updates or removes files in the destination so that it ends up identical to the source.

It works as a one-way sync: the source directory is treated as the source of truth, and nothing in it is ever modified. Extra files in the destination that don't exist in the source are deleted. Note that only files are tracked — empty directories are not replicated, and empty directories left after deletions are not removed.

## Features

- **One-way mirroring** — missing files are copied, changed files are updated, extra files are deleted.
- **Content-based comparison** — files are compared by SHA-256 checksum, not by name, size or modification time, so renamed or touched files are handled correctly.
- **Fast scanning** — files are hashed concurrently by a pool of workers (`golang.org/x/sync/errgroup`).
- **Safe writes** — each copied file is written to a temporary file in the destination directory, flushed to disk, given the source file's permissions and modification time, and only then atomically renamed into place. A failed copy never leaves a half-written file behind.
- **Progress and errors** — a progress bar is shown during synchronization, operations are color-coded (green for copying, yellow for updating, red for deleting), and errors are reported per file without stopping the rest of the run.
- **Input validation** — checks that the source exists and is a directory, that the destination is not a file, and that the two paths are not the same directory or nested inside each other (symlinks are resolved before this check, and path comparison is case-insensitive on Windows).
- **Cancellation** — `Ctrl+C` (SIGINT) or SIGTERM stops the scan cleanly via a context.
- **Cross-platform** — works on Linux, macOS and Windows, with no external dependencies at runtime.

## Installation and building

Requirements: Go 1.26 or newer.

```bash
git clone https://github.com/bear1278/directory-synchronizer.git
cd directory-synchronizer

go build -o dirsync .
```

On Windows:

```powershell
go build -o dirsync.exe .
```

You can also install it directly into your `GOPATH/bin`:

```bash
go install github.com/bear1278/directory-synchronizer@latest
```

## Usage

```
dirsync <path-to-src-directory> <path-to-dest-directory>
```

Both paths can be relative or absolute. The destination directory is created automatically if it doesn't exist.

### Examples

Sync a project folder to a backup drive:

```bash
dirsync ./project /mnt/backup/project
```

Mirror a folder to a network share (Windows):

```powershell
dirsync.exe "C:\Projects\website" "D:\Backups\website"
```

If the destination is already up to date, the tool just prints:

```
Everything is up-to-date
```

Otherwise it shows a progress bar and performs the needed steps:

```
[COPYING]
[UPDATING]
[DELETING]
```

### Error cases

The tool exits with a non-zero status code and prints an error if, for example:

- the source directory does not exist or is not a directory;
- the destination path points to a regular file;
- source and destination are the same directory;
- one directory is inside the other (e.g. `dirsync ./a ./a/sub`).

## Project structure

```
main.go                      entry point: parse args, validate, scan, plan, synchronize
internal/validation/         path validation and normalization
internal/scan/               concurrent directory walking and SHA-256 hashing
internal/plan/               builds the copy / update / delete lists from the two scans
internal/synchronize/        performs file operations and renders the progress bar
```

## How it works

1. **Validation** — the source and destination paths are resolved (including symlinks) and checked for conflicts.
2. **Scan** — both directories are walked recursively and every file gets a SHA-256 hash. Only relative paths are stored, so the two trees can be compared directly.
3. **Plan** — a file only in the source goes to the *copy* list, a file whose hash differs goes to the *update* list, and a file only in the destination goes to the *delete* list. Unchanged files are skipped.
4. **Synchronize** — the plan is executed file by file with a progress bar. Files are copied through a temporary file in the target directory and renamed into place.
