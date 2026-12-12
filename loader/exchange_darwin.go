package main

import "golang.org/x/sys/unix"

func exchangeAt(oldfd int, oldname string, newfd int, newname string) error {
	return unix.RenameatxNp(oldfd, oldname, newfd, newname, unix.RENAME_SWAP)
}
