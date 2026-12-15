//go:build windows

package main

import "pathscope/internal/uiwin"

// run starts the native window on Windows.
func run() int { return uiwin.Run(Version, Built) }
