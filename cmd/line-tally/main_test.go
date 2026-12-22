package main

import (
	"errors"
	"strings"
	"testing"
	"testing/iotest"
)

func TestReportLines(t *testing.T) {
	for _, tc := range []struct{ input, expected string }{
		{"", "lines=0 nonblank=0\n"},
		{"sun\n   \nmoon", "lines=3 nonblank=2\n"},
		{"\t\r\nstar\r\n", "lines=2 nonblank=1\n"},
	} {
		var out strings.Builder
		if err := reportLines(strings.NewReader(tc.input), &out); err != nil {
			t.Fatal(err)
		}
		if got := out.String(); got != tc.expected {
			t.Errorf("reportLines(%q) = %q; want %q", tc.input, got, tc.expected)
		}
	}
}

func TestReadFailureDoesNotPrintPartialCounts(t *testing.T) {
	var out strings.Builder
	fail := errors.New("read failed")
	err := reportLines(iotest.ErrReader(fail), &out)
	if !errors.Is(err, fail) || out.Len() != 0 {
		t.Fatalf("want input failure and no output; got %v and %q", err, out.String())
	}
}
