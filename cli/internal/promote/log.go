package promote

import (
	"fmt"
	"io"
)

const rule = "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

// logger reproduces the output format of bin/src/promote-utils.sh.
type logger struct{ out io.Writer }

func (l logger) header(msg string)  { fmt.Fprintf(l.out, "%s\n📌 %s\n%s\n", rule, msg, rule) }
func (l logger) info(msg string)    { fmt.Fprintf(l.out, "ℹ️  %s\n", msg) }
func (l logger) success(msg string) { fmt.Fprintf(l.out, "✅ %s\n", msg) }
func (l logger) error(msg string)   { fmt.Fprintf(l.out, "❌ %s\n", msg) }
