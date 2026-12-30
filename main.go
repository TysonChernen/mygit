package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

func main() { // Main Function - This takes inputs from the CLI and compares them to strings via a switch case to run their coresponding function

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
	case "write-tree":
		cmdWriteTree()
	case "commit-tree":
		cmdCommitTree(os.Args[2:]) // args after the word "commit-tree"
	case "commit":
		cmdCommit(os.Args[2:])
	case "log":
		if len(os.Args) > 2 {
			cmdLog(os.Args[2])
		} else {
			cmdLog(headCommit()) // no hash given: start from the current branch
		}
	default:
		fmt.Println("unknown command")
	}

}

func cmdInit() { // This function initalizes a hidden git folder to hold the compressed version controlling data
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
	err = os.WriteFile(".git/HEAD", []byte("ref: refs/heads/main\n"), 0644) // HEAD = current branch. Points to refs/heads/main, which will hold main's latest commit hash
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
	store := append([]byte(header), data...)        //store takes the header as the first indices of the array, and appends the data after. the header says how big the data is
	hash := sha1.Sum(store)                         // hasing the store: header + data
	hex := fmt.Sprintf("%x", hash)                  //convert the binary to hex and saving
	dir := ".git/objects/" + hex[:2]                //make directory/path from hexed hash of file
	file := dir + "/" + hex[2:]
	var buf bytes.Buffer //All code below: compress store, and store at path, the folder is first to hex chars, the file name is the rest.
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
		name := string(content[space+1 : null])
		hashBytes := content[null+1 : null+21]
		if mode == "40000" {
			mode = "040000"
			kind = "tree"
		}
		fmt.Printf("%s %s %x\t%s\n", mode, kind, hashBytes, name)

		pos = null + 21
	}
}

