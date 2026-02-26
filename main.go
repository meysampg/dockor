package main

import (
	"os"
	"os/exec"
)

func main() {
	var argv []string
	if len(os.Args) > 1 {
		argv = append([]string{"-c"}, os.Args[1:]...)
	}
	cmd := exec.Command("/bin/sh", argv...)

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.Run()
}
