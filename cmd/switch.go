package cmd

import (
	"fmt"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"

	"github.com/Lexographics/git-user/internal/config"
	"github.com/Lexographics/git-user/internal/gitcfg"
)

var switchCmd = &cobra.Command{
	Use:   "switch",
	Short: "Switch active git user",
	RunE:  runSwitch,
}

func init() {
	rootCmd.AddCommand(switchCmd)
}

func runSwitch(_ *cobra.Command, _ []string) error {
	scope, err := resolveScope()
	if err != nil {
		return err
	}

	users, err := config.Load()
	if err != nil {
		return err
	}
	if len(users) == 0 {
		return fmt.Errorf("no users configured. Run `git-user add` to add one.")
	}

	activeName, _ := gitcfg.Get(scope, "user.name")
	activeEmail, _ := gitcfg.Get(scope, "user.email")

	options := make([]huh.Option[int], len(users))
	for i, u := range users {
		label := fmt.Sprintf("%s <%s>", u.Name, u.Email)
		if u.Name == activeName && u.Email == activeEmail {
			label = "* " + label
		}
		options[i] = huh.NewOption(label, i)
	}

	var selected int
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[int]().
				Title("Select user").
				Options(options...).
				Value(&selected),
		),
	)
	if err := form.Run(); err != nil {
		return err
	}

	u := users[selected]
	if err := gitcfg.Set(scope, "user.name", u.Name); err != nil {
		return fmt.Errorf("set user.name: %w", err)
	}
	if err := gitcfg.Set(scope, "user.email", u.Email); err != nil {
		return fmt.Errorf("set user.email: %w", err)
	}
	if u.SigningKey != "" {
		if err := gitcfg.Set(scope, "user.signingKey", u.SigningKey); err != nil {
			return fmt.Errorf("set user.signingKey: %w", err)
		}
		if err := gitcfg.Set(scope, "gpg.format", u.GPGFormat); err != nil {
			return fmt.Errorf("set gpg.format: %w", err)
		}
	} else {
		if err := gitcfg.Unset(scope, "user.signingKey"); err != nil {
			return fmt.Errorf("unset user.signingKey: %w", err)
		}
		if err := gitcfg.Unset(scope, "gpg.format"); err != nil {
			return fmt.Errorf("unset gpg.format: %w", err)
		}
	}

	fmt.Printf("Switched to %s <%s> (%s)\n", u.Name, u.Email, scope[2:])
	return nil
}
