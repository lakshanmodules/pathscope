//go:build windows

package preview

import "errors"

func readSystemMono() ([]byte, error) { return nil, errors.New("not available") }
