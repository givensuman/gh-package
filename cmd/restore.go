package cmd

import (
	"fmt"

	"github.com/givensuman/gh-package/api"
	"github.com/spf13/cobra"
)

func newRestoreCmd() *cobra.Command {
	var pkgType string
	var versionID int

	cmd := &cobra.Command{
		Use:   "restore <package-name>",
		Short: "Restore a deleted package or specific version",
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

			if versionID != 0 {
				return restoreVersion(owner, pkgType, packageName, versionID)
			}

			return restorePackage(owner, pkgType, packageName)
		},
	}

	cmd.Flags().StringVarP(&pkgType, "type", "t", "", "Package type (npm, maven, rubygems, docker, nuget, container)")
	cmd.Flags().IntVar(&versionID, "version", 0, "Restore a specific version by integer ID")

	return cmd
}

func restorePackage(owner OwnerContext, pkgType, packageName string) error {
	if err := api.RestorePackage(owner.API(), pkgType, packageName); err != nil {
		return fmt.Errorf("restore package: %w", err)
	}

	fmt.Printf("Restored package %s\n", packageName)
	return nil
}

func restoreVersion(owner OwnerContext, pkgType, packageName string, versionID int) error {
	if err := api.RestorePackageVersion(owner.API(), pkgType, packageName, versionID); err != nil {
		return fmt.Errorf("restore package version: %w", err)
	}

	fmt.Printf("Restored version %d of package %s\n", versionID, packageName)
	return nil
}
