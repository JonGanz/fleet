package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/JonGanz/fleet/internal/cli"
)

// maxSendWait caps --wait so a typo can't leave the command hanging.
const maxSendWait = 5 * time.Minute

// SendReport is the `fleet-run send --json` output.
type SendReport struct {
	Target string   `json:"target"`
	Window string   `json:"window"`
	Alive  bool     `json:"alive"`
	Sent   bool     `json:"sent"`
	Lines  []string `json:"lines"`
}

// sendOpts is the parsed `fleet-run send` command line.
type sendOpts struct {
	asJSON  bool
	label   string
	lines   int
	noEnter bool
	text    string
	wait    time.Duration
}

// runSend implements `fleet-run send <repo:run-name> [flags] [text]`: it types
// text into the window's pane, then prints the pane's tail after a settle delay.
func runSend(o sendOpts) error {
	if o.lines < 1 || o.lines > maxLogLines {
		return cli.Usagef("--lines must be between 1 and %d (got %d)", maxLogLines, o.lines)
	}
	if o.wait < 0 || o.wait > maxSendWait {
		return cli.Usagef("--wait must be between 0 and %s (got %s)", maxSendWait, o.wait)
	}
	if strings.ContainsRune(o.text, 0) {
		return cli.Usagef("text must not contain NUL bytes")
	}
	if o.noEnter && o.text == "" {
		return cli.Usagef("--no-enter needs text to type")
	}

	pane, err := resolvePane(o.label)
	if err != nil {
		return err
	}
	if !pane.Alive {
		return fmt.Errorf("%s has exited (see `fleet-run logs %s`); `fleet-run start` respawns it", o.label, o.label)
	}

	lines := splitSendLines(o.text)
	for i, line := range lines {
		if line != "" {
			if err := runTmux(sendLiteralArgs(pane.WindowID, line)...); err != nil {
				return fmt.Errorf("send to window %q: %w", pane.Window, err)
			}
		}
		if i == len(lines)-1 && o.noEnter {
			break
		}
		if err := runTmux(sendEnterArgs(pane.WindowID)...); err != nil {
			return fmt.Errorf("send to window %q: %w", pane.Window, err)
		}
	}

	time.Sleep(o.wait)
	captured, err := capturePane(pane, o.lines)
	if err != nil {
		return err
	}
	report := SendReport{Target: o.label, Window: pane.Window, Alive: pane.Alive, Sent: true, Lines: lastLines(captured, o.lines)}
	if o.asJSON {
		return cli.PrintJSON(report)
	}
	for _, l := range report.Lines {
		fmt.Println(l)
	}
	return nil
}

// splitSendLines splits text into the lines typed one at a time. CRLF and
// lone CR count as line breaks, and one trailing break is dropped so
// "cmd\n" types the same as "cmd". Empty text gives one empty line (Enter
// alone).
func splitSendLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = strings.TrimSuffix(text, "\n")
	return strings.Split(text, "\n")
}
