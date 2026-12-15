//go:build windows

package main

import (
	"os"

	"pathscope/internal/uiwin"
)

// run starts the native window on Windows. The hidden --smoke flag makes it
// create the window, run one scan, write the result and exit, which is how the
// Windows CI job checks that it starts.
func run() int {
	smoke := ""
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		if args[i] == "--smoke" && i+1 < len(args) {
			smoke = args[i+1]
			i++
		}
	}
	return uiwin.Run(Version, Built, smoke)
}
