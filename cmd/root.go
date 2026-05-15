// Package cmd defines the root command and shared functionality for gh-package.
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	rootOrg  string
	rootUser string
)

// OwnerContext holds the resolved owner for subcommands.
type OwnerContext struct {
	Org  string
	User string
}

type OwnerKind int

const (
	OwnerAuthenticatedUser OwnerKind = iota
	OwnerOrg
	OwnerUser
)

// Kind returns the OwnerKind of an OwnerContext.
func (o OwnerContext) Kind() OwnerKind {
	switch {
	case o.Org != "":
		return OwnerOrg
	case o.User != "":
		return OwnerUser
	default:
		return OwnerAuthenticatedUser
	}
}

var rootCmd = &cobra.Command{
	Use:   "gh-package",
	Short: "Manage GitHub Packages",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if rootOrg != "" && rootUser != "" {
			return fmt.Errorf("--org and --user are mutually exclusive")
		}

		return nil
	},
}

// CurrentOwner returns the OwnerContext from the persistent flags.
func CurrentOwner() OwnerContext {
	return OwnerContext{Org: rootOrg, User: rootUser}
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(&rootOrg, "org", "", "Organization to use")
	rootCmd.PersistentFlags().StringVar(&rootUser, "user", "", "User to use (empty = authenticated user)")
	rootCmd.AddCommand(newListCmd())
	rootCmd.AddCommand(newViewCmd())
	rootCmd.AddCommand(newDeleteCmd())
	rootCmd.AddCommand(newRestoreCmd())
}
