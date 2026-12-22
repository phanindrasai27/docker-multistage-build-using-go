package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func reportLines(input io.Reader, output io.Writer) error {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4*1024), 1024*1024)
	count, nonblank := 0, 0
	for scanner.Scan() {
		count++
		if strings.TrimSpace(scanner.Text()) != "" {
			nonblank++
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan input: %w", err)
	}
	_, err := fmt.Fprintf(output, "lines=%d nonblank=%d\n", count, nonblank)
	return err
}

func main() {
	if err := reportLines(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
