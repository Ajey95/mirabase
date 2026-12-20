package main

import (
	"strings"
	"testing"

	"github.com/mirabase/mirabase/clients/mirabase-cli/internal/workspace"
)

// mirabase drain builds its client from MIRABASE_API_URL or the address saved with the workspace. Either one gets the
// rule every other command applies: the key and the queued files never go over plain http to a public host.
func TestDrainClientRefusesPlainHTTPToAPublicHost(t *testing.T) {
	t.Setenv("MIRABASE_API_KEY", "mb_test_key")
	for name, c := range map[string]struct {
		env, saved string
		namesSaved bool
	}{
		"from MIRABASE_API_URL":    {env: "http://kb.example.com", saved: "https://api.mirabase.io"},
		"saved with the workspace": {saved: "http://kb.example.com", namesSaved: true},
		"no address at all":        {namesSaved: true},
	} {
		t.Setenv("MIRABASE_API_URL", c.env)
		_, err := clientFor(&workspace.Meta{Dir: "/work", APIURL: c.saved})
		if err == nil {
			t.Errorf("%s: accepted", name)
			continue
		}
		if strings.Contains(err.Error(), "mb_test_key") {
			t.Errorf("%s: the message repeats the key: %v", name, err)
		}
		if got := strings.Contains(err.Error(), "saved for the workspace in /work"); got != c.namesSaved {
			t.Errorf("%s: names the saved address: %v, want %v: %v", name, got, c.namesSaved, err)
		}
	}
	for name, c := range map[string]struct{ env, saved, want string }{
		"https saved":           {saved: "https://api.mirabase.io", want: "https://api.mirabase.io"},
		"loopback from the env": {env: "http://127.0.0.1:4010", saved: "https://api.mirabase.io", want: "http://127.0.0.1:4010"},
	} {
		t.Setenv("MIRABASE_API_URL", c.env)
		cl, err := clientFor(&workspace.Meta{Dir: "/work", APIURL: c.saved})
		if err != nil || cl.BaseURL != c.want {
			t.Errorf("%s: %v %v", name, cl, err)
		}
	}
}
