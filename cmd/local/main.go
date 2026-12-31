package main

import (
	"context"
	"log"
	"os"
	"slices"
)

func main() {
	log.SetFlags(0)
	if err := run(context.Background(), os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 || slices.Contains([]string{"-h", "-help", "--help"}, args[0]) {
		return help(ctx, os.Stdout, "")
	}
	command, rest := args[0], args[1:]
	switch {
	case slices.Contains(rest, "--help"):
		return help(ctx, os.Stdout, command)
	case command == "mcp":
		return serve(ctx)
	case command == "hook":
		hook(os.Stdin, os.Stdout)
		return nil
	}
	return call(ctx, command, rest, os.Stdin, os.Stdout)
}
