package main

import (
	"fmt"
	"os"

	"github.com/ultrasev/aicommit/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "aicommit:", err)
		os.Exit(1)
	}
}
