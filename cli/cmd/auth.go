package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate and store your access token",
	RunE: func(cmd *cobra.Command, args []string) error {
		email, _ := cmd.Flags().GetString("email")
		password, _ := cmd.Flags().GetString("password")

		if password == "" {
			password = os.Getenv("ELOCODE_PASSWORD")
		}
		reader := bufio.NewReader(os.Stdin)
		if email == "" {
			fmt.Print("Email: ")
			line, _ := reader.ReadString('\n')
			email = strings.TrimSpace(line)
		}
		if password == "" {
			// Note: read with echo; prefer --password or ELOCODE_PASSWORD in scripts.
			fmt.Print("Password: ")
			line, _ := reader.ReadString('\n')
			password = strings.TrimSpace(line)
		}
		if email == "" || password == "" {
			return fmt.Errorf("email and password are required")
		}

		c := newClient()
		var r authResp
		if err := c.do("POST", "/auth/login", map[string]string{"email": email, "password": password}, &r); err != nil {
			return err
		}

		cfg := loadConfig()
		cfg.Token = r.Token
		cfg.Username = r.User.Username
		if err := saveConfig(cfg); err != nil {
			return err
		}
		fmt.Printf("✓ Logged in as %s (%d Elo · %s)\n", r.User.Username, r.User.GlobalElo, r.User.Rank)
		return nil
	},
}

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Clear the stored access token",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := loadConfig()
		cfg.Token = ""
		cfg.Username = ""
		if err := saveConfig(cfg); err != nil {
			return err
		}
		fmt.Println("✓ Logged out.")
		return nil
	},
}

var whoamiCmd = &cobra.Command{
	Use:   "whoami",
	Short: "Show the currently authenticated user",
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		if err := c.requireAuth(); err != nil {
			return err
		}
		var u User
		if err := c.do("GET", "/me", nil, &u); err != nil {
			return err
		}
		fmt.Printf("%s — %d Elo (%s)\n", u.Username, u.GlobalElo, u.Rank)
		return nil
	},
}

func init() {
	loginCmd.Flags().StringP("email", "e", "", "account email")
	loginCmd.Flags().StringP("password", "p", "", "account password (or set ELOCODE_PASSWORD)")
}
