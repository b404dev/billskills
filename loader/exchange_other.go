//go:build !linux && !darwin

package main

import "os"

func exchangeSkill(parent *os.Root, name, work string) (bool, error) {
	return false, nil
}
