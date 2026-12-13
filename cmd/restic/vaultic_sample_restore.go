package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const vaulticSampleMaxBytes = 64 << 20

// Run only in a freshly created private directory. Do not remove a directory
// whose identity changed; never clean up a user-selected destination.
func vaulticWithSampleDirectory(ctx context.Context, parent string, run func(string) error) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	parent, err = filepath.EvalSymlinks(parent)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp(parent, "vaultic-verify-")
	if err != nil {
		return err
	}
	// Windows Lstat can defer the file ID lookup until SameFile, when
	// this path may already name a replacement. Capture it by handle now.
	handle, err := os.Open(dir)
	if err != nil {
		return err
	}
	original, err := handle.Stat()
	err = errors.Join(err, handle.Close())
	if err != nil {
		return err
	}
	defer func() {
		current, statErr := os.Lstat(dir)
		if statErr != nil || !current.IsDir() || !os.SameFile(original, current) {
			err = errors.Join(err, errors.New(vaulticT("Le dossier temporaire a changé ; nettoyage automatique refusé.")))
			return
		}
		if cleanupErr := os.RemoveAll(dir); cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf(vaulticT("Nettoyage du dossier temporaire impossible : %w"), cleanupErr))
		}
	}()
	return run(dir)
}
