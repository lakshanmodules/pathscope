package main

import "os"

// Version and Built are stamped at build time.
var (
	Version = "V0.10"
	Built   = "test build"
)

func main() { os.Exit(run()) }
