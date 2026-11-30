// Package scenario runs scenario files in the format of
// examples/worked-examples.json against the engine and reports field-level
// differences. Each block runs in a fresh engine process, so it starts from
// empty hubs (I-22).
package scenario

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"reflect"
	"strconv"
	"strings"
)

// Block is one scenario: orders sent in one run and the lines expected back.
type Block struct {
	Name     string            `json:"name"`
	Orders   []json.RawMessage `json:"orders"`
	Expected []json.RawMessage `json:"expected"`
}

// Load reads a scenario file.
func Load(path string) ([]Block, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var blocks []Block
	if err := json.Unmarshal(raw, &blocks); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(blocks) == 0 {
		return nil, fmt.Errorf("%s: no blocks", path)
	}
	return blocks, nil
}

// Input renders the orders of a block as JSON lines. Each order is compacted
// as is, so number tokens such as 1500.0 reach the engine unchanged.
func Input(b Block) ([]byte, error) {
	var buf bytes.Buffer
	for i, o := range b.Orders {
		if err := json.Compact(&buf, o); err != nil {
			return nil, fmt.Errorf("order %d: %w", i+1, err)
		}
		buf.WriteByte('\n')
	}
	return buf.Bytes(), nil
}

// Run sends the orders of a block to a fresh engine process and returns its
// output lines.
func Run(b Block, command []string) ([]string, error) {
	in, err := Input(b)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Stdin = bytes.NewReader(in)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", strings.Join(command, " "), err)
	}
	return splitLines(out), nil
}

func splitLines(out []byte) []string {
	var lines []string
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	return lines
}

// Compare lists every difference between the expected and the actual lines.
// Numbers are compared by their JSON token, so 36000.0 differs from 36000;
// strings by their value, so "<" equals "<". Key order matters.
func Compare(expected []json.RawMessage, actual []string) []string {
	var diffs []string
	for i := 0; i < len(expected) || i < len(actual); i++ {
		diffs = append(diffs, compareLine(i, expected, actual)...)
	}
	return diffs
}

// MatchedLines counts the expected lines that the actual output matches exactly.
func MatchedLines(expected []json.RawMessage, actual []string) int {
	n := 0
	for i := range expected {
		if len(compareLine(i, expected, actual)) == 0 {
			n++
		}
	}
	return n
}

func compareLine(i int, expected []json.RawMessage, actual []string) []string {
	at := fmt.Sprintf("line %d", i+1)
	if i >= len(actual) {
		return []string{fmt.Sprintf("%s: missing, expected %s", at, compactString(expected[i]))}
	}
	if i >= len(expected) {
		return []string{fmt.Sprintf("%s: unexpected output %s", at, actual[i])}
	}
	expKeys, expVals, err := parseObject(expected[i])
	if err != nil {
		return []string{fmt.Sprintf("%s: expected line is not a JSON object: %v", at, err)}
	}
	if id, ok := expVals["order_id"].(string); ok {
		at = fmt.Sprintf("%s (%s)", at, id)
	}
	actKeys, actVals, err := parseObject([]byte(actual[i]))
	if err != nil {
		return []string{fmt.Sprintf("%s: not a JSON object (%v): %s", at, err, actual[i])}
	}

	var diffs []string
	for _, k := range expKeys {
		got, ok := actVals[k]
		if !ok {
			diffs = append(diffs, fmt.Sprintf("%s: missing key %s", at, k))
			continue
		}
		if !sameValue(expVals[k], got) {
			diffs = append(diffs, fmt.Sprintf("%s: %s: expected %s, got %s", at, k, render(expVals[k]), render(got)))
		}
	}
	for _, k := range actKeys {
		if _, ok := expVals[k]; !ok {
			diffs = append(diffs, fmt.Sprintf("%s: unexpected key %s", at, k))
		}
	}
	if len(diffs) == 0 && !reflect.DeepEqual(expKeys, actKeys) {
		diffs = append(diffs, fmt.Sprintf("%s: key order: expected %v, got %v", at, expKeys, actKeys))
	}
	return diffs
}

// parseObject decodes one JSON object, keeping its key order and number tokens.
func parseObject(raw []byte) ([]string, map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return nil, nil, err
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return nil, nil, errors.New("does not start with {")
	}
	var keys []string
	vals := map[string]any{}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, nil, err
		}
		key, ok := tok.(string)
		if !ok {
			return nil, nil, fmt.Errorf("key %v is not a string", tok)
		}
		if _, dup := vals[key]; dup {
			return nil, nil, fmt.Errorf("duplicate key %s", key)
		}
		var v any
		if err := dec.Decode(&v); err != nil {
			return nil, nil, err
		}
		keys = append(keys, key)
		vals[key] = v
	}
	if _, err := dec.Token(); err != nil { // closing }
		return nil, nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, nil, errors.New("trailing data after the object")
	}
	return keys, vals, nil
}

func sameValue(a, b any) bool {
	return reflect.DeepEqual(a, b) // json.Number compares by token text
}

func render(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case json.Number:
		return string(x)
	case string:
		return strconv.Quote(x)
	case bool:
		return strconv.FormatBool(x)
	default:
		return fmt.Sprint(x)
	}
}

func compactString(raw json.RawMessage) string {
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		return string(raw)
	}
	return buf.String()
}
