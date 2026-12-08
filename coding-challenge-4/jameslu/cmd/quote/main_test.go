package main

import (
	"bufio"
	"bytes"
	"io"
	"strings"
	"testing"
	"time"
)

const data = "../../data"

const in0001 = `{"order_id": "order-0001", "created_at": "2025-06-30", "weight_g": 1500, "from": {"ward": "Phú Cường", "district": "Thủ Dầu Một", "province": "Bình Dương"}, "to": {"ward": "Bến Nghé", "district": "Quận 1", "province": "Hồ Chí Minh"}}`
const out0001 = `{"order_id": "order-0001", "status": "quoted", "lane": "SAME_REGION", "chargeable_g": 1500, "base": 35000, "surcharge": 1050, "total": 36000, "distance_km": null, "pickup_date": "2025-06-30", "promised_date": "2025-07-02", "duplicate": false, "reason": null}`
const out0001dup = `{"order_id": "order-0001", "status": "quoted", "lane": "SAME_REGION", "chargeable_g": 1500, "base": 35000, "surcharge": 1050, "total": 36000, "distance_km": null, "pickup_date": "2025-06-30", "promised_date": "2025-07-02", "duplicate": true, "reason": null}`

func runWith(t *testing.T, args []string, input string) (string, string, int) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(args, strings.NewReader(input), &out, &errOut)
	return out.String(), errOut.String(), code
}

func TestEmptyInputGivesEmptyOutput(t *testing.T) {
	out, errOut, code := runWith(t, []string{data}, "")
	if out != "" || code != 0 {
		t.Fatalf("out %q, stderr %q, exit %d", out, errOut, code)
	}
}

func TestOneLineInOneLineOut(t *testing.T) {
	out, errOut, code := runWith(t, []string{data}, in0001+"\n")
	if out != out0001+"\n" || code != 0 {
		t.Fatalf("out %q, stderr %q, exit %d", out, errOut, code)
	}
}

func TestLastLineWithoutNewlineCRLFAndBlankLines(t *testing.T) {
	// I-17: blank lines give no output; \r is stripped.
	input := "\n" + in0001 + "\r\n\r\n   \n" + in0001
	out, errOut, code := runWith(t, []string{data}, input)
	if out != out0001+"\n"+out0001dup+"\n" || code != 0 {
		t.Fatalf("out %q, stderr %q, exit %d", out, errOut, code)
	}
}

func TestABrokenLineStopsTheRunAndNamesTheLine(t *testing.T) {
	// I-24: a line that breaks the promises of README 2.7.
	out, errOut, code := runWith(t, []string{data}, in0001+"\nnot json\n"+in0001+"\n")
	if out != out0001+"\n" {
		t.Errorf("the lines before must be written: %q", out)
	}
	if code != 1 || !strings.Contains(errOut, "line 2") {
		t.Errorf("stderr %q, exit %d", errOut, code)
	}
}

func TestBadDataFolder(t *testing.T) {
	_, errOut, code := runWith(t, []string{t.TempDir()}, in0001+"\n")
	if code != 2 || errOut == "" {
		t.Errorf("stderr %q, exit %d", errOut, code)
	}
	_, _, code = runWith(t, nil, "")
	if code != 2 {
		t.Errorf("no data folder argument: exit %d", code)
	}
}

func TestAnswersEachLineBeforeTheNextArrives(t *testing.T) {
	// Input is read and output written one line at a time: a caller that waits
	// for each answer before sending the next line must not hang.
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	done := make(chan int, 1)
	go func() {
		done <- run([]string{data}, inR, outW, io.Discard)
		outW.Close()
	}()
	answers := bufio.NewReader(outR)
	for i := 0; i < 2; i++ {
		if _, err := io.WriteString(inW, in0001+"\n"); err != nil {
			t.Fatal(err)
		}
		got := make(chan string, 1)
		go func() { s, _ := answers.ReadString('\n'); got <- s }()
		select {
		case s := <-got:
			if !strings.HasPrefix(s, `{"order_id": "order-0001"`) {
				t.Fatalf("answer %d: %q", i+1, s)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("no answer to line %d while the input stays open", i+1)
		}
	}
	inW.Close()
	if code := <-done; code != 0 {
		t.Fatalf("exit %d", code)
	}
}
