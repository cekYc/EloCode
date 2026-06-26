package cmd

import (
	"fmt"
	"net/url"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List open challenges in the arena",
	RunE: func(cmd *cobra.Command, args []string) error {
		lang, _ := cmd.Flags().GetString("lang")

		path := "/questions?status=open&perPage=50"
		if lang != "" {
			path += "&language=" + url.QueryEscape(lang)
		}

		c := newClient()
		var resp struct {
			Data  []Question `json:"data"`
			Total int        `json:"total"`
		}
		if err := c.do("GET", path, nil, &resp); err != nil {
			return err
		}

		if len(resp.Data) == 0 {
			fmt.Println("No open challenges.")
			return nil
		}

		fmt.Printf("%-11s %-8s %7s  %s\n", "LANGUAGE", "DIFF", "BOUNTY", "TITLE")
		for _, q := range resp.Data {
			author := "anon"
			if q.Author != nil {
				author = q.Author.Username
			}
			fmt.Printf("%-11s %-8s %7d  %s (by %s, %d answers)\n",
				q.Language, q.Difficulty, q.Bounty, q.Title, author, q.AnswerCount)
		}
		fmt.Printf("\n%d open challenge(s).\n", resp.Total)
		return nil
	},
}

func init() {
	listCmd.Flags().String("lang", "", "filter by language")
}
