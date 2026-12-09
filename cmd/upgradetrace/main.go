// Command upgradetrace is the CLI entrypoint for the UpgradeTrace
// indexer: history, adopters, diffs, watches, and the server.
package main

import (
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "upgradetrace:", err)
		os.Exit(1)
	}
}
