package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"mergerday/internal/scenario"
)

// scenarioSets are the worked examples and our own data sets (requirements
// §11). Each set runs every block in a fresh engine, in process, so `go test`
// covers them all. A set with no data folder of its own uses the example data.
var scenarioSets = []struct{ name, file, data string }{
	{"worked-examples", "../../../examples/worked-examples.json", data},
	{"ds-a", "../../testdata/ds-a/scenarios.json", "../../testdata/ds-a/data"},
	{"ds-b", "../../testdata/ds-b/scenarios.json", "../../testdata/ds-b/data"},
	{"ds-c", "../../testdata/ds-c/scenarios.json", "../../testdata/ds-c/data"},
	{"ds-d", "../../testdata/ds-d/scenarios.json", "../../testdata/ds-d/data"},
	{"ds-e", "../../testdata/ds-e/scenarios.json", data},
	{"boundaries", "../../testdata/boundaries/scenarios.json", data},
	{"judge-j1", "../../testdata/judge-j1/scenarios.json", "../../testdata/judge-j1/data"},
	{"judge-j2", "../../testdata/judge-j2/scenarios.json", "../../testdata/judge-j2/data"},
}

func TestScenarioSets(t *testing.T) {
	for _, set := range scenarioSets {
		t.Run(set.name, func(t *testing.T) {
			blocks, err := scenario.Load(set.file)
			if err != nil {
				t.Fatal(err)
			}
			for _, b := range blocks {
				in, err := scenario.Input(b)
				if err != nil {
					t.Fatalf("%s: %v", b.Name, err)
				}
				var out, errOut bytes.Buffer
				if code := run([]string{set.data}, bytes.NewReader(in), &out, &errOut); code != 0 {
					t.Errorf("%s: exit %d: %s", b.Name, code, errOut.String())
					continue
				}
				lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
				if diffs := scenario.Compare(b.Expected, lines); len(diffs) > 0 {
					t.Errorf("%s:\n  %s", b.Name, strings.Join(diffs, "\n  "))
				}
			}
		})
	}
}

// Every scenario file under testdata must be in the list above.
func TestEveryDataSetIsRun(t *testing.T) {
	dirs, err := filepath.Glob("../../testdata/*/scenarios.json")
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, s := range scenarioSets {
		listed[s.name] = true
	}
	for _, d := range dirs {
		if name := filepath.Base(filepath.Dir(d)); !listed[name] {
			t.Errorf("%s has no entry in scenarioSets", name)
		}
	}
}

// T-05: a quote depends only on the order, the data and the earlier orders of
// the run, so the same input gives the same output, byte for byte.
func TestSameInputSameOutput(t *testing.T) {
	for _, set := range scenarioSets {
		blocks, err := scenario.Load(set.file)
		if err != nil {
			t.Fatal(err)
		}
		var in []byte
		for _, b := range blocks {
			lines, err := scenario.Input(b)
			if err != nil {
				t.Fatal(err)
			}
			in = append(in, lines...)
		}
		var first, second, errOut bytes.Buffer
		if run([]string{set.data}, bytes.NewReader(in), &first, &errOut) != 0 ||
			run([]string{set.data}, bytes.NewReader(in), &second, &errOut) != 0 {
			t.Fatalf("%s: %s", set.name, errOut.String())
		}
		if first.Len() == 0 || !bytes.Equal(first.Bytes(), second.Bytes()) {
			t.Errorf("%s: two runs of the same input differ", set.name)
		}
	}
}
