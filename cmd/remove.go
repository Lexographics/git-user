package cmd

import (
	"fmt"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"

	"github.com/Lexographics/git-user/internal/config"
	"github.com/Lexographics/git-user/internal/gitcfg"
)

var removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove configured git user(s)",
	RunE:  runRemove,
}

func init() {
	rootCmd.AddCommand(removeCmd)
}

func runRemove(_ *cobra.Command, _ []string) error {
	scope, err := resolveScope()
	if err != nil {
		return err
	}

	users, err := config.Load()
	if err != nil {
		return err
	}
	if len(users) == 0 {
		return fmt.Errorf("no users configured")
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

	var selected []int
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[int]().
				Title("Select users to remove").
				Options(options...).
				Value(&selected),
		),
	)
	if err := form.Run(); err != nil {
		return err
	}
	if len(selected) == 0 {
		fmt.Println("Nothing selected.")
		return nil
	}

	removingActive := false
	for _, i := range selected {
		u := users[i]
		if u.Name == activeName && u.Email == activeEmail {
			removingActive = true
			break
		}
	}

	if removingActive {
		fmt.Printf("Warning: removing currently active user (%s scope). Git config will not be changed.\n", scope[2:])
		var confirm bool
		confirmForm := huh.NewForm(
			huh.NewGroup(
				huh.NewConfirm().
					Title("Proceed?").
					Value(&confirm),
			),
		)
		if err := confirmForm.Run(); err != nil {
			return err
		}
		if !confirm {
			fmt.Println("Cancelled.")
			return nil
		}
	}

	toRemove := make(map[int]bool, len(selected))
	for _, i := range selected {
		toRemove[i] = true
	}
	remaining := users[:0]
	for i, u := range users {
		if !toRemove[i] {
			remaining = append(remaining, u)
		}
	}
	if err := config.Save(remaining); err != nil {
		return err
	}

	if len(selected) == 1 {
		fmt.Printf("Removed 1 user.\n")
	} else {
		fmt.Printf("Removed %d users.\n", len(selected))
	}
	return nil
}
