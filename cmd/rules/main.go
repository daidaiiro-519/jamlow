//go:build !js

// Command rules runs the same rules from a terminal: one JSON question a line
// on standard input, one answer a line on standard output.
package main

import (
	"bufio"
	"fmt"
	"log"
	"os"

	"github.com/daidaiiro-519/jamlow/internal/rules"
)

func main() {
	in, out := bufio.NewReader(os.Stdin), bufio.NewWriter(os.Stdout)
	defer out.Flush()
	for {
		line, err := in.ReadBytes('\n')
		if len(line) > 1 {
			b, bad := rules.Call(line)
			if bad != nil {
				out.Flush()
				log.Fatal(bad)
			}
			fmt.Fprintf(out, "%s\n", b)
		}
		if err != nil {
			return
		}
	}
}
