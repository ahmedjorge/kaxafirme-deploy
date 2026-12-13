package promote

import "fmt"

// ShowHelp prints the help of a command ("usage" is the main text).
func (c *Ctx) ShowHelp(command string) {
	if text, ok := helpTexts[command]; ok {
		fmt.Fprint(c.Out, text)
		return
	}
	fmt.Fprint(c.Out, helpTexts["usage"])
}
