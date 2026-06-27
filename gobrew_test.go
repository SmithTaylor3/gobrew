package main

import (
	"os"
	"os/exec"
	"testing"
)

func TestMainInvalidGobrewHome(t *testing.T) {
	if os.Getenv("BE_CRASHER") == "1" {
		os.Setenv("GOBREW_HOME", "/non_existent_directory_that_cannot_be_created/gobrew")
		main()
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=TestMainInvalidGobrewHome")
	cmd.Env = append(os.Environ(), "BE_CRASHER=1")
	err := cmd.Run()
	if e, ok := err.(*exec.ExitError); ok && !e.Success() {
		return
	}
	t.Fatalf("process ran with err %v, want exit status 1", err)
}