func writeObject(kind string, content []byte) string {
	header := fmt.Sprintf("%s %d\x00", kind, len(content)) //this builds a string for the header
	store := append([]byte(header), content...)            // store = header bytes followed by content bytes
	hash := sha1.Sum(store)                                // hasing the data
	hex := fmt.Sprintf("%x", hash)                         //convert the binary to hex and saving
	dir := ".git/objects/" + hex[:2]
	file := dir + "/" + hex[2:]
	if _, err := os.Stat(file); err == nil {
		return hex // already stored: same hash means same content, so nothing to write
	}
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

func cmdWriteTree() { // Snapshot the current folder as a tree object and print its hash
	fmt.Println(writeTree("."))
}

// writeTree stores every file in dir as a blob and every subfolder as a tree (recursively),
// then stores dir itself as a tree listing them. Returns the tree's hex hash, or "" if dir is empty.
func writeTree(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// Git sorts tree entries as if folder names end in "/" (so "src.txt" comes before "src/")
	sort.Slice(entries, func(i, j int) bool {
		return sortKey(entries[i]) < sortKey(entries[j])
	})

	var content []byte
	for _, e := range entries {
		if e.Name() == ".git" {
			continue
		}
		path := dir + "/" + e.Name()

		var mode, hash string
		if e.IsDir() {
			mode = "40000"
			hash = writeTree(path) // recursion: a subfolder is its own tree
			if hash == "" {
				continue // git doesn't store empty folders
			}
		} else {
			info, err := e.Info()
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
			mode = "100644"
			if info.Mode()&0111 != 0 { // any execute bit set
				mode = "100755"
			}
			data, err := os.ReadFile(path)
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
			hash = writeObject("blob", data)
		}

		raw, err := hex.DecodeString(hash) // 40 hex chars -> 20 raw bytes
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		// Entry format: "<mode> <name>\0<20 raw hash bytes>" (the reverse of what ls-tree reads)
		content = append(content, []byte(mode+" "+e.Name()+"\x00")...)
		content = append(content, raw...)
	}

	if len(content) == 0 {
		return ""
	}
	return writeObject("tree", content)
}

func sortKey(e os.DirEntry) string {
	if e.IsDir() {
		return e.Name() + "/"
	}
	return e.Name()
}

func cmdCommitTree(args []string) { // args is everything after the word "commit-tree"
	if len(args) < 1 {
		fmt.Println("usage: mygit commit-tree <tree> [-p parent] -m message")
		os.Exit(1)
	}
	tree := args[0] // the tree hash this commit records
	var parents []string
	var message string
	for i := 1; i < len(args); i++ { // flags after the tree hash
		if args[i] == "-p" {
			i++
			parents = append(parents, args[i]) // hash of the commit before this one
		} else if args[i] == "-m" {
			i++
			message = args[i]
		}
	}
	fmt.Println(writeCommit(tree, parents, message))
}

// writeCommit builds the commit text, stores it as an object and returns its hash.
// Shared by commit-tree and commit.
func writeCommit(tree string, parents []string, message string) string {
	if len(message) == 0 || message[len(message)-1] != '\n' {
		message += "\n"
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "tree %s\n", tree) // the snapshot
	for _, p := range parents {
		fmt.Fprintf(&b, "parent %s\n", p) // omitted on the first commit
	}
	when := time.Now().Unix()
	fmt.Fprintf(&b, "author %s\n", identity("AUTHOR", when))
	fmt.Fprintf(&b, "committer %s\n", identity("COMMITTER", when))
	b.WriteByte('\n') // blank line, then the message
	b.WriteString(message)
	return writeObject("commit", b.Bytes())
}

func cmdCommit(args []string) { // Snapshot the folder, record a commit, move the current branch to it
	if len(args) != 2 || args[0] != "-m" {
		fmt.Println("usage: mygit commit -m message")
		os.Exit(1)
	}
	tree := writeTree(".") // 1. snapshot
	if tree == "" {
		fmt.Println("nothing to commit")
		os.Exit(1)
	}

	var parents []string
	if parent := headCommit(); parent != "" { // 2. the old newest commit becomes the parent
		parents = append(parents, parent)
	}
	hash := writeCommit(tree, parents, args[1])

	err := os.WriteFile(headFile(), []byte(hash+"\n"), 0644) // 3. move the branch
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println(hash)
}

// headFile returns the file holding the current commit's hash: the branch file HEAD points to,
// or HEAD itself when it holds a hash directly (detached HEAD).
func headFile() string {
	data, err := os.ReadFile(".git/HEAD")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	head := strings.TrimSpace(string(data))
	if strings.HasPrefix(head, "ref: ") {
		return ".git/" + head[len("ref: "):] // "ref: refs/heads/main" -> ".git/refs/heads/main"
	}
	return ".git/HEAD"
}

// headCommit returns the newest commit's hash, or "" if the branch has no commits yet.
func headCommit() string {
	data, err := os.ReadFile(headFile())
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	return strings.TrimSpace(string(data))
}

func identity(who string, when int64) string {
	name := os.Getenv("GIT_" + who + "_NAME")
	email := os.Getenv("GIT_" + who + "_EMAIL")
	if name == "" {
		name = gitConfig("user.name")
	}
	if email == "" {
		email = gitConfig("user.email")
	}
	return fmt.Sprintf("%s <%s> %d -0500", name, email, when)
}

func gitConfig(key string) string {
	out, err := exec.Command("git", "config", key).Output()
	if err != nil {
		fmt.Println("missing git config", key)
		os.Exit(1)
	}
	return strings.TrimSpace(string(out))
}
func cmdLog(hash string) { // Print a commit, then its parent, then its parent... back to the first commit
	for hash != "" {
		content := string(readObject(hash))         // a commit is plain text
		parts := strings.SplitN(content, "\n\n", 2) // the first blank line separates headers from the message
		headers := parts[0]
		message := parts[1]

		var parent, author, date string
		for _, line := range strings.Split(headers, "\n") { // one header per line
			if strings.HasPrefix(line, "parent ") && parent == "" {
				parent = line[len("parent "):] // keep only the first parent (merges have more)
			} else if strings.HasPrefix(line, "author ") {
				end := strings.LastIndex(line, ">") + 1
				author = line[len("author "):end] // "Name <email>"
				date = formatDate(line[end+1:])   // "1796933003 -0500" -> readable date
			}
		}

		fmt.Println("commit " + hash)
		fmt.Println("Author: " + author)
		fmt.Println("Date:   " + date)
		fmt.Println()
		fmt.Println("    " + strings.TrimRight(message, "\n")) // git indents the message 4 spaces
		fmt.Println()

		hash = parent // step back one commit; "" after the first commit, which ends the loop
	}
}

// formatDate turns git's "<unix seconds> <+hhmm>" into git log's format, e.g. "Tue Dec 15 10:30:00 2026 -0500"
func formatDate(stamp string) string {
	fields := strings.Fields(stamp) // ["1796933003", "-0500"]
	secs, _ := strconv.ParseInt(fields[0], 10, 64)
	tz := fields[1]
	hours, _ := strconv.Atoi(tz[1:3])
	mins, _ := strconv.Atoi(tz[3:5])
	offset := hours*3600 + mins*60 // timezone as seconds from UTC
	if tz[0] == '-' {
		offset = -offset
	}
	t := time.Unix(secs, 0).In(time.FixedZone(tz, offset))
	return t.Format("Mon Jan 2 15:04:05 2006 -0700")
}
