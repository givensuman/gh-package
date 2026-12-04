package api

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/cli/go-gh/v2/pkg/api"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// fakeAPI records requests and answers each with the body that reply returns.
func fakeAPI(t *testing.T, reply func(*http.Request) string) *[]string {
	t.Helper()

	var requests []string
	original := newClient
	t.Cleanup(func() { newClient = original })

	newClient = func() (*api.RESTClient, error) {
		return api.NewRESTClient(api.ClientOptions{
			Host:      "github.com",
			AuthToken: "test",
			Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
				requests = append(requests, r.Method+" "+r.URL.RequestURI())

				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": {"application/json"}},
					Body:       io.NopCloser(strings.NewReader(reply(r))),
					Request:    r,
				}, nil
			}),
		})
	}

	return &requests
}

// page returns a JSON array of n empty objects.
func page(n int) string {
	return "[" + strings.TrimSuffix(strings.Repeat("{},", n), ",") + "]"
}

func TestOwnerPaths(t *testing.T) {
	for owner, want := range map[Owner]string{
		{}:                "user/packages/npm/a%2Fb",
		{Org: "acme"}:     "orgs/acme/packages/npm/a%2Fb",
		{User: "someone"}: "users/someone/packages/npm/a%2Fb",
		{Org: "a/b?c"}:    "orgs/a%2Fb%3Fc/packages/npm/a%2Fb",
	} {
		if got := owner.packagePath("npm", "a/b"); got != want {
			t.Errorf("packagePath for %+v = %q, want %q", owner, got, want)
		}
	}
}

func TestListPackagesPaginatesAndLimits(t *testing.T) {
	requests := fakeAPI(t, func(*http.Request) string { return page(100) })

	pkgs, err := ListPackages(Owner{Org: "acme"}, "npm", "private", 150)
	if err != nil {
		t.Fatal(err)
	}
	if len(pkgs) != 150 {
		t.Errorf("got %d packages, want 150", len(pkgs))
	}

	var want []string
	for p := 1; p <= 2; p++ {
		want = append(want, fmt.Sprintf("GET /orgs/acme/packages?package_type=npm&page=%d&per_page=100&visibility=private", p))
	}
	if strings.Join(*requests, "\n") != strings.Join(want, "\n") {
		t.Errorf("requests = %q, want %q", *requests, want)
	}
}

func TestListStopsAfterAShortPage(t *testing.T) {
	requests := fakeAPI(t, func(*http.Request) string { return page(3) })

	versions, err := ListPackageVersions(Owner{}, "npm", "pkg", "deleted", 30)
	if err != nil {
		t.Fatal(err)
	}
	if len(versions) != 3 || len(*requests) != 1 {
		t.Errorf("got %d versions from %d requests", len(versions), len(*requests))
	}
}

func TestDeleteAndRestore(t *testing.T) {
	requests := fakeAPI(t, func(*http.Request) string { return "{}" })

	if err := DeletePackageVersion(Owner{User: "me"}, "npm", "pkg", 7); err != nil {
		t.Fatal(err)
	}
	if err := RestorePackage(Owner{}, "npm", "pkg"); err != nil {
		t.Fatal(err)
	}

	want := "DELETE /users/me/packages/npm/pkg/versions/7\nPOST /user/packages/npm/pkg/restore"
	if got := strings.Join(*requests, "\n"); got != want {
		t.Errorf("requests = %q, want %q", got, want)
	}
}
