package codecheck

import (
	"encoding/csv"
	"encoding/json"
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/text/unicode/norm"
)

// The source this checks: every non-test Go file of the module, vendor aside.
var roots = []string{"../../cmd", "../../internal"}

// The data folders whose values must not appear in the code.
var dataDirs = []string{"../../data", "../../../load/data"}

// Fixed by the brief, so they may be literals although a data file holds the
// same word or number.
var allowedStrings = map[string]string{
	"LOCAL": "lane name (2.2.1)", "SAME_PROVINCE": "lane name", "SAME_REGION": "lane name",
	"CROSS_REGION": "lane name", "motorbike": "vehicle of the distance rule (2.5.4)",
	"truck": "vehicle of the distance rule (2.5.4)",
}
var allowedInts = map[int64]string{
	0: "zero", 1: "one", 2: "two", 3: "three",
	5:    "volume divisor (2.2.2)",
	10:   "decimal base",
	100:  "percent",
	1000: "1,000 VND step and rounding (2.2.3, 2.2.4); grams per kg",
	500:  "half of 1,000 for rounding half up (2.2.4)",
}

func dataValues(t *testing.T) (map[string]string, map[int64]string) {
	t.Helper()
	strs, ints := map[string]string{}, map[int64]string{}
	for _, dir := range dataDirs {
		files, err := filepath.Glob(filepath.Join(dir, "*"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no data in %s: %v", dir, err)
		}
		for _, f := range files {
			raw, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			where := filepath.Base(f)
			switch filepath.Ext(f) {
			case ".json":
				dec := json.NewDecoder(strings.NewReader(string(raw)))
				dec.UseNumber()
				var v any
				if err := dec.Decode(&v); err != nil {
					t.Fatalf("%s: %v", f, err)
				}
				walk(v, where, where == "regions.json", strs, ints)
			case ".csv":
				rows, err := csv.NewReader(strings.NewReader(string(raw))).ReadAll()
				if err != nil {
					t.Fatalf("%s: %v", f, err)
				}
				for _, row := range rows[1:] {
					for _, cell := range row {
						strs[key(cell)] = where
					}
				}
			}
		}
	}
	return strs, ints
}

// walk collects the values of a JSON file. Keys are the file format (README
// 2.1), except where they are names: the provinces of regions.json and the hubs
// of a capacity board.
func walk(v any, where string, keysAreNames bool, strs map[string]string, ints map[int64]string) {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			if keysAreNames {
				strs[key(k)] = where
			}
			walk(e, where, strings.HasSuffix(k, "_kg_per_day"), strs, ints)
		}
	case []any:
		for _, e := range x {
			walk(e, where, false, strs, ints)
		}
	case string:
		strs[key(x)] = where
	case json.Number:
		if i, err := x.Int64(); err == nil {
			ints[i] = where
		}
	}
}

func key(s string) string { return strings.ToLower(norm.NFC.String(strings.TrimSpace(s))) }

// Calendar arithmetic, allowed in the date package only.
var calendar = map[int64]bool{30: true, 365: true, 400: true}

// literals calls f for every string literal and every decimal integer literal
// of the source. Hex literals (bit masks) and shift counts are not quantities.
func literals(t *testing.T, f func(pos token.Position, kind token.Token, lit string)) {
	t.Helper()
	fset := token.NewFileSet()
	n := 0
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			n++
			var s scanner.Scanner
			file := fset.AddFile(path, fset.Base(), len(src))
			s.Init(file, src, nil, 0) // comments are skipped
			prev := token.ILLEGAL
			for {
				pos, tok, lit := s.Scan()
				if tok == token.EOF {
					break
				}
				hex := strings.HasPrefix(lit, "0x") || strings.HasPrefix(lit, "0X")
				if tok == token.STRING || tok == token.INT && !hex && prev != token.SHL {
					f(fset.Position(pos), tok, lit)
				}
				prev = tok
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if n == 0 {
		t.Fatal("no source files found")
	}
}

// T-04: no number or name from a data folder is written in the code.
func TestNoDataValueInTheCode(t *testing.T) {
	strs, ints := dataValues(t)
	literals(t, func(pos token.Position, kind token.Token, lit string) {
		switch kind {
		case token.STRING:
			s, err := strconv.Unquote(lit)
			if err != nil {
				return
			}
			if where, ok := strs[key(s)]; ok && s != "" {
				if _, allowed := allowedStrings[s]; !allowed {
					t.Errorf("%s: %q is a value of %s", pos, s, where)
				}
			}
		case token.INT:
			i, err := strconv.ParseInt(strings.ReplaceAll(lit, "_", ""), 0, 64)
			if err != nil {
				return
			}
			if where, ok := ints[i]; ok {
				if _, allowed := allowedInts[i]; !allowed && !(calendar[i] && strings.Contains(pos.Filename, "internal/date/")) {
					t.Errorf("%s: %d is a value of %s", pos, i, where)
				}
			}
		}
	})
}

// T-03: the engine never asks what day it is.
func TestNoClock(t *testing.T) {
	literals(t, func(pos token.Position, kind token.Token, lit string) {
		if kind == token.STRING && lit == `"time"` {
			t.Errorf("%s: imports time", pos)
		}
	})
}
