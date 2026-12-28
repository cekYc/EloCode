package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var pushCmd = &cobra.Command{
	Use:   "push <file>",
	Short: "Anonymize a code block and push it to the arena as a challenge",
	Long: `Reads a file (optionally a line range), previews the anonymized version
that reviewers will see, and submits it to the arena.

Difficulty is assessed automatically from the code — there is no flag for it.

Examples:
  elocode push main.go --lines 45-90 --title "Goroutine leak" --bounty 50
  elocode push server.rs -l 12-40 -t "Lifetime error" --tags async,lifetime
  elocode push query.py --dry-run        # preview anonymization only
  elocode push api.go --hide acme,chargeCustomer --keep github.com/acme/tool`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		file := args[0]
		lines, _ := cmd.Flags().GetString("lines")
		title, _ := cmd.Flags().GetString("title")
		lang, _ := cmd.Flags().GetString("lang")
		bounty, _ := cmd.Flags().GetInt("bounty")
		desc, _ := cmd.Flags().GetString("desc")
		tagsStr, _ := cmd.Flags().GetString("tags")
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		raw, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("cannot read %s: %w", file, err)
		}
		code := string(raw)
		if lines != "" {
			code, err = extractLines(code, lines)
			if err != nil {
				return err
			}
		}
		code = strings.TrimRight(code, "\n")
		if strings.TrimSpace(code) == "" {
			return fmt.Errorf("selected code block is empty")
		}

		if lang == "" {
			lang = detectLang(file)
		}
		if lang == "" {
			return fmt.Errorf("could not detect language from %q; pass --lang", filepath.Base(file))
		}
		if title == "" {
			where := "full file"
			if lines != "" {
				where = "L" + lines
			}
			title = fmt.Sprintf("%s (%s)", filepath.Base(file), where)
		}

		c := newClient()

		// Preview the anonymization (public endpoint — works even when logged out).
		names := nameFlags(cmd)
		anon, err := c.anonymize(code, lang, names)
		if err != nil {
			return err
		}
		fmt.Println("┌─ Anonymized preview (what reviewers will see)")
		for _, l := range strings.Split(anon.AnonymizedCode, "\n") {
			fmt.Printf("│ %s\n", l)
		}
		fmt.Printf("└─ %d secret(s) redacted · %d name(s) masked\n\n",
			anon.SecretsRedacted, anon.IdentifiersAnonymized)

		if dryRun {
			if len(anon.VisibleNames) > 0 {
				fmt.Printf("These names stay readable: %s\n", strings.Join(anon.VisibleNames, ", "))
			}
			fmt.Println("dry-run: nothing submitted.")
			return nil
		}
		if err := c.requireAuth(); err != nil {
			return err
		}

		if err := confirmVisible(cmd, anon.VisibleNames); err != nil {
			return err
		}

		var tags []string
		for _, t := range strings.Split(tagsStr, ",") {
			if t = strings.TrimSpace(t); t != "" {
				tags = append(tags, t)
			}
		}

		var q Question
		if err := c.do("POST", "/questions", map[string]any{
			"title": title, "description": desc, "code": code, "language": lang,
			"tags": tags, "bounty": bounty, "keepNames": names.keep, "hideNames": names.hide,
		}, &q); err != nil {
			return err
		}

		fmt.Printf("✓ Pushed to the arena\n")
		fmt.Printf("  %s  [%s · %s · %d bounty]\n", q.Title, q.Language, q.Difficulty, q.Bounty)
		fmt.Printf("  %s/arena/%s\n", strings.TrimRight(c.cfg.WebBase, "/"), q.ID)
		return nil
	},
}

func init() {
	pushCmd.Flags().StringP("lines", "l", "", "line range to share, e.g. 45-90 (default: whole file)")
	pushCmd.Flags().StringP("title", "t", "", "challenge title (default: filename)")
	pushCmd.Flags().String("lang", "", "language override (default: detected from extension)")
	pushCmd.Flags().IntP("bounty", "b", 0, "bounty to attach")
	pushCmd.Flags().String("desc", "", "description / what you've tried")
	pushCmd.Flags().String("tags", "", "comma-separated tags")
	pushCmd.Flags().Bool("dry-run", false, "preview anonymization without submitting")
	addNameFlags(pushCmd)
}
