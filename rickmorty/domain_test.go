package rickmorty

import (
	"testing"
)

// These tests are offline: they exercise the URI driver's pure string functions.
// The client's HTTP behaviour is covered in rickmorty_test.go.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "rickmorty" {
		t.Errorf("Scheme = %q, want rickmorty", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "rickmorty" {
		t.Errorf("Identity.Binary = %q, want rickmorty", info.Identity.Binary)
	}
}

func TestLocate(t *testing.T) {
	cases := []struct {
		typ  string
		id   string
		want string
	}{
		{"characters", "1", "https://rickandmortyapi.com/api/character/1"},
		{"episodes", "2", "https://rickandmortyapi.com/api/episode/2"},
		{"locations", "3", "https://rickandmortyapi.com/api/location/3"},
	}
	for _, tc := range cases {
		got, err := Domain{}.Locate(tc.typ, tc.id)
		if err != nil {
			t.Errorf("Locate(%q, %q) error: %v", tc.typ, tc.id, err)
			continue
		}
		if got != tc.want {
			t.Errorf("Locate(%q, %q) = %q, want %q", tc.typ, tc.id, got, tc.want)
		}
	}
}

func TestLocateUnknownType(t *testing.T) {
	_, err := Domain{}.Locate("bogus", "1")
	if err == nil {
		t.Error("Locate(bogus) should return error")
	}
}
