// Command tonkago bootstraps the TonkaGo core for this project: the
// core ships serve/migrate/user/cache commands; this file is the only
// project-owned binary entry.
package main

import (
	"fmt"
	"os"

	"github.com/tonkago/tonkago"
)

func main() {
	if err := tonkago.Run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
