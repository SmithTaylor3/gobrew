package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	if home := os.Getenv("GOBREW_HOME"); home != "" {
		info, err := os.Stat(home)
		if os.IsNotExist(err) {
			err = os.MkdirAll(home, 0755)
			if err != nil {
				log.Fatalf("Error: GOBREW_HOME path %q could not be created: %v", home, err)
			}
		} else if err != nil {
			log.Fatalf("Error: GOBREW_HOME path %q is invalid: %v", home, err)
		} else if !info.IsDir() {
			log.Fatalf("Error: GOBREW_HOME path %q is a file, not a directory", home)
		}
	}
	fmt.Println("Hello, Bounty Hunter!")
}
