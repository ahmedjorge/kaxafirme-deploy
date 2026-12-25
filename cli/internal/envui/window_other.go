//go:build !windows

package envui

import "context"

// systemWindow: only Windows has a web engine that kxf can use in its own process.
func (s *server) systemWindow(context.Context) bool { return false }
