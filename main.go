package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("usage: mygit <command>")
		return
	}
	switch os.Args[1] {
	case "init":
		cmdInit()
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
