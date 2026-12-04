package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/givensuman/gh-package/api"
	"github.com/spf13/cobra"
)

func newViewCmd() *cobra.Command {
	var pkgType string
	var versionID int
	var outputJSON bool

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
				return viewVersion(owner, pkgType, packageName, versionID, outputJSON)
			}

			return viewPackage(owner, pkgType, packageName, outputJSON)
		},
	}

	cmd.Flags().StringVarP(&pkgType, "type", "t", "", "Package type (npm, maven, rubygems, docker, nuget, container)")
	cmd.Flags().IntVar(&versionID, "version", 0, "View a specific version by integer ID")

	cmd.Flags().BoolVarP(&outputJSON, "json", "J", false, "Output in JSON format")

	return cmd
}

func viewPackage(owner OwnerContext, pkgType, packageName string, outputJSON bool) error {
	pkg, err := api.GetPackage(owner.API(), pkgType, packageName)
	if err != nil {
		return err
	}

	if outputJSON {
		return writeJSON(os.Stdout, pkg)
	}

	writeFields(os.Stdout, [][2]string{
		{"Name", pkg.Name},
		{"Type", pkg.PackageType},
		{"Visibility", pkg.Visibility},
		{"Versions", strconv.Itoa(pkg.VersionCount)},
		{"Created", pkg.CreatedAt},
		{"Updated", pkg.UpdatedAt},
		{"URL", pkg.HTMLURL},
	})

	return nil
}

func viewVersion(owner OwnerContext, pkgType, packageName string, versionID int, outputJSON bool) error {
	ver, err := api.GetPackageVersion(owner.API(), pkgType, packageName, versionID)
	if err != nil {
		return err
	}

	if outputJSON {
		return writeJSON(os.Stdout, ver)
	}

	writeFields(os.Stdout, [][2]string{
		{"ID", strconv.Itoa(ver.ID)},
		{"Name", ver.Name},
		{"Created", ver.CreatedAt},
		{"Updated", ver.UpdatedAt},
		{"Deleted", ver.DeletedAt},
		{"URL", ver.HTMLURL},
	})

	return nil
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")

	return enc.Encode(v)
}

// writeFields prints one aligned "Label: value" line per non-empty value.
func writeFields(w io.Writer, fields [][2]string) {
	for _, f := range fields {
		if f[1] != "" {
			fmt.Fprintf(w, "%-12s%s\n", f[0]+":", f[1])
		}
	}
}
