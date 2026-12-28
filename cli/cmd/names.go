package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// nameChoices corrects what the server masks.
type nameChoices struct {
	keep []string
	hide []string
}

func addNameFlags(cmd *cobra.Command) {
	cmd.Flags().StringSlice("keep", nil, "names or import paths to leave readable, comma-separated")
	cmd.Flags().StringSlice("hide", nil, "names or words to mask, comma-separated")
	cmd.Flags().BoolP("yes", "y", false, "do not ask about names that stay readable")
}

func nameFlags(cmd *cobra.Command) nameChoices {
	keep, _ := cmd.Flags().GetStringSlice("keep")
	hide, _ := cmd.Flags().GetStringSlice("hide")
	return nameChoices{keep: keep, hide: hide}
}

// confirmVisible lists the names that may be the user's but stay readable, and
// asks before they are shared. Without an answer nothing is shared.
func confirmVisible(cmd *cobra.Command, visible []string) error {
	if len(visible) == 0 {
		return nil
	}
	fmt.Printf("These names stay readable: %s\nIf any of them are yours, hide them with --hide name1,name2\n", strings.Join(visible, ", "))
	if yes, _ := cmd.Flags().GetBool("yes"); yes {
		fmt.Println()
		return nil
	}
	return confirm(os.Stdin, "Share anyway?")
}

func confirm(in io.Reader, question string) error {
	fmt.Printf("%s [y/N] ", question)
	answer, _ := bufio.NewReader(in).ReadString('\n')
	fmt.Println()
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes":
		return nil
	}
	return errors.New("nothing was shared (use --yes to skip this question)")
}
