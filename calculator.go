package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func calculate(fields []string) (int, error) {
	if len(fields) != 3 {
		return 0, fmt.Errorf("expected two integers and an operator")
	}
	left, leftErr := strconv.Atoi(fields[0])
	right, rightErr := strconv.Atoi(fields[2])
	if leftErr != nil || rightErr != nil {
		return 0, fmt.Errorf("operands must be integers")
	}
	switch fields[1] {
	case "+":
		return left + right, nil
	case "-":
		return left - right, nil
	case "*":
		return left * right, nil
	case "/":
		if right == 0 {
			return 0, fmt.Errorf("cannot divide by zero")
		}
		return left / right, nil
	default:
		return 0, fmt.Errorf("unknown operator")
	}
}

func run(in io.Reader, out io.Writer) error {
	fmt.Fprintln(out, "Hi Abhishek.Veeramalla, I am a calculator app ....")
	scanner := bufio.NewScanner(in)
	for {
		fmt.Fprint(out, "Enter a calculation (for example, 1 + 2) or exit: ")
		if !scanner.Scan() {
			return scanner.Err()
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "exit" {
			return nil
		}
		result, err := calculate(strings.Fields(line))
		if err != nil {
			fmt.Fprintf(out, "Invalid calculation: %s\n", err)
			continue
		}
		fmt.Fprintf(out, "Result: %d\n", result)
	}
}

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
