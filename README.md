# build-your-own-git

A from-scratch implementation of Git's core internals in Go. No external dependencies — just the standard library.

## Problem

Git's object model is famously opaque. This project implements the plumbing layer to make it concrete: how objects are stored, addressed by content hash, and composed into commits.

## What it implements

| Command | What it does |
|---------|-------------|
| `init` | Creates `.mini-git/objects` and `.mini-git/refs` |
| `hash-object <file>` | Compresses file with zlib, stores as a blob, prints SHA-1 |
| `cat-file <hash>` | Reads and decompresses an object, prints its content |
| `write-tree` | Hashes all files in the working directory into a tree object |
| `commit-tree <tree> -m <msg>` | Creates a commit object pointing at a tree |

## Architecture

```
main.go
├── initCommand()        — creates .mini-git directory structure
├── writeBlob()          — content-addresses a file: sha1(header + content)
├── hashObjectCommand()  — CLI wrapper for writeBlob
├── catFileCommand()     — reads + zlib-decompresses an object by hash
├── writeTreeCommand()   — builds a tree from current directory files
└── commitTreeCommand()  — creates a commit object with author + timestamp
```

Objects are stored at `.mini-git/objects/<first-2-hex>/<remaining-38-hex>`, identical to real Git's layout. Content is zlib-compressed before writing.

## Setup

```bash
git clone https://github.com/mungasteve/build-your-own-git
cd build-your-own-git
go build -o mini-git .
```

## Usage

```bash
./mini-git init
echo "hello" > test.txt
./mini-git hash-object test.txt      # prints SHA-1
./mini-git cat-file <hash>           # prints "hello"
./mini-git write-tree                # prints tree SHA-1
./mini-git commit-tree <tree> -m "first commit"
```

## Key decisions

**SHA-1 over SHA-256:** Real Git uses SHA-1 for object addressing. This implementation matches that to stay compatible with Git's object format.

**zlib compression:** Git compresses every object with zlib deflate. This is why you can't just `cat` a `.git/objects` file.

**Header format:** Every object is prefixed with `<type> <size>\0` before hashing. A blob and a tree with identical bytes will have different hashes because their headers differ — this is what makes the store content-addressable across types.

**No index/staging area:** This implements the plumbing layer only. `git add` and `git commit` are porcelain built on top of these primitives.

## License

MIT
