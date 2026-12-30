package main

import (
	"os"
	"testing"
)

func setupRepo(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{".mini-git", ".mini-git/objects", ".mini-git/refs"} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWriteBlobCreatesObjectFile(t *testing.T) {
	setupRepo(t)
	hash := writeBlob([]byte("hello world\n"))
	if len(hash) != 40 {
		t.Fatalf("expected 40-char hex hash, got %q", hash)
	}
	objPath := ".mini-git/objects/" + hash[:2] + "/" + hash[2:]
	if _, err := os.Stat(objPath); os.IsNotExist(err) {
		t.Fatalf("object file not created at %s", objPath)
	}
}

func TestWriteBlobIsIdempotent(t *testing.T) {
	setupRepo(t)
	content := []byte("idempotent")
	h1 := writeBlob(content)
	h2 := writeBlob(content)
	if h1 != h2 {
		t.Fatalf("same content produced different hashes: %s vs %s", h1, h2)
	}
}

func TestWriteBlobDifferentContentDifferentHash(t *testing.T) {
	setupRepo(t)
	if writeBlob([]byte("foo")) == writeBlob([]byte("bar")) {
		t.Fatal("different content produced the same hash")
	}
}

func TestWriteBlobMatchesKnownGitHash(t *testing.T) {
	setupRepo(t)
	// `echo -n "hello"` -> git hash-object -> ce013625030ba8dba906f756967f9e9ca394464a
	hash := writeBlob([]byte("hello"))
	want := "ce013625030ba8dba906f756967f9e9ca394464a"
	if hash != want {
		t.Fatalf("hash mismatch: got %s, want %s", hash, want)
	}
}
