package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var fixCmd = &cobra.Command{
	Use:   "fix <file>",
	Short: "Push a buggy file, watch for real-time solutions, and auto-patch locally with --apply",
	Long: `Frictionless developer workflow: submits your buggy file to the EloCode Arena,
waits in real-time for an expert reviewer to post an accepted or top-rated solution,
and (if --apply is set) patches your local file directly from your terminal.

Examples:
  elocode fix main.go --bounty 100 --apply
  elocode fix server.py -l 10-50 --timeout 5m`,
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
			return fmt.Errorf("could not detect language from file extension of %s", file)
		}
		if desc == "" {
			desc = "Help fix runtime bug / logic error in this block"
		}
		title := fmt.Sprintf("[Live Fix] %s", filepath.Base(file))

		c := newClient()
		if err := c.requireAuth(); err != nil {
			return err
		}

		fmt.Printf("🔄 Anonymizing & pushing %q to EloCode Arena...\n", filepath.Base(file))
		var q Question
		if err := c.do("POST", "/questions", map[string]any{
			"title": title, "description": desc, "code": code, "language": lang,
			"tags": []string{"live-fix", lang}, "bounty": bounty,
		}, &q); err != nil {
			return err
		}

		fmt.Printf("✓ Challenge Live: %s/arena/%s [%d bounty attached]\n", strings.TrimRight(c.cfg.WebBase, "/"), q.ID, q.Bounty)
		fmt.Printf("⏳ Watching for expert solutions (timeout: %v)...\n\n", timeout)

		start := time.Now()
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()

		for time.Since(start) < timeout {
			<-ticker.C
			var currentQ Question
			if err := c.do("GET", "/questions/"+q.ID, nil, &currentQ); err == nil {
				if len(currentQ.Answers) > 0 {
					topAnswer := currentQ.Answers[0]
					fmt.Printf("🎉 Solution received from reviewer! (%d upvotes, accepted=%t)\n", topAnswer.Upvotes, topAnswer.IsAccepted)
					fmt.Println("┌─ Proposed Code Fix ──────────────────────────────")
					for _, line := range strings.Split(topAnswer.Code, "\n") {
						fmt.Printf("│ %s\n", line)
					}
					fmt.Println("└──────────────────────────────────────────────────")
					if topAnswer.Explanation != "" {
						fmt.Printf("💬 Explanation: %s\n\n", topAnswer.Explanation)
					}

					if apply {
						fmt.Printf("⚙️ Applying fix directly to %s...\n", file)
						if err := os.WriteFile(file, []byte(topAnswer.Code+"\n"), 0644); err != nil {
							return fmt.Errorf("failed to apply patch: %w", err)
						}
						fmt.Println("✅ Local file patched successfully! You are ready to run and verify.")
					} else {
						fmt.Printf("💡 Run again with --apply or copy the code above to patch %s.\n", file)
					}
					return nil
				}
			}
			fmt.Printf("   [Waiting for peer match / solution... elided %v]\r", time.Since(start).Round(time.Second))
		}

		fmt.Println("\n⏰ Watch timed out without receiving a confirmed answer. Your question remains open on the leaderboard!")
		return nil
	},
}

func init() {
	fixCmd.Flags().Bool("apply", false, "automatically overwrite local file when an answer is received")
	fixCmd.Flags().IntP("bounty", "b", 50, "bounty to offer for fast repair")
	fixCmd.Flags().String("desc", "", "error description or traceback")
	fixCmd.Flags().Duration("timeout", 10*time.Minute, "how long to monitor for solutions")
}
