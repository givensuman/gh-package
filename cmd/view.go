package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/givensuman/gh-package/api"
	"github.com/spf13/cobra"
)

func newViewCmd() *cobra.Command {
	var pkgType string
	var versionID int

	cmd := &cobra.Command{
		Use:   "view <package-name>",
		Short: "View details of a package or specific version",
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
				return viewVersion(owner, pkgType, packageName, versionID)
			}

			return viewPackage(owner, pkgType, packageName)
		},
	}

	cmd.Flags().StringVarP(&pkgType, "type", "t", "", "Package type (npm, maven, rubygems, docker, nuget, container)")
	cmd.Flags().IntVar(&versionID, "version", 0, "View a specific version by integer ID")

	return cmd
}

func viewPackage(owner OwnerContext, pkgType, packageName string) error {
	var pkg api.Package
	var err error

	if owner.Kind() == OwnerOrg {
		pkg, err = api.GetPackageForOrg(owner.Org, pkgType, packageName)
	} else {
		pkg, err = api.GetPackageForUser(owner.User, pkgType, packageName)
	}
	if err != nil {
		return err
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(pkg)
}

func viewVersion(owner OwnerContext, pkgType, packageName string, versionID int) error {
	var ver api.PackageVersion
	var err error

	if owner.Kind() == OwnerOrg {
		ver, err = api.GetPackageVersionForOrg(owner.Org, pkgType, packageName, versionID)
	} else {
		ver, err = api.GetPackageVersionForUser(owner.User, pkgType, packageName, versionID)
	}
	if err != nil {
		return err
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(ver)
}
