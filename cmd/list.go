package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/cli/go-gh/v2/pkg/term"
	"github.com/givensuman/gh-package/api"
	"github.com/spf13/cobra"
)

var validPackageTypes = []string{"npm", "maven", "rubygems", "docker", "nuget", "container"}

func isValidPackageType(t string) bool {
	return slices.Contains(validPackageTypes, t)
}

func isOneOf(value string, allowed ...string) bool {
	return slices.Contains(allowed, value)
}

func newListCmd() *cobra.Command {
	var pkgType string
	var limit int
	var visibility string
	var outputJSON bool
	var versionsOf string
	var state string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List packages or package versions",
		RunE: func(cmd *cobra.Command, args []string) error {
			if pkgType == "" {
				return fmt.Errorf("--type is required")
			}

			if !isValidPackageType(pkgType) {
				return fmt.Errorf("invalid --type %q: must be one of npm, maven, rubygems, docker, nuget, container", pkgType)
			}

			if limit <= 0 {
				return fmt.Errorf("--limit must be greater than 0")
			}

			if !isOneOf(visibility, "", "public", "private", "internal") {
				return fmt.Errorf("invalid --visibility %q: must be public, private, or internal", visibility)
			}

			if !isOneOf(state, "active", "deleted") {
				return fmt.Errorf("invalid --state %q: must be active or deleted", state)
			}

			owner := CurrentOwner()

			if versionsOf != "" {
				return listVersions(owner, pkgType, versionsOf, state, limit, outputJSON)
			}
			return listPackages(owner, pkgType, visibility, limit, outputJSON)
		},
	}

	cmd.Flags().StringVarP(&pkgType, "type", "t", "", "Package type (npm, maven, rubygems, docker, nuget, container)")
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of results")
	cmd.Flags().StringVar(&visibility, "visibility", "", "Filter by visibility (public, private, internal)")
	cmd.Flags().BoolVarP(&outputJSON, "json", "J", false, "Output as JSON")
	cmd.Flags().StringVar(&versionsOf, "versions-of", "", "List versions of the named package instead")
	cmd.Flags().StringVar(&state, "state", "active", "Version state filter: active or deleted (used with --versions-of)")

	return cmd
}

func listPackages(owner OwnerContext, pkgType, visibility string, limit int, outputJSON bool) error {
	pkgs, err := api.ListPackages(owner.API(), pkgType, visibility, limit)
	if err != nil {
		return err
	}

	if outputJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(pkgs)
	}

	terminal := term.FromEnv()
	printer := tableprinter.New(os.Stdout, terminal.IsTerminalOutput(), 120)
	printer.AddHeader([]string{"NAME", "TYPE", "VERSIONS", "VISIBILITY", "UPDATED"})
	for _, p := range pkgs {
		printer.AddField(p.Name)
		printer.AddField(p.PackageType)
		printer.AddField(fmt.Sprintf("%d", p.VersionCount))
		printer.AddField(p.Visibility)
		printer.AddField(p.UpdatedAt)
		printer.EndRow()
	}
	return printer.Render()
}

func listVersions(owner OwnerContext, pkgType, packageName, state string, limit int, outputJSON bool) error {
	vers, err := api.ListPackageVersions(owner.API(), pkgType, packageName, state, limit)
	if err != nil {
		return err
	}

	if outputJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(vers)
	}

	terminal := term.FromEnv()
	printer := tableprinter.New(os.Stdout, terminal.IsTerminalOutput(), 120)
	printer.AddHeader([]string{"ID", "NAME", "CREATED", "UPDATED"})
	for _, v := range vers {
		printer.AddField(fmt.Sprintf("%d", v.ID))
		printer.AddField(v.Name)
		printer.AddField(v.CreatedAt)
		printer.AddField(v.UpdatedAt)
		printer.EndRow()
	}
	return printer.Render()
}
