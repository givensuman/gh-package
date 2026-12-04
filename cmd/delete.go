package cmd

import (
	"fmt"
	"os"

	"github.com/givensuman/gh-package/api"
	"github.com/spf13/cobra"
)

func newDeleteCmd() *cobra.Command {
	var pkgType string
	var skipPrompt bool
	var versionID int

	cmd := &cobra.Command{
		Use:   "delete <package-name>",
		Short: "Delete a package or specific version",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if pkgType == "" {
				return fmt.Errorf("--type is required")
			}

			if !isValidPackageType(pkgType) {
				return fmt.Errorf("invalid --type %q: must be one of npm, maven, rubygems, docker, nuget, container", pkgType)
			}

			packageName := args[0]
			owner := CurrentOwner()

			if !skipPrompt {
				target := packageName
				if versionID != 0 {
					target = fmt.Sprintf("%s@%d", packageName, versionID)
				}

				ok, err := confirm(os.Stdin, os.Stderr, fmt.Sprintf("Delete package %q?", target))
				if err != nil {
					return err
				}

				if !ok {
					fmt.Println("Aborted.")
					return nil
				}
			}

			if versionID != 0 {
				return deleteVersion(owner, pkgType, packageName, versionID)
			}

			return deletePackage(owner, pkgType, packageName)
		},
	}

	cmd.Flags().StringVarP(&pkgType, "type", "t", "", "Package type (npm, maven, rubygems, docker, nuget, container)")
	cmd.Flags().BoolVarP(&skipPrompt, "confirm", "y", false, "Skip confirmation prompt")
	cmd.Flags().IntVar(&versionID, "version", 0, "Delete a specific version by integer ID")

	return cmd
}

func deletePackage(owner OwnerContext, pkgType, packageName string) error {
	if err := api.DeletePackage(owner.API(), pkgType, packageName); err != nil {
		return fmt.Errorf("delete package: %w", err)
	}

	fmt.Printf("Deleted package %s\n", packageName)
	return nil
}

func deleteVersion(owner OwnerContext, pkgType, packageName string, versionID int) error {
	if err := api.DeletePackageVersion(owner.API(), pkgType, packageName, versionID); err != nil {
		return fmt.Errorf("delete package version: %w", err)
	}

	fmt.Printf("Deleted version %d of package %s\n", versionID, packageName)
	return nil
}
