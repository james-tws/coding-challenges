package codecheck

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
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

// Numbers the brief fixes, or that arithmetic needs, may be literals only in the
// places named here, although a data file holds the same number. A place is a
// directory; constOnly means inside a const declaration there.
type place struct {
	dir       string
	constOnly bool
}

var (
	pricingConsts = place{"internal/pricing/", true}
	datePkg       = place{"internal/date/", false}
	numPkg        = place{"internal/num/", false}
	quotePkg      = place{"internal/quote/", false}
	checkTool     = place{"internal/check/", false} // restates the brief's rounding on its own
)

var allowedInts = map[int64]struct {
	why   string
	where []place
}{
	5:    {"volume divisor (2.2.2); calendar arithmetic", []place{pricingConsts, datePkg}},
	10:   {"decimal base", []place{numPkg, datePkg, quotePkg, checkTool}},
	30:   {"calendar arithmetic", []place{datePkg}},
	100:  {"percent (2.2.3); calendar arithmetic", []place{pricingConsts, datePkg, checkTool}},
	365:  {"calendar arithmetic", []place{datePkg}},
	400:  {"calendar arithmetic", []place{datePkg}},
	500:  {"half of 1,000 for rounding half up (2.2.4)", []place{checkTool}},
	1000: {"1,000 VND step and rounding (2.2.3, 2.2.4); year digits", []place{pricingConsts, datePkg, checkTool}},
}

// smallInt is true for 0 to 3, which code needs everywhere (indexes, lengths,
// the scale of kg to g). The data uses them too (transit days, a 3 % step), so
// this check cannot see a hardcoded one; the data sets with other values
// (testdata/ds-*) are what catch it.
func smallInt(i int64) bool { return i >= 0 && i <= 3 }

// intAllowed reports whether a decimal literal that equals a data value may
// stand at this place of the source.
func intAllowed(path string, i int64, inConst bool) bool {
	if smallInt(i) {
		return true
	}
	a, ok := allowedInts[i]
	if !ok {
		return false
	}
	path = filepath.ToSlash(path)
	for _, p := range a.where {
		if strings.Contains(path, p.dir) && (inConst || !p.constOnly) {
			return true
		}
	}
	return false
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

// literal is one string literal or decimal integer literal of the source.
type literal struct {
	pos     token.Position
	kind    token.Token
	lit     string
	inConst bool // inside a const declaration
}

// scan returns the literals of one file. Comments are skipped. Hex literals
// (bit masks) and shift counts are not quantities.
func scan(fset *token.FileSet, path string, src []byte) []literal {
	var s scanner.Scanner
	file := fset.AddFile(path, fset.Base(), len(src))
	s.Init(file, src, nil, 0)
	var out []literal
	prev := token.ILLEGAL
	inConst, depth := false, 0 // depth > 0: inside const ( ... )
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			return out
		}
		switch {
		case prev == token.CONST && tok == token.LPAREN:
			depth = 1
		case prev == token.CONST:
			inConst = true // one const spec, up to the end of its line
		case depth > 0 && tok == token.LPAREN:
			depth++
		case depth > 0 && tok == token.RPAREN:
			depth--
		case depth == 0 && tok == token.SEMICOLON:
			inConst = false
		}
		hex := strings.HasPrefix(lit, "0x") || strings.HasPrefix(lit, "0X")
		if tok == token.STRING || tok == token.INT && !hex && prev != token.SHL {
			out = append(out, literal{fset.Position(pos), tok, lit, inConst || depth > 0})
		}
		prev = tok
	}
}

// literals calls f for every literal of every non-test Go file under roots.
func literals(t *testing.T, f func(literal)) {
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
			for _, l := range scan(fset, path, src) {
				f(l)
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
	literals(t, func(l literal) {
		switch l.kind {
		case token.STRING:
			s, err := strconv.Unquote(l.lit)
			if err != nil {
				return
			}
			if where, ok := strs[key(s)]; ok && s != "" {
				if _, allowed := allowedStrings[s]; !allowed {
					t.Errorf("%s: %q is a value of %s", l.pos, s, where)
				}
			}
		case token.INT:
			i, err := strconv.ParseInt(strings.ReplaceAll(l.lit, "_", ""), 0, 64)
			if err != nil {
				return
			}
			if where, ok := ints[i]; ok && !intAllowed(l.pos.Filename, i, l.inConst) {
				t.Errorf("%s: %d is a value of %s", l.pos, i, where)
			}
		}
	})
}

// The check itself: a number the brief fixes is allowed only at its named
// place, and a data number anywhere else is caught (judge review F-1).
func TestIntAllowedOnlyAtItsPlace(t *testing.T) {
	cases := []struct {
		path    string
		i       int64
		inConst bool
		want    bool
	}{
		{"../../internal/pricing/pricing.go", 1000, true, true},
		{"../../internal/pricing/pricing.go", 1000, false, false}, // first_block_g written in a function
		{"../../internal/pricing/pricing.go", 100, false, false},
		{"../../internal/pricing/pricing.go", 500, true, false}, // extra_block_g, even as a constant
		{"../../internal/engine/price.go", 1000, true, false},
		{"../../internal/engine/price.go", 500, false, false},
		{"../../internal/engine/dispatch.go", 15000, true, false},
		{"../../internal/check/check.go", 500, false, true},
		{"../../internal/date/date.go", 365, false, true},
		{"../../internal/engine/engine.go", 365, false, false},
		{"../../internal/quote/quote.go", 10, false, true},
		{"../../internal/engine/price.go", 10, false, false},
		{"../../internal/engine/price.go", 3, false, true}, // 0 to 3: see smallInt
	}
	for _, c := range cases {
		if got := intAllowed(c.path, c.i, c.inConst); got != c.want {
			t.Errorf("intAllowed(%s, %d, const=%v) = %v, want %v", c.path, c.i, c.inConst, got, c.want)
		}
	}
}

func TestScanMarksConstDeclarations(t *testing.T) {
	src := []byte("package p\n\nconst (\n\tA = 1000\n\tB = (2 + 5)\n)\n\nconst C = 100\n\nvar d = 1000 / 100\n\nfunc f() int { return 0x0f << 4 }\n")
	var got []string
	for _, l := range scan(token.NewFileSet(), "p.go", src) {
		got = append(got, fmt.Sprintf("%s:%v", l.lit, l.inConst))
	}
	want := "1000:true 2:true 5:true 100:true 1000:false 100:false"
	if strings.Join(got, " ") != want {
		t.Errorf("got %q, want %q", strings.Join(got, " "), want)
	}
}

// T-03: the engine never asks what day it is.
func TestNoClock(t *testing.T) {
	literals(t, func(l literal) {
		if l.kind == token.STRING && l.lit == `"time"` {
			t.Errorf("%s: imports time", l.pos)
		}
	})
}
