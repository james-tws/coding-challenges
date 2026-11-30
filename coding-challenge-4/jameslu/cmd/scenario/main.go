// Command scenario runs a scenario file (the format of
// examples/worked-examples.json) against an engine command. Each block runs in
// a fresh process, so it starts from empty hubs.
//
//	scenario <scenario-file> <command> [args...]
//
// It prints PASS or FAIL per block with every differing field, then a summary,
// and exits 1 when any block fails.
package main

import (
	"fmt"
	"os"

	"mergerday/internal/scenario"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: scenario <scenario-file> <command> [args...]")
		os.Exit(2)
	}
	blocks, err := scenario.Load(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "scenario:", err)
		os.Exit(2)
	}
	command := os.Args[2:]

	passed, lines, matched := 0, 0, 0
	for _, b := range blocks {
		lines += len(b.Expected)
		actual, err := scenario.Run(b, command)
		if err != nil {
			fmt.Printf("FAIL %s\n  engine error: %v\n", b.Name, err)
			continue
		}
		matched += scenario.MatchedLines(b.Expected, actual)
		diffs := scenario.Compare(b.Expected, actual)
		if len(diffs) == 0 {
			passed++
			fmt.Printf("PASS %s\n", b.Name)
			continue
		}
		fmt.Printf("FAIL %s\n", b.Name)
		for _, d := range diffs {
			fmt.Printf("  %s\n", d)
		}
	}
	fmt.Printf("\n%d/%d blocks pass, %d/%d lines match\n", passed, len(blocks), matched, lines)
	if passed != len(blocks) {
		os.Exit(1)
	}
}
