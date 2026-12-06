package main

import (
	"fmt"
	"os"
	"crypto/sha1"
	"bytes"
	"compress/zlib"
	"io"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("usage: mygit <command>")
		return
	}
	switch os.Args[1] {
	case "init":
		cmdInit()
	case "hash-object":
		cmdHashObject(os.Args[2])
	case "cat-file":
		cmdCatFile(os.Args[3])
	case "ls-tree":
		cmdLsTree(os.Args[2])
	default:
		fmt.Println("unknown command")
	}

}

func cmdInit() {
	err := os.MkdirAll(".git/objects", 0755)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	err = os.MkdirAll(".git/refs/heads", 0755)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	err = os.WriteFile(".git/HEAD", []byte("ref: refs/heads/main\n"), 0644)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func cmdHashObject(path string) {
	data, err := os.ReadFile(path) //two returns in goLang, data would be the data, and err is err
	if err != nil { 
		fmt.Println(err)
		os.Exit(1)
	}
	header := fmt.Sprintf("blob %d\x00", len(data)) //this builds a string for the header
	store := append([]byte(header), data...) //store takes the header as the first index of the array, and appends the data. the header says how big the data is
	hash := sha1.Sum(store) // hasing the data
	hex := fmt.Sprintf("%x", hash) //convert the binary to hex and saving
	dir := ".git/objects/" + hex[:2]
	file := dir + "/" + hex[2:]
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	w.Write(store)
	w.Close()
	err = os.MkdirAll(dir, 0755)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	err = os.WriteFile(file, buf.Bytes(), 0644)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println(hex)
}

func cmdCatFile(hash string) {
	fmt.Print(string(readObject(hash)))
}

func readObject(hash string) []byte {
	dir := ".git/objects/" + hash[:2] + "/" + hash[2:]
	data, err := os.ReadFile(dir)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	r, err := zlib.NewReader(bytes.NewReader(data)) //reading the wrapped bytes and decompressing them
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	store, err := io.ReadAll(r)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	r.Close()
	i := bytes.IndexByte(store, 0)
	if i == -1 {
		fmt.Println("bad object")
		os.Exit(1)
	}
	content := store[i+1:]
	return content
}


func cmdLsTree(hash string) {
	content := readObject(hash)
	pos := 0

	for pos < len(content) {
		space := pos + bytes.IndexByte(content[pos:], ' ')
		null := space + bytes.IndexByte(content[space:], 0)

		kind := "blob"
		mode := string(content[pos:space])
		name := string(content[space + 1:null])
		hashBytes := content[null+1 : null+21]
		if mode == "40000" {
			mode = "040000"
			kind = "tree"
		}
		fmt.Printf("%s %s %x\t%s\n", mode, kind, hashBytes, name)

		pos = null+21
	}
}

func writeObject(kind string, content []byte) string {
	header := fmt.Sprintf("%s %d\x00", kind, len(content)) //this builds a string for the header
	store := append([]byte(header), content...) // store = header bytes followed by content bytes
	hash := sha1.Sum(store) // hasing the data
	hex := fmt.Sprintf("%x", hash) //convert the binary to hex and saving
	dir := ".git/objects/" + hex[:2]
	file := dir + "/" + hex[2:]
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	w.Write(store)
	w.Close()
	err := os.MkdirAll(dir, 0755)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	err = os.WriteFile(file, buf.Bytes(), 0644)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	return hex
}