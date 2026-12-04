// Package cmd defines the root command and shared functionality for gh-package.
package cmd

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/cli/go-gh/v2/pkg/api"
	packages "github.com/givensuman/gh-package/api"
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

// version is set at release time with -ldflags.
var version = "dev"

var rootCmd = &cobra.Command{
	Use:     "gh-package",
	Version: version,
	Short:   "Manage GitHub Packages",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true

		if rootOrg != "" && rootUser != "" {
			return fmt.Errorf("--org and --user are mutually exclusive")
		}

		return nil
	},
}

// API returns the owner in the form the api package takes.
func (o OwnerContext) API() packages.Owner {
	return packages.Owner{Org: o.Org, User: o.User}
}

// CurrentOwner returns the OwnerContext from the persistent flags.
func CurrentOwner() OwnerContext {
	return OwnerContext{Org: rootOrg, User: rootUser}
}

// Execute runs the root command.
func Execute() error {
	cmd, err := rootCmd.ExecuteC()
	if hint := scopeHint(cmd.Name(), err); hint != "" {
		fmt.Fprintln(os.Stderr, hint)
	}
	return err
}

// requiredScopes lists the token scopes each subcommand needs. The default
// `gh auth login` token includes none of the package scopes.
var requiredScopes = map[string]string{
	"list":    "read:packages",
	"view":    "read:packages",
	"delete":  "read:packages,delete:packages",
	"restore": "read:packages,write:packages",
}

// scopeHint returns advice for fixing a missing-scope error, or "" if err
// is not one.
func scopeHint(command string, err error) string {
	var httpErr *api.HTTPError
	if !errors.As(err, &httpErr) || httpErr.StatusCode != http.StatusForbidden || !strings.Contains(httpErr.Message, "scope") {
		return ""
	}

	scopes, ok := requiredScopes[command]
	if !ok {
		return ""
	}

	return fmt.Sprintf("\nYour gh token is missing a required scope. To add it, run:\n\n  gh auth refresh -h %s -s %s", strings.TrimPrefix(httpErr.RequestURL.Hostname(), "api."), scopes)
}

func init() {
	rootCmd.PersistentFlags().StringVar(&rootOrg, "org", "", "Organization to use")
	rootCmd.PersistentFlags().StringVar(&rootUser, "user", "", "User to use (empty = authenticated user)")
	rootCmd.AddCommand(newListCmd())
	rootCmd.AddCommand(newViewCmd())
	rootCmd.AddCommand(newDeleteCmd())
	rootCmd.AddCommand(newRestoreCmd())
}
