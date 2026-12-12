//go:build linux || darwin

package main

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

// Use directory handles and single-component names for the atomic exchange.
func exchangeSkill(parent *os.Root, name, work string) (bool, error) {
	current, err := parent.Open(".")
	if err != nil {
		return false, err
	}
	defer current.Close()
	stage, err := parent.Open(work)
	if err != nil {
		return false, err
	}
	defer stage.Close()
	err = exchangeAt(int(current.Fd()), name, int(stage.Fd()), "new")
	if errors.Is(err, unix.ENOTSUP) || errors.Is(err, unix.ENOSYS) || errors.Is(err, unix.EINVAL) {
		return false, nil // filesystem or kernel lacks directory exchanges
	}
	return err == nil, err
}
