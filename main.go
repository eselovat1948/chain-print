package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

const (
	exitOK      = 0
	exitFetch   = 1
	exitExpired = 2
	exitUsage   = 3
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("chain", flag.ContinueOnError)
	fs.SetOutput(stderr)
	timeout := fs.Duration("timeout", 10*time.Second, "dial and handshake deadline")
	port := fs.String("port", "443", "port used when the target omits one")
	asJSON := fs.Bool("json", false, "emit JSON records instead of the table")
	warnDays := fs.Int("warn", 14, "days remaining before a link is flagged as expiring")
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: chain [flags] host[:port]")
		return exitUsage
	}
	if *warnDays < 0 {
		fmt.Fprintln(stderr, "warn must be zero or greater")
		return exitUsage
	}
	target, err := NormalizeHost(fs.Arg(0), *port)
	if err != nil {
		fmt.Fprintf(stderr, "bad target: %v\n", err)
		return exitUsage
	}
	chain, err := Fetch(target, *timeout)
	if err != nil {
		fmt.Fprintf(stderr, "fetch failed: %v\n", err)
		return exitFetch
	}
	now := time.Now().UTC()
	var renderErr error
	if *asJSON {
		renderErr = FormatJSON(stdout, chain, now, *warnDays)
	} else {
		renderErr = FormatChain(stdout, chain, now, *warnDays)
	}
	if renderErr != nil {
		fmt.Fprintf(stderr, "render failed: %v\n", renderErr)
		return exitFetch
	}
	if Worst(chain, now, *warnDays) != StatusValid {
		return exitExpired
	}
	return exitOK
}
