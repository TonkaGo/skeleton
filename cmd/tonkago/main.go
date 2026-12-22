// Command tonkago starts Core with the options chosen by this project.
package main

import (
	"fmt"
	"os"

	"github.com/TonkaGo/TonkaGoCore"
)

func main() {
	if err := tonkago.Run(os.Args[1:], os.Stdout); err != nil {
		if len(os.Args) > 1 && os.Args[1] == "serve" {
			fmt.Fprintf(os.Stderr, "Server startup failed (%T). Check configuration and service availability.\n", err)
		} else {
			fmt.Fprintln(os.Stderr, "Error:", err)
		}
		os.Exit(1)
	}
}
