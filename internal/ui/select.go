// Package ui renders candidate choices and handles interactive selection.
package ui

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	colorReset = "\033[0m"
	colorCyan  = "\033[36m"
	colorDim   = "\033[2m"
)

// Select displays candidates and reads the user's choice from in.
// Returns empty string when the user aborts (0, q, quit, exit, or EOF).
// Typing "e" or "edit" lets the user type a custom commit message.
func Select(in io.Reader, out io.Writer, choices []string) (string, error) {
	for i, c := range choices {
		fmt.Fprintf(out, "  %s%d.%s %s\n", colorCyan, i+1, colorReset, c)
	}
	fmt.Fprintf(out, "%sEnter number to commit (0 to abort, e to edit): %s", colorDim, colorReset)

	r := bufio.NewReader(in)
	for {
		line, err := r.ReadString('\n')
		answer := strings.ToLower(strings.TrimSpace(line))
		switch {
		case answer == "" && err != nil:
			return "", nil
		case answer == "0" || answer == "q" || answer == "quit" || answer == "exit":
			return "", nil
		case answer == "e" || answer == "edit":
			edited, editErr := promptLine(r, out, "Commit message: ")
			if editErr != nil {
				return "", editErr
			}
			if edited != "" {
				return edited, nil
			}
		default:
			n, convErr := strconv.Atoi(answer)
			if convErr == nil && n >= 1 && n <= len(choices) {
				return choices[n-1], nil
			}
			fmt.Fprintf(out, "Invalid choice %q. Enter 1-%d, e, or 0: ", answer, len(choices))
		}
		if err != nil {
			return "", nil
		}
	}
}

func promptLine(r *bufio.Reader, out io.Writer, label string) (string, error) {
	fmt.Fprint(out, label)
	line, err := r.ReadString('\n')
	if err != nil && strings.TrimSpace(line) == "" {
		return "", err
	}
	return strings.TrimSpace(line), nil
}
