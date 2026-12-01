// Package api handles interactions with the GitHub Packages API.
package api

import (
	"fmt"
	"net/url"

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

func newClient() (*api.RESTClient, error) {
	return api.DefaultRESTClient()
}

// ListPackagesForOrg returns up to limit packages of the given type
// for an organization.
func ListPackagesForOrg(org, packageType, visibility string, limit int) ([]Package, error) {
	client, err := newClient()
	if err != nil {
		return nil, err
	}

	var all []Package
	page := 1
	perPage := 100

	for len(all) < limit {
		var pagePkgs []Package
		path := fmt.Sprintf("orgs/%s/packages?package_type=%s&per_page=%d&page=%d", org, packageType, perPage, page)

		if visibility != "" {
			path += "&visibility=" + visibility
		}

		if err := client.Get(path, &pagePkgs); err != nil {
			return nil, fmt.Errorf("list org packages: %w", err)
		}

		if len(pagePkgs) == 0 {
			break
		}

		for _, p := range pagePkgs {
			all = append(all, p)
			if len(all) >= limit {
				break
			}
		}

		page++
	}

	return all, nil
}

// GetPackageForOrg fetches a single package by type and name for an org.
func GetPackageForOrg(org, packageType, packageName string) (Package, error) {
	client, err := newClient()
	if err != nil {
		return Package{}, err
	}

	var pkg Package
	path := fmt.Sprintf("orgs/%s/packages/%s/%s", org, packageType, url.PathEscape(packageName))
	if err := client.Get(path, &pkg); err != nil {
		return Package{}, fmt.Errorf("get org package: %w", err)
	}

	return pkg, nil
}

// DeletePackageForOrg deletes a package for an org.
func DeletePackageForOrg(org, packageType, packageName string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	path := fmt.Sprintf("orgs/%s/packages/%s/%s", org, packageType, url.PathEscape(packageName))
	if err := client.Delete(path, nil); err != nil {
		return fmt.Errorf("delete org package: %w", err)
	}

	return nil
}

// RestorePackageForOrg restores a deleted package for an org.
func RestorePackageForOrg(org, packageType, packageName string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	path := fmt.Sprintf("orgs/%s/packages/%s/%s/restore", org, packageType, url.PathEscape(packageName))
	if err := client.Post(path, nil, nil); err != nil {
		return fmt.Errorf("restore org package: %w", err)
	}

	return nil
}

// ListPackageVersionsForOrg returns versions of a package for an org.
func ListPackageVersionsForOrg(org, packageType, packageName, state string, limit int) ([]PackageVersion, error) {
	client, err := newClient()
	if err != nil {
		return nil, err
	}

	var all []PackageVersion
	page := 1
	perPage := 100

	for len(all) < limit {
		var pageVers []PackageVersion
		path := fmt.Sprintf("orgs/%s/packages/%s/%s/versions?per_page=%d&page=%d", org, packageType, url.PathEscape(packageName), perPage, page)
		if state != "" {
			path += "&state=" + state
		}

		if err := client.Get(path, &pageVers); err != nil {
			return nil, fmt.Errorf("list org package versions: %w", err)
		}

		if len(pageVers) == 0 {
			break
		}

		for _, v := range pageVers {
			all = append(all, v)
			if len(all) >= limit {
				break
			}
		}

		page++
	}

	return all, nil
}

// GetPackageVersionForOrg fetches a specific version by ID for an org.
func GetPackageVersionForOrg(org, packageType, packageName string, versionID int) (PackageVersion, error) {
	client, err := newClient()
	if err != nil {
		return PackageVersion{}, err
	}

	var ver PackageVersion
	path := fmt.Sprintf("orgs/%s/packages/%s/%s/versions/%d", org, packageType, url.PathEscape(packageName), versionID)
	if err := client.Get(path, &ver); err != nil {
		return PackageVersion{}, fmt.Errorf("get org package version: %w", err)
	}

	return ver, nil
}

// DeletePackageVersionForOrg deletes a specific version for an org.
func DeletePackageVersionForOrg(org, packageType, packageName string, versionID int) error {
	client, err := newClient()
	if err != nil {
		return err
	}
	path := fmt.Sprintf("orgs/%s/packages/%s/%s/versions/%d", org, packageType, url.PathEscape(packageName), versionID)
	if err := client.Delete(path, nil); err != nil {
		return fmt.Errorf("delete org package version: %w", err)
	}
	return nil
}

// RestorePackageVersionForOrg restores a specific deleted version for an org.
func RestorePackageVersionForOrg(org, packageType, packageName string, versionID int) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	path := fmt.Sprintf("orgs/%s/packages/%s/%s/versions/%d/restore", org, packageType, url.PathEscape(packageName), versionID)
	if err := client.Post(path, nil, nil); err != nil {
		return fmt.Errorf("restore org package version: %w", err)
	}

	return nil
}

