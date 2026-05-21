package cmd

import (
	"fmt"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"

	"github.com/Lexographics/git-user/internal/config"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new git user",
	RunE:  runAdd,
}

func init() {
	rootCmd.AddCommand(addCmd)
}

func runAdd(_ *cobra.Command, _ []string) error {
	var name, email, signingKey, gpgFormat string

	nameField := huh.NewInput().
		Title("Name").
		Value(&name).
		Validate(func(s string) error {
			if s == "" {
				return fmt.Errorf("name required")
			}
			return nil
		})

	emailField := huh.NewInput().
		Title("Email").
		Value(&email).
		Validate(func(s string) error {
			if s == "" {
				return fmt.Errorf("email required")
			}
			return nil
		})

	signingKeyField := huh.NewInput().
		Title("Signing key (leave blank to skip)").
		Value(&signingKey)

	form := huh.NewForm(
		huh.NewGroup(nameField, emailField, signingKeyField),
	)
	if err := form.Run(); err != nil {
		return err
	}

	if signingKey != "" {
		gpgForm := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("gpg.format").
					Options(
						huh.NewOption("openpgp", "openpgp"),
						huh.NewOption("ssh", "ssh"),
						huh.NewOption("x509", "x509"),
					).
					Value(&gpgFormat),
			),
		)
		if err := gpgForm.Run(); err != nil {
			return err
		}
	}

	users, err := config.Load()
	if err != nil {
		return err
	}
	for _, u := range users {
		if u.Email == email {
			return fmt.Errorf("user with email %q already exists", email)
		}
	}

	users = append(users, config.User{
		Name:       name,
		Email:      email,
		SigningKey: signingKey,
		GPGFormat:  gpgFormat,
	})
	if err := config.Save(users); err != nil {
		return err
	}

	fmt.Printf("Added %s <%s>\n", name, email)
	return nil
}
