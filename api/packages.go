// Package api handles interactions with the GitHub Packages API.
package api

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/cli/go-gh/v2/pkg/api"
)

// Package represents a GitHub Package as returned by the list/get endpoints.
type Package struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	PackageType  string `json:"package_type"`
	VersionCount int    `json:"version_count"`
	Visibility   string `json:"visibility"`
	HTMLURL      string `json:"html_url"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

// PackageVersion represents a single version of a package.
type PackageVersion struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	HTMLURL   string `json:"html_url"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	DeletedAt string `json:"deleted_at,omitempty"`
}

// newClient is replaced in tests.
var newClient = api.DefaultRESTClient

// Owner identifies whose packages to operate on. The zero value is the
// authenticated user. Set at most one field.
type Owner struct {
	Org  string
	User string
}

// base returns the API path prefix for the owner's packages.
func (o Owner) base() string {
	switch {
	case o.Org != "":
		return "orgs/" + url.PathEscape(o.Org)
	case o.User != "":
		return "users/" + url.PathEscape(o.User)
	default:
		return "user"
	}
}

// packagePath returns the API path of one package.
func (o Owner) packagePath(packageType, packageName string) string {
	return fmt.Sprintf("%s/packages/%s/%s", o.base(), url.PathEscape(packageType), url.PathEscape(packageName))
}

// versionPath returns the API path of one version of a package.
func (o Owner) versionPath(packageType, packageName string, versionID int) string {
	return fmt.Sprintf("%s/versions/%d", o.packagePath(packageType, packageName), versionID)
}

// list collects up to limit items from the paginated endpoint at path.
func list[T any](path string, query url.Values, limit int) ([]T, error) {
	client, err := newClient()
	if err != nil {
		return nil, err
	}

	const perPage = 100
	query.Set("per_page", strconv.Itoa(perPage))

	var all []T
	for page := 1; len(all) < limit; page++ {
		query.Set("page", strconv.Itoa(page))

		var items []T
		if err := client.Get(path+"?"+query.Encode(), &items); err != nil {
			return nil, err
		}

		all = append(all, items...)
		if len(items) < perPage {
			break
		}
	}

	return all[:min(len(all), limit)], nil
}

func get[T any](path string) (T, error) {
	var result T

	client, err := newClient()
	if err != nil {
		return result, err
	}

	err = client.Get(path, &result)

	return result, err
}

func remove(path string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	return client.Delete(path, nil)
}

func restore(path string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	return client.Post(path+"/restore", nil, nil)
}

// ListPackages returns up to limit packages of the given type.
func ListPackages(owner Owner, packageType, visibility string, limit int) ([]Package, error) {
	query := url.Values{"package_type": {packageType}}
	if visibility != "" {
		query.Set("visibility", visibility)
	}

	pkgs, err := list[Package](owner.base()+"/packages", query, limit)
	if err != nil {
		return nil, fmt.Errorf("list packages: %w", err)
	}

	return pkgs, nil
}

// GetPackage fetches a single package by type and name.
func GetPackage(owner Owner, packageType, packageName string) (Package, error) {
	pkg, err := get[Package](owner.packagePath(packageType, packageName))
	if err != nil {
		return Package{}, fmt.Errorf("get package: %w", err)
	}

	return pkg, nil
}

// DeletePackage deletes a package.
func DeletePackage(owner Owner, packageType, packageName string) error {
	return remove(owner.packagePath(packageType, packageName))
}

// RestorePackage restores a deleted package.
func RestorePackage(owner Owner, packageType, packageName string) error {
	return restore(owner.packagePath(packageType, packageName))
}

// ListPackageVersions returns up to limit versions of a package.
func ListPackageVersions(owner Owner, packageType, packageName, state string, limit int) ([]PackageVersion, error) {
	query := url.Values{}
	if state != "" {
		query.Set("state", state)
	}

	versions, err := list[PackageVersion](owner.packagePath(packageType, packageName)+"/versions", query, limit)
	if err != nil {
		return nil, fmt.Errorf("list package versions: %w", err)
	}

	return versions, nil
}

// GetPackageVersion fetches a specific version by ID.
func GetPackageVersion(owner Owner, packageType, packageName string, versionID int) (PackageVersion, error) {
	version, err := get[PackageVersion](owner.versionPath(packageType, packageName, versionID))
	if err != nil {
		return PackageVersion{}, fmt.Errorf("get package version: %w", err)
	}

	return version, nil
}

// DeletePackageVersion deletes a specific version.
func DeletePackageVersion(owner Owner, packageType, packageName string, versionID int) error {
	return remove(owner.versionPath(packageType, packageName, versionID))
}

// RestorePackageVersion restores a specific deleted version.
func RestorePackageVersion(owner Owner, packageType, packageName string, versionID int) error {
	return restore(owner.versionPath(packageType, packageName, versionID))
}
