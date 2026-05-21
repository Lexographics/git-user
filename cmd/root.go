package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/Lexographics/git-user/internal/gitcfg"
)

var (
	flagLocal  bool
	flagGlobal bool
)

var rootCmd = &cobra.Command{
	Use:   "git-user",
	Short: "Switch and manage git user identities",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runSwitch(cmd, args)
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&flagLocal, "local", false, "Use local git config")
	rootCmd.PersistentFlags().BoolVar(&flagGlobal, "global", false, "Use global git config")
}

func resolveScope() (string, error) {
	if flagLocal && flagGlobal {
		return "", fmt.Errorf("cannot use --local and --global together")
	}
	if flagLocal {
		return gitcfg.ScopeLocal, nil
	}
	if flagGlobal {
		return gitcfg.ScopeGlobal, nil
	}
	return gitcfg.DetectScope(), nil
}
