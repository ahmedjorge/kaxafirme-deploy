// kxf-sign is the standalone form of `kxf sign`, kept for build scripts that call it by name.
package main

import (
	"os"

	"kaxafirme/kxf/internal/sign"
)

func main() { os.Exit(sign.Main(os.Args[1:], os.Getenv, os.Stdout, os.Stderr)) }
