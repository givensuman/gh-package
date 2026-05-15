package cmd

import (
	"fmt"
	"os"

	"github.com/givensuman/gh-package/api"
	"github.com/spf13/cobra"
)

func newDeleteCmd() *cobra.Command {
	var pkgType string
	var confirm bool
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

			if !confirm {
				target := packageName
				if versionID != 0 {
					target = fmt.Sprintf("%s@%d", packageName, versionID)
				}

				fmt.Fprintf(os.Stderr, "Delete package %q? [y/N] ", target)
				var response string
				if _, err := fmt.Fscan(os.Stdin, &response); err != nil {
					return fmt.Errorf("failed to read confirmation: %w", err)
				}
				if response != "y" && response != "Y" {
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
	cmd.Flags().BoolVarP(&confirm, "confirm", "y", false, "Skip confirmation prompt")
	cmd.Flags().IntVar(&versionID, "version", 0, "Delete a specific version by integer ID")

	return cmd
}

func deletePackage(owner OwnerContext, pkgType, packageName string) error {
	var err error
	if owner.Kind() == OwnerOrg {
		err = api.DeletePackageForOrg(owner.Org, pkgType, packageName)
	} else {
		err = api.DeletePackageForUser(owner.User, pkgType, packageName)
	}

	if err != nil {
		return fmt.Errorf("delete package: %w", err)
	}

	fmt.Printf("Deleted package %s\n", packageName)
	return nil
}

func deleteVersion(owner OwnerContext, pkgType, packageName string, versionID int) error {
	var err error
	if owner.Kind() == OwnerOrg {
		err = api.DeletePackageVersionForOrg(owner.Org, pkgType, packageName, versionID)
	} else {
		err = api.DeletePackageVersionForUser(owner.User, pkgType, packageName, versionID)
	}

	if err != nil {
		return fmt.Errorf("delete package version: %w", err)
	}

	fmt.Printf("Deleted version %d of package %s\n", versionID, packageName)
	return nil
}
