/*
ANSI escape codes control terminal text formatting.

\033 represents the ESC (escape) character.
[ starts the formatting sequence.
Numbers define the style and color.
m ends the formatting sequence.

1  = Bold
32 = Green
37 = White
90 = Gray
0  = Reset all formatting to terminal defaults.

Resetting prevents formatting from affecting subsequent output.
*/
package banner

import (
	"fmt"
)

func Display(version string) {
	green := "\033[1;32m"
	white := "\033[1;37m"
	gray := "\033[90m"
	reset := "\033[0m"

	fmt.Println(green + `
   ____       _     _
  / __ \     | |   (_)
 | |  | |_ __| |__  _ ___
 | |  | | '__| '_ \| / __|
 | |__| | |  | |_) | \__ \
  \____/|_|  |_.__/|_|___/
` + reset)

	fmt.Println(white + "  SYSTEM INSPECTOR" + reset)
	fmt.Println(gray + "  ─────────────────────────" + reset)
	fmt.Printf(gray+"  %s • Linux\n"+reset, version)
}
