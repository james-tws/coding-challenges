// Command check verifies invariants over one run of the engine (package
// internal/check): line count, duplicates, the shape and arithmetic of each
// line, dates, and booked weight per hub and day within capacity.
//
//	check <data-folder> <orders.jsonl> <quotes.jsonl>
//
// Exit 0 when every invariant holds, 1 when one does not, 2 on bad arguments.
package main

import (
	"fmt"
	"os"

	"mergerday/internal/check"
	"mergerday/internal/dataset"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: check <data-folder> <orders.jsonl> <quotes.jsonl>")
		os.Exit(2)
	}
	data, err := dataset.Load(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "check: data:", err)
		os.Exit(2)
	}
	orders, err := os.Open(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, "check:", err)
		os.Exit(2)
	}
	defer orders.Close()
	quotes, err := os.Open(os.Args[3])
	if err != nil {
		fmt.Fprintln(os.Stderr, "check:", err)
		os.Exit(2)
	}
	defer quotes.Close()

	r, err := check.Run(data, orders, quotes)
	if err != nil {
		fmt.Fprintln(os.Stderr, "check:", err)
		os.Exit(2)
	}
	for _, v := range r.Violations {
		fmt.Println(v)
	}
	fmt.Printf("%d lines: %d quoted, %d rejected, %d duplicates; %d hub-days; %d violations\n",
		r.Lines, r.Quoted, r.Rejected, r.Duplicates, r.Hubs, r.Count)
	if r.Count > 0 {
		os.Exit(1)
	}
}
