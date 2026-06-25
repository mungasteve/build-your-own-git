package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: mygit <command>")
		os.Exit(1)
	}

	switch command := os.Args[1]; command {
	case "init":
		initCommand()
	default:
		fmt.Printf("unknown command: %s\n", command)
		os.Exit(1)
	}
}

func initCommand() {
	dirs := []string{".git", ".git/objects", ".git/refs"}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			fmt.Println("error creating directory:", err)
			os.Exit(1)
		}
	}

	headContent := []byte("ref: refs/heads/main\n")
	if err := os.WriteFile(".git/HEAD", headContent, 0644); err != nil {
		fmt.Println("error writing HEAD file:", err)
		os.Exit(1)
	}

	fmt.Println("Initialized empty git repository")
}