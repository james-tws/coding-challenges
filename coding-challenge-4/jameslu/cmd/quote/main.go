// Command quote reads one order per line as JSON on stdin and writes one quote
// per line on stdout (README 2.7). The data folder is the only argument;
// run.sh resolves it (I-19).
//
// Data is loaded once. Lines are read and answered one at a time, through
// buffers; the output is flushed whenever no more input is waiting, so a caller
// that waits for each answer gets it at once and a file is still written in
// large blocks.
package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	"mergerday/internal/dataset"
	"mergerday/internal/engine"
	"mergerday/internal/order"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run returns the exit code: 0 when every line was answered, 1 when a line
// breaks the input promises (I-24) or the output fails, 2 for bad arguments or
// data (I-18).
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "usage: quote <data-folder>")
		return 2
	}
	data, err := dataset.Load(args[0])
	if err != nil {
		fmt.Fprintln(stderr, "quote: data:", err)
		return 2
	}
	eng, err := engine.New(data)
	if err != nil {
		fmt.Fprintln(stderr, "quote: data:", err)
		return 2
	}

	in := bufio.NewReaderSize(stdin, 1<<16)
	out := bufio.NewWriterSize(stdout, 1<<16)
	var line, buf []byte
	for n := 1; ; n++ {
		line, err = readLine(in, line[:0])
		if err != nil && !errors.Is(err, io.EOF) {
			fmt.Fprintln(stderr, "quote: reading input:", err)
			out.Flush()
			return 1
		}
		eof := errors.Is(err, io.EOF)
		if text := bytes.TrimSpace(line); len(text) > 0 { // I-17: blank lines get no answer
			o, perr := order.Parse(text)
			if perr == nil {
				q, qerr := eng.Quote(o)
				if qerr == nil {
					buf = append(q.AppendJSON(buf[:0]), '\n')
					out.Write(buf)
				}
				perr = qerr
			}
			if perr != nil {
				out.Flush()
				fmt.Fprintf(stderr, "quote: line %d: %v\n", n, perr)
				return 1
			}
		}
		if eof {
			break
		}
		if in.Buffered() == 0 { // the next read may wait: answer what we have
			if err := out.Flush(); err != nil {
				fmt.Fprintln(stderr, "quote: writing output:", err)
				return 1
			}
		}
	}
	if err := out.Flush(); err != nil {
		fmt.Fprintln(stderr, "quote: writing output:", err)
		return 1
	}
	return 0
}

// readLine appends one line, without its line end, to dst. It returns io.EOF
// with the last line when the input ends.
func readLine(r *bufio.Reader, dst []byte) ([]byte, error) {
	for {
		chunk, err := r.ReadSlice('\n')
		dst = append(dst, chunk...)
		if err == bufio.ErrBufferFull {
			continue
		}
		dst = bytes.TrimRight(dst, "\r\n")
		return dst, err
	}
}
