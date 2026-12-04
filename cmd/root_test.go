package cmd

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/cli/go-gh/v2/pkg/api"
)

func TestScopeHint(t *testing.T) {
	missing := &api.HTTPError{
		StatusCode: http.StatusForbidden,
		Message:    "You need at least read:packages scope",
		RequestURL: &url.URL{Host: "api.github.com"},
	}

	if hint := scopeHint("delete", missing); !strings.Contains(hint, "-h github.com -s read:packages,delete:packages") {
		t.Errorf("unexpected hint: %q", hint)
	}
	if hint := scopeHint("delete", errors.New("other")); hint != "" {
		t.Errorf("unexpected hint for an unrelated error: %q", hint)
	}
}

func TestOwnerKind(t *testing.T) {
	for owner, want := range map[OwnerContext]OwnerKind{
		{}: OwnerAuthenticatedUser, {Org: "a"}: OwnerOrg, {User: "b"}: OwnerUser,
	} {
		if got := owner.Kind(); got != want {
			t.Errorf("%+v.Kind() = %v, want %v", owner, got, want)
		}
	}
}

func TestListRejectsUnknownFilters(t *testing.T) {
	for _, args := range [][]string{{"--visibility", "x&y"}, {"--state", "gone"}} {
		cmd := newListCmd()
		cmd.SetArgs(append([]string{"--type", "npm"}, args...))
		cmd.SilenceUsage, cmd.SilenceErrors = true, true

		if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "invalid "+args[0]) {
			t.Errorf("%v: got error %v", args, err)
		}
	}
}

func TestWriteFieldsSkipsEmptyValues(t *testing.T) {
	var b strings.Builder
	writeFields(&b, [][2]string{{"Name", "pkg"}, {"Deleted", ""}})

	if got, want := b.String(), "Name:       pkg\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
