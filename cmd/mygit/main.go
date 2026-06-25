package main

import (
    "fmt"
    "os"
)

func main() {
    if len(os.Args) < 2 {
        fmt.Fprintln(os.Stderr, "usage: mygit <command> [args]")
        os.Exit(1)
    }

    switch command := os.Args[1]; command {
    case "init":
        fmt.Println("Initialized git directory")
    default:
        fmt.Fprintf(os.Stderr, "Unknown command %s\n", command)
        os.Exit(1)
    }
}
