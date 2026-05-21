package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Lexographics/git-user/internal/config"
	"github.com/Lexographics/git-user/internal/gitcfg"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List configured git users",
	RunE:  runList,
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func runList(_ *cobra.Command, _ []string) error {
	scope, err := resolveScope()
	if err != nil {
		return err
	}

	users, err := config.Load()
	if err != nil {
		return err
	}
	if len(users) == 0 {
		fmt.Println("No users configured. Run `git-user add` to add one.")
		return nil
	}

	activeName, _ := gitcfg.Get(scope, "user.name")
	activeEmail, _ := gitcfg.Get(scope, "user.email")

	fmt.Printf("Users (%s):\n", scope[2:])
	for _, u := range users {
		prefix := "  "
		if u.Name == activeName && u.Email == activeEmail {
			prefix = "* "
		}
		line := fmt.Sprintf("%s%s <%s>", prefix, u.Name, u.Email)
		if u.SigningKey != "" {
			line += fmt.Sprintf(" [signing: %s] [gpg: %s]", u.SigningKey, u.GPGFormat)
		}
		fmt.Println(line)
	}
	return nil
}
