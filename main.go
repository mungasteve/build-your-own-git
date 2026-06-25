package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"time"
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
	case "write-tree":
		writeTreeCommand()
	case "commit-tree":
		if len(os.Args) < 4 {
			fmt.Println("usage: mini-git commit-tree <tree-hash> -m <message>")
			os.Exit(1)
		}
		commitTreeCommand(os.Args[2], os.Args[3:])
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

func writeBlob(content []byte) string {
	header := fmt.Sprintf("blob %d\x00", len(content))
	store := append([]byte(header), content...)

	hash := sha1.Sum(store)
	hashStr := fmt.Sprintf("%x", hash)

	dir := ".mini-git/objects/" + hashStr[:2]
	os.MkdirAll(dir, 0755)
	objPath := dir + "/" + hashStr[2:]

	if _, err := os.Stat(objPath); os.IsNotExist(err) {
		var compressed bytes.Buffer
		w := zlib.NewWriter(&compressed)
		w.Write(store)
		w.Close()
		objFile, _ := os.Create(objPath)
		io.Copy(objFile, &compressed)
		objFile.Close()
	}

	return hashStr
}

func hashObjectCommand(filename string) {
	content, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("error reading file:", err)
		os.Exit(1)
	}
	hashStr := writeBlob(content)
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

func writeTreeCommand() {
	entries, err := os.ReadDir(".")
	if err != nil {
		fmt.Println("error reading directory:", err)
		os.Exit(1)
	}

	var treeContent bytes.Buffer

	for _, entry := range entries {
		name := entry.Name()
		if len(name) == 0 || name[0] == '.' || entry.IsDir() {
			continue
		}

		content, err := os.ReadFile(name)
		if err != nil {
			continue
		}

		hashStr := writeBlob(content)

		treeContent.WriteString(fmt.Sprintf("100644 %s\x00", name))
		hashBytes, _ := hex.DecodeString(hashStr)
		treeContent.Write(hashBytes)
	}

	header := fmt.Sprintf("tree %d\x00", treeContent.Len())
	store := append([]byte(header), treeContent.Bytes()...)
	hash := sha1.Sum(store)
	hashStr := fmt.Sprintf("%x", hash)

	dir := ".mini-git/objects/" + hashStr[:2]
	os.MkdirAll(dir, 0755)
	objPath := dir + "/" + hashStr[2:]

	var compressed bytes.Buffer
	w := zlib.NewWriter(&compressed)
	w.Write(store)
	w.Close()
	objFile, _ := os.Create(objPath)
	io.Copy(objFile, &compressed)
	objFile.Close()

	fmt.Println(hashStr)
}

func commitTreeCommand(treeHash string, rest []string) {
	message := ""
	for i, arg := range rest {
		if arg == "-m" && i+1 < len(rest) {
			message = rest[i+1]
		}
	}
	if message == "" {
		fmt.Println("usage: mini-git commit-tree <tree-hash> -m <message>")
		os.Exit(1)
	}

	author := "Your Name <you@example.com>"
	timestamp := time.Now().Unix()

	commitContent := fmt.Sprintf(
		"tree %s\nauthor %s %d +0000\ncommitter %s %d +0000\n\n%s\n",
		treeHash, author, timestamp, author, timestamp, message,
	)

	header := fmt.Sprintf("commit %d\x00", len(commitContent))
	store := append([]byte(header), []byte(commitContent)...)
	hash := sha1.Sum(store)
	hashStr := fmt.Sprintf("%x", hash)

	dir := ".mini-git/objects/" + hashStr[:2]
	os.MkdirAll(dir, 0755)
	objPath := dir + "/" + hashStr[2:]

	var compressed bytes.Buffer
	w := zlib.NewWriter(&compressed)
	w.Write(store)
	w.Close()
	objFile, _ := os.Create(objPath)
	io.Copy(objFile, &compressed)
	objFile.Close()

	fmt.Println(hashStr)
}