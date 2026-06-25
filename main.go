package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"fmt"
	"io"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: mini-git <command>")
		os.Exit(1)
	}

	switch command := os.Args[1]; command {
	case "init":
		initCommand()
	case "hash-object":
		if len(os.Args) < 3 {
			fmt.Println("usage: mini-git hash-object <file>")
			os.Exit(1)
		}
		hashObjectCommand(os.Args[2])
	case "cat-file":
		if len(os.Args) < 3 {
			fmt.Println("usage: mini-git cat-file <hash>")
			os.Exit(1)
		}
		catFileCommand(os.Args[2])
	default:
		fmt.Printf("unknown command: %s\n", command)
		os.Exit(1)
	}
}

func initCommand() {
	dirs := []string{".mini-git", ".mini-git/objects", ".mini-git/refs"}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			fmt.Println("error creating directory:", err)
			os.Exit(1)
		}
	}
	fmt.Println("Initialized empty mini-git repository")
}

func hashObjectCommand(filename string) {
	content, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("error reading file:", err)
		os.Exit(1)
	}

	header := fmt.Sprintf("blob %d\x00", len(content))
	store := append([]byte(header), content...)

	hash := sha1.Sum(store)
	hashStr := fmt.Sprintf("%x", hash)

	var compressed bytes.Buffer
	w := zlib.NewWriter(&compressed)
	w.Write(store)
	w.Close()

	dir := ".mini-git/objects/" + hashStr[:2]
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Println("error creating object dir:", err)
		os.Exit(1)
	}

	objPath := dir + "/" + hashStr[2:]
	objFile, err := os.Create(objPath)
	if err != nil {
		fmt.Println("error creating object file:", err)
		os.Exit(1)
	}
	defer objFile.Close()

	io.Copy(objFile, &compressed)

	fmt.Println(hashStr)
}

func catFileCommand(hash string) {
	path := ".mini-git/objects/" + hash[:2] + "/" + hash[2:]
	file, err := os.Open(path)
	if err != nil {
		fmt.Println("error: object not found:", err)
		os.Exit(1)
	}
	defer file.Close()

	r, err := zlib.NewReader(file)
	if err != nil {
		fmt.Println("error decompressing object:", err)
		os.Exit(1)
	}
	defer r.Close()

	content, err := io.ReadAll(r)
	if err != nil {
		fmt.Println("error reading object:", err)
		os.Exit(1)
	}

	nullIndex := bytes.IndexByte(content, 0)
	fmt.Print(string(content[nullIndex+1:]))
}