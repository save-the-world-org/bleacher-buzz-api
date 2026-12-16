// Package store keeps the app's data as JSON files in one directory: the
// volume its environment mounts for the api (DATA_DIR). ONE DATASET PER FILE:
// the roster in roster.go, the snack sign-ups in snacks.go. Separate files are
// separate locks and separate blast radius, not merely separate keys: a
// Saturday of snack claims never waits on, or rewrites, the coach's roster.
//
// The api runs as a single replica (the volume is mounted by one pod at a
// time), so a lock in the process is the whole concurrency story. Every write
// goes to a temporary file in the same directory, is synced, and is renamed
// over the old one, so a crash leaves the old file or the new one, never half
// of either. The files hold children's details: they are never in git, and
// leave the volume only by a person's hand.
//
// The admin allowlist is not here (admins.go): the api can write everything
// on its volume, and the list of who may administer a team must not be
// something the app can change about itself.
package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// CheckDir fails unless dir is a directory this process can write. It runs
// before the api serves anything: without its volume the api must not start
// and take a coach's roster it cannot keep.
func CheckDir(dir string) error {
	if dir == "" {
		return errors.New("DATA_DIR is not set: name the directory the api keeps its data in (its volume, /data in an environment)")
	}
	fi, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("DATA_DIR %s: %w", dir, err)
	}
	if !fi.IsDir() {
		return fmt.Errorf("DATA_DIR %s is not a directory", dir)
	}
	f, err := os.CreateTemp(dir, ".write-check-*")
	if err != nil {
		return fmt.Errorf("DATA_DIR %s is not writable: %w", dir, err)
	}
	name := f.Name()
	closeErr := f.Close()
	if err := os.Remove(name); err != nil {
		return fmt.Errorf("DATA_DIR %s: remove the write check: %w", dir, err)
	}
	if closeErr != nil {
		return fmt.Errorf("DATA_DIR %s: close the write check: %w", dir, closeErr)
	}
	return nil
}

// readJSON decodes path into v. A missing or empty file leaves v as it was and
// is no error, so the api works before the first write; a damaged one is an
// error, never empty data.
func readJSON(path string, v any) error {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", filepath.Base(path), err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("%s is not valid JSON: %w", filepath.Base(path), err)
	}
	return nil
}

// writeJSON replaces path with v's JSON, atomically: a temporary file in the
// same directory, synced, then renamed over path, then the directory synced
// so the rename itself survives a crash.
func writeJSON(path string, v any) error {
	name := filepath.Base(path)
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("encode %s: %w", name, err)
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "."+name+".*")
	if err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}
	// A no-op once the rename has happened; the temporary file otherwise.
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write %s: %w", name, err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync %s: %w", name, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close %s: %w", name, err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("replace %s: %w", name, err)
	}
	d, err := os.Open(dir)
	if err != nil {
		return fmt.Errorf("open %s's directory: %w", name, err)
	}
	syncErr := d.Sync()
	if err := d.Close(); err != nil {
		return fmt.Errorf("close %s's directory: %w", name, err)
	}
	if syncErr != nil {
		return fmt.Errorf("sync %s's directory: %w", name, syncErr)
	}
	return nil
}
