package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestVaulticSampleDirectoryCleanupOnSuccessAndError(t *testing.T) {
	parent := t.TempDir()
	sentinel := filepath.Join(parent, "keep.txt")
	if err := os.WriteFile(sentinel, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, want := range []error{nil, errors.New("restore failed")} {
		var used string
		err := vaulticWithSampleDirectory(context.Background(), parent, func(dir string) error {
			used = dir
			if dir == parent || filepath.Dir(dir) != parent {
				t.Fatal("invalid temporary target")
			}
			if err := os.WriteFile(filepath.Join(dir, "restored"), []byte("private"), 0600); err != nil {
				return err
			}
			return want
		})
		if !errors.Is(err, want) {
			t.Fatalf("unexpected result: %v", err)
		}
		if _, err := os.Stat(used); !os.IsNotExist(err) {
			t.Fatalf("temporary directory remains: %v", err)
		}
	}
	if got, err := os.ReadFile(sentinel); err != nil || string(got) != "keep" {
		t.Fatal("cleanup modified unrelated file")
	}
}

func TestVaulticSampleDirectoryRefusesReplacement(t *testing.T) {
	parent := t.TempDir()
	var replacement string
	err := vaulticWithSampleDirectory(context.Background(), parent, func(dir string) error {
		replacement = dir
		if err := os.Rename(dir, dir+"-original"); err != nil {
			return err
		}
		return os.Mkdir(dir, 0700)
	})
	if err == nil {
		t.Fatal("replacement was accepted")
	}
	if _, err := os.Stat(replacement); err != nil {
		t.Fatal("replacement must not be deleted")
	}
}
