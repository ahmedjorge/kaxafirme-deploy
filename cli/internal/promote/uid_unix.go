//go:build !windows

package promote

import (
	"os"
	"strconv"
)

func uidString() string { return strconv.Itoa(os.Getuid()) }
