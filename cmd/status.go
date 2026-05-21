package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Lexographics/git-user/internal/config"
	"github.com/Lexographics/git-user/internal/gitcfg"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current git user",
	RunE:  runStatus,
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

func runStatus(_ *cobra.Command, _ []string) error {
	scope, err := resolveScope()
	if err != nil {
		return err
	}

	name, _ := gitcfg.Get(scope, "user.name")
	email, _ := gitcfg.Get(scope, "user.email")
	signingKey, _ := gitcfg.Get(scope, "user.signingKey")
	gpgFormat, _ := gitcfg.Get(scope, "gpg.format")

	fmt.Printf("Scope: %s\n", scope[2:])
	if name == "" && email == "" {
		fmt.Println("No user configured at this scope.")
		return nil
	}

	fmt.Printf("Name:  %s\n", name)
	fmt.Printf("Email: %s\n", email)
	if signingKey != "" {
		fmt.Printf("Signing key: %s\n", signingKey)
		fmt.Printf("GPG format:  %s\n", gpgFormat)
	}

	users, err := config.Load()
	if err != nil {
		return nil
	}
	for _, u := range users {
		if u.Name == name && u.Email == email {
			fmt.Printf("Profile: %s <%s> (stored)\n", u.Name, u.Email)
			break
		}
	}

	return nil
}
