# mygit notes

What each piece does and why, in my own words.

## Objects (hash-object, cat-file, writeObject, readObject)
Every object is stored as `<type> <size>\0<content>`, SHA-1 hashed, zlib-compressed,
and saved at `.git/objects/<first 2 hex>/<other 38>`. The hash is the name, so identical
content is stored once and any corruption is detectable.

If the file for a hash already exists, `writeObject` skips writing: same hash means same
content. (Found this when git's read-only object files made overwriting fail.)

## Trees (ls-tree)
A tree is a folder listing. Each entry is `<mode> <name>\0<20 raw hash bytes>`, packed
with no separators. Modes: `100644` file, `100755` executable, `40000` folder (printed as `040000`).

## write-tree
Snapshots a folder into one hash, recursively:
- file -> stored as a blob, entry points at the blob hash
- folder -> `writeTree` calls itself, entry points at the subtree hash
- then the folder's own entry list is stored as a tree

Details that make the hash match real git:
- Entries are sorted as if folder names end in `/`, so `src.txt` comes before `src/`.
- Empty folders are skipped. Git only tracks files.
- Hashes are 40 hex characters in file names but 20 raw bytes inside trees (`hex.DecodeString`).

Difference from real git: `git write-tree` snapshots the index (what you `git add`ed).
mygit snapshots the working folder directly. Same result when everything is added.

**2-sentence version:** write-tree turns a folder into a tree of blobs and subtrees, hashing
from the bottom up. Because each tree contains its children's hashes, one hash covers
the whole snapshot, and changing any byte anywhere changes it.

Verified: hash matches `git add . && git write-tree` on a test folder with nested folders,
an empty folder, an executable, and a `src` / `src.txt` sort-order case.

## commit-tree
Wraps a tree in a commit: plain text with `tree`, zero or more `parent` lines, `author`,
`committer`, a blank line, then the message. The first commit has no parent.

Limitation: the timezone is hardcoded to `-0500`, so it is wrong during daylight time.

## log
Starts at a commit, prints it, then follows its `parent` until there is none. With no hash
given it starts from HEAD.

Difference from real git: only the first parent is followed, so it skips merged branches
(like `git log --first-parent`).

## commit
Three steps:
1. `writeTree(".")` snapshots the folder
2. `writeCommit` records that tree, with the current newest commit as parent
3. the new hash is written to the branch file

HEAD holds `ref: refs/heads/main`, and `.git/refs/heads/main` holds one commit hash.
A branch is only that small file, which is why creating one is cheap. If HEAD holds a hash
directly (detached), the new hash goes into HEAD and no branch moves.

Differences from real git:
- Commits the whole working folder. No staging area, no `.gitignore`.
- Doesn't update git's index, so `git status` looks wrong until `git add .`.
- Doesn't read `.git/packed-refs`, so only use it on repos made with `mygit init`.

**2-sentence version:** commit snapshots the folder, points the new commit at the previous one,
then moves the branch to it. Nothing old is changed; the only thing overwritten is the 41-byte branch file.

Verified: same tree, parent and dates give the same commit hash as `git commit-tree`;
`git fsck --strict` passes; tested on main, a second branch and a detached HEAD.
