package main

import (
	"fmt"
	"os"
	"crypto/sha1"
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
	header := fmt.Sprintf("blob %d\x00", len(data)) //this builds a string
	store := append([]byte(header), data...)
	hash := sha1.Sum(store)
	fmt.Printf("%x\n", hash)
}


