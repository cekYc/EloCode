package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

const pollInterval = 3 * time.Second

var fixCmd = &cobra.Command{
	Use:   "fix <file>",
	Short: "Push a buggy file and wait for a solution",
	Long: `Submits a file to the arena and shows solutions as they arrive.

With --apply, the solution you accept in the web app is written to your file.
Masked names are translated back to yours, and the original is kept as
<file>.bak. If secrets were redacted from your code, the solution is saved as
<name>.fixed.<ext> instead, so your real values are never overwritten.

Examples:
  elocode fix main.go --bounty 100 --apply
  elocode fix server.py --desc "KeyError on startup" --timeout 30m`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		file := args[0]
		apply, _ := cmd.Flags().GetBool("apply")
		bounty, _ := cmd.Flags().GetInt("bounty")
		desc, _ := cmd.Flags().GetString("desc")
		timeout, _ := cmd.Flags().GetDuration("timeout")

		raw, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("cannot read %s: %w", file, err)
		}
		code := string(raw)
		lang := detectLang(file)
		if lang == "" {
			return fmt.Errorf("could not detect the language of %s from its extension", file)
		}
		if desc == "" {
			desc = "Help fix a bug in this file"
		}

		c := newClient()
		if err := c.requireAuth(); err != nil {
			return err
		}

		// The same masking the server applies, to learn which name became which.
		names := nameFlags(cmd)
		anon, err := c.anonymize(code, lang, names)
		if err != nil {
			return err
		}
		if err := confirmVisible(cmd, anon.VisibleNames); err != nil {
			return err
		}
		var q Question
		if err := c.do("POST", "/questions", map[string]any{
			"title": "Fix " + filepath.Base(file), "description": desc, "code": code, "language": lang,
			"tags": []string{"live-fix"}, "bounty": bounty, "keepNames": names.keep, "hideNames": names.hide,
		}, &q); err != nil {
			return err
		}
		url := fmt.Sprintf("%s/arena/%s", strings.TrimRight(c.cfg.WebBase, "/"), q.ID)
		fmt.Printf("✓ Shared with %d secret(s) redacted and %d name(s) masked, bounty %d\n  %s\n\n",
			anon.SecretsRedacted, anon.IdentifiersAnonymized, q.Bounty, url)
		fmt.Printf("Waiting up to %v for solutions. Accept one in the web app to finish.\n\n", timeout)

		accepted := c.waitForAccepted(q.ID, timeout, func(a Answer) {
			printSolution(a, restoreNames(a.Code, anon.NameMappings))
		})
		if accepted == nil {
			fmt.Printf("Stopped waiting. Your question stays open: %s\n", url)
			return nil
		}

		fmt.Println("✓ Solution accepted.")
		if !apply {
			fmt.Printf("Copy the code above into %s, or use --apply next time.\n", file)
			return nil
		}
		if strings.TrimSpace(accepted.Code) == "" {
			fmt.Println("It has no code, so there is nothing to apply.")
			return nil
		}
		written, backup, err := writePatch(file, restoreNames(accepted.Code, anon.NameMappings), anon.SecretsRedacted)
		if err != nil {
			return err
		}
		if backup != "" {
			fmt.Printf("✓ Updated %s (original kept in %s)\n", written, backup)
		} else {
			fmt.Printf("✓ Saved to %s. Your file is unchanged: put your real secrets back before using the new one.\n", written)
		}
		return nil
	},
}

// waitForAccepted polls until the author accepts an answer. Every new answer is
// passed to show once. It returns nil when the time is up.
func (c *Client) waitForAccepted(questionID string, timeout time.Duration, show func(Answer)) *Answer {
	shown := make(map[string]bool)
	for deadline := time.Now().Add(timeout); time.Now().Before(deadline); time.Sleep(pollInterval) {
		var q Question
		if err := c.do("GET", "/questions/"+questionID, nil, &q); err != nil {
			continue // the server may be briefly unreachable
		}
		for _, a := range q.Answers {
			if !shown[a.ID] {
				shown[a.ID] = true
				show(a)
			}
		}
		for i := range q.Answers {
			if q.Answers[i].IsAccepted {
				return &q.Answers[i]
			}
		}
	}
	return nil
}

func printSolution(a Answer, code string) {
	author := "someone"
	if a.Author != nil {
		author = a.Author.Username
	}
	fmt.Printf("┌─ Solution by %s\n", author)
	if code != "" {
		for _, line := range strings.Split(code, "\n") {
			fmt.Printf("│ %s\n", line)
		}
	}
	fmt.Println("└─")
	if a.Explanation != "" {
		fmt.Printf("%s\n", a.Explanation)
	}
	fmt.Println()
}

func init() {
	fixCmd.Flags().Bool("apply", false, "write the accepted solution to your file")
	fixCmd.Flags().IntP("bounty", "b", 50, "bounty to offer")
	fixCmd.Flags().String("desc", "", "what goes wrong, or an error message")
	fixCmd.Flags().Duration("timeout", 10*time.Minute, "how long to wait")
	addNameFlags(fixCmd)
}
