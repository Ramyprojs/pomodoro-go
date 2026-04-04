package main

import (
	"fmt"
	"os"

	"github.com/Ramyprojs/pomodoro-go/cmd"
)

var (
	version = "v0.1.0"
	commit  = "dev"
	date    = "unknown"
)

func init() {
	cmd.SetBuildInfo(version, commit, date)
}

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