// userPackagesBase returns the base URL path for user package operations.
// If username is empty, uses the authenticated user endpoint (/user/...).
func userPackagesBase(username string) string {
	if username == "" {
		return "user"
	}
	return "users/" + username
}

// ListPackagesForUser returns up to limit packages of the given type for a user.
func ListPackagesForUser(username, packageType, visibility string, limit int) ([]Package, error) {
	client, err := newClient()
	if err != nil {
		return nil, err
	}

	base := userPackagesBase(username)
	var all []Package
	page := 1
	perPage := 100

	for len(all) < limit {
		var pagePkgs []Package
		path := fmt.Sprintf("%s/packages?package_type=%s&per_page=%d&page=%d", base, packageType, perPage, page)
		if visibility != "" {
			path += "&visibility=" + visibility
		}

		if err := client.Get(path, &pagePkgs); err != nil {
			return nil, fmt.Errorf("list user packages: %w", err)
		}

		if len(pagePkgs) == 0 {
			break
		}

		for _, p := range pagePkgs {
			all = append(all, p)
			if len(all) >= limit {
				break
			}
		}

		page++
	}

	return all, nil
}

// GetPackageForUser fetches a single package by type and name for a user.
func GetPackageForUser(username, packageType, packageName string) (Package, error) {
	client, err := newClient()
	if err != nil {
		return Package{}, err
	}

	base := userPackagesBase(username)
	var pkg Package
	path := fmt.Sprintf("%s/packages/%s/%s", base, packageType, url.PathEscape(packageName))
	if err := client.Get(path, &pkg); err != nil {
		return Package{}, fmt.Errorf("get user package: %w", err)
	}

	return pkg, nil
}

// DeletePackageForUser deletes a package for a user.
func DeletePackageForUser(username, packageType, packageName string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	base := userPackagesBase(username)
	path := fmt.Sprintf("%s/packages/%s/%s", base, packageType, url.PathEscape(packageName))
	if err := client.Delete(path, nil); err != nil {
		return fmt.Errorf("delete user package: %w", err)
	}

	return nil
}

// RestorePackageForUser restores a deleted package for a user.
func RestorePackageForUser(username, packageType, packageName string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	base := userPackagesBase(username)
	path := fmt.Sprintf("%s/packages/%s/%s/restore", base, packageType, url.PathEscape(packageName))
	if err := client.Post(path, nil, nil); err != nil {
		return fmt.Errorf("restore user package: %w", err)
	}

	return nil
}

// ListPackageVersionsForUser returns versions of a package for a user.
func ListPackageVersionsForUser(username, packageType, packageName, state string, limit int) ([]PackageVersion, error) {
	client, err := newClient()
	if err != nil {
		return nil, err
	}

	base := userPackagesBase(username)
	var all []PackageVersion
	page := 1
	perPage := 100

	for len(all) < limit {
		var pageVers []PackageVersion
		path := fmt.Sprintf("%s/packages/%s/%s/versions?per_page=%d&page=%d", base, packageType, url.PathEscape(packageName), perPage, page)
		if state != "" {
			path += "&state=" + state
		}

		if err := client.Get(path, &pageVers); err != nil {
			return nil, fmt.Errorf("list user package versions: %w", err)
		}

		if len(pageVers) == 0 {
			break
		}

		for _, v := range pageVers {
			all = append(all, v)
			if len(all) >= limit {
				break
			}
		}

		page++
	}

	return all, nil
}

// GetPackageVersionForUser fetches a specific version by ID for a user.
func GetPackageVersionForUser(username, packageType, packageName string, versionID int) (PackageVersion, error) {
	client, err := newClient()
	if err != nil {
		return PackageVersion{}, err
	}

	base := userPackagesBase(username)
	var ver PackageVersion
	path := fmt.Sprintf("%s/packages/%s/%s/versions/%d", base, packageType, url.PathEscape(packageName), versionID)
	if err := client.Get(path, &ver); err != nil {
		return PackageVersion{}, fmt.Errorf("get user package version: %w", err)
	}

	return ver, nil
}

// DeletePackageVersionForUser deletes a specific version for a user.
func DeletePackageVersionForUser(username, packageType, packageName string, versionID int) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	base := userPackagesBase(username)
	path := fmt.Sprintf("%s/packages/%s/%s/versions/%d", base, packageType, url.PathEscape(packageName), versionID)
	if err := client.Delete(path, nil); err != nil {
		return fmt.Errorf("delete user package version: %w", err)
	}

	return nil
}

// RestorePackageVersionForUser restores a specific deleted version for a user.
func RestorePackageVersionForUser(username, packageType, packageName string, versionID int) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	base := userPackagesBase(username)
	path := fmt.Sprintf("%s/packages/%s/%s/versions/%d/restore", base, packageType, url.PathEscape(packageName), versionID)
	if err := client.Post(path, nil, nil); err != nil {
		return fmt.Errorf("restore user package version: %w", err)
	}

	return nil
}
