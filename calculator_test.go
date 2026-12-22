package main

import (
	"strings"
	"testing"
)

func TestCalculatorReadsEveryLineAndReturnsAtEOF(t *testing.T) {
	var out strings.Builder
	if err := run(strings.NewReader("3 + 4\n9 / 2\n"), &out); err != nil {
		t.Fatal(err)
	}
	for _, result := range []string{"Result: 7", "Result: 4"} {
		if !strings.Contains(out.String(), result) {
			t.Fatalf("missing %s in %q", result, out.String())
		}
	}
}

func TestInvalidArithmeticDoesNotStopTheNextCalculation(t *testing.T) {
	var out strings.Builder
	if err := run(strings.NewReader("8 / 0\nwrong\n6  *  4\nexit\n1 + 8\n"), &out); err != nil {
		t.Fatal(err)
	}
	for _, result := range []string{"cannot divide by zero", "expected two integers", "Result: 24"} {
		if !strings.Contains(out.String(), result) {
			t.Fatalf("missing %s in %q", result, out.String())
		}
	}
	if strings.Contains(out.String(), "Result: 9") {
		t.Fatalf("processed a command after exit: %q", out.String())
	}
}
