package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "portalloc:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("portalloc", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	rangeText := fs.String("range", "", "inclusive port range")
	lease := fs.Duration("lease", 60*time.Second, "lease duration")
	statePath := fs.String("state", ".portalloc.json", "state file")
	releasePort := fs.Int("release", 0, "release port")
	list := fs.Bool("list", false, "list reservations")
	asJSON := fs.Bool("json", false, "json output")
	note := fs.String("note", "", "reservation note")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *rangeText == "" {
		return fmt.Errorf("--range is required")
	}
	low, high, err := ParseRange(*rangeText)
	if err != nil {
		return err
	}
	a, err := NewAllocator(low, high, *lease, *statePath)
	if err != nil {
		return err
	}
	if *releasePort != 0 {
		if err := a.Release(*releasePort); err != nil {
			return err
		}
		if *asJSON {
			return json.NewEncoder(out).Encode(map[string]any{"released": *releasePort})
		}
		_, err := fmt.Fprintf(out, "released %d\n", *releasePort)
		return err
	}
	if *list {
		items := a.List()
		if *asJSON {
			return json.NewEncoder(out).Encode(items)
		}
		for _, item := range items {
			fmt.Fprintf(out, "%d\t%s", item.Port, item.LeaseUntil.Format(time.RFC3339))
			if item.Note != "" {
				fmt.Fprintf(out, "\t%s", item.Note)
			}
			fmt.Fprintln(out)
		}
		return nil
	}
	res, err := a.Reserve(*note)
	if err != nil {
		return err
	}
	if *asJSON {
		return json.NewEncoder(out).Encode(res)
	}
	_, err = fmt.Fprintf(out, "%d\n", res.Port)
	return err
}
