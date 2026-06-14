package rickmorty

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

const mockCharacters = `{
  "info": {"count": 826, "pages": 42, "next": "...", "prev": null},
  "results": [
    {
      "id": 1,
      "name": "Rick Sanchez",
      "status": "Alive",
      "species": "Human",
      "gender": "Male",
      "origin": {"name": "Earth (C-137)", "url": ""},
      "location": {"name": "Citadel of Ricks", "url": ""},
      "image": "",
      "episode": ["ep1", "ep2", "ep3"],
      "url": "https://rickandmortyapi.com/api/character/1"
    },
    {
      "id": 2,
      "name": "Morty Smith",
      "status": "Alive",
      "species": "Human",
      "gender": "Male",
      "origin": {"name": "unknown", "url": ""},
      "location": {"name": "Citadel of Ricks", "url": ""},
      "image": "",
      "episode": ["ep1"],
      "url": "https://rickandmortyapi.com/api/character/2"
    }
  ]
}`

const mockEpisodes = `{
  "info": {"count": 51, "pages": 3},
  "results": [
    {
      "id": 1,
      "name": "Pilot",
      "air_date": "December 2, 2013",
      "episode": "S01E01",
      "characters": ["c1", "c2", "c3"],
      "url": "https://rickandmortyapi.com/api/episode/1"
    },
    {
      "id": 2,
      "name": "Lawnmower Dog",
      "air_date": "December 9, 2013",
      "episode": "S01E02",
      "characters": ["c1", "c2"],
      "url": "https://rickandmortyapi.com/api/episode/2"
    }
  ]
}`

func newTestClient(srv *httptest.Server) *Client {
	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0 // no pacing in tests
	cfg.Retries = 3
	return NewClient(cfg)
}

func TestCharactersSendsUserAgent(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("User-Agent")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(mockCharacters))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.Characters(context.Background(), "", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	want := DefaultConfig().UserAgent
	if got != want {
		t.Errorf("User-Agent = %q, want %q", got, want)
	}
}

func TestCharactersParsesItems(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(mockCharacters))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	items, err := c.Characters(context.Background(), "", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("len = %d, want 2", len(items))
	}
	if items[0].ID != 1 {
		t.Errorf("items[0].ID = %d, want 1", items[0].ID)
	}
	if items[0].Name != "Rick Sanchez" {
		t.Errorf("items[0].Name = %q, want %q", items[0].Name, "Rick Sanchez")
	}
	if items[0].Origin != "Earth (C-137)" {
		t.Errorf("items[0].Origin = %q, want %q", items[0].Origin, "Earth (C-137)")
	}
	if items[0].Episodes != 3 {
		t.Errorf("items[0].Episodes = %d, want 3", items[0].Episodes)
	}
	if items[0].Rank != 1 {
		t.Errorf("items[0].Rank = %d, want 1", items[0].Rank)
	}
	if items[1].ID != 2 {
		t.Errorf("items[1].ID = %d, want 2", items[1].ID)
	}
	if items[1].Rank != 2 {
		t.Errorf("items[1].Rank = %d, want 2", items[1].Rank)
	}
}

func TestCharactersLimitRespected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(mockCharacters))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	items, err := c.Characters(context.Background(), "", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Errorf("len = %d, want 1", len(items))
	}
}

func TestCharactersRetriesOn503(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(mockCharacters))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	items, err := c.Characters(context.Background(), "", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Errorf("len = %d, want 2", len(items))
	}
	if got := hits.Load(); got != 2 {
		t.Errorf("server saw %d requests, want 2", got)
	}
}

func TestEpisodesParsesItems(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(mockEpisodes))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	items, err := c.Episodes(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("len = %d, want 2", len(items))
	}
	if items[0].ID != 1 {
		t.Errorf("items[0].ID = %d, want 1", items[0].ID)
	}
	if items[0].Name != "Pilot" {
		t.Errorf("items[0].Name = %q, want %q", items[0].Name, "Pilot")
	}
	if items[0].Episode != "S01E01" {
		t.Errorf("items[0].Episode = %q, want %q", items[0].Episode, "S01E01")
	}
	if items[0].Characters != 3 {
		t.Errorf("items[0].Characters = %d, want 3", items[0].Characters)
	}
	if items[0].AirDate != "December 2, 2013" {
		t.Errorf("items[0].AirDate = %q, want %q", items[0].AirDate, "December 2, 2013")
	}
	if items[1].ID != 2 {
		t.Errorf("items[1].ID = %d, want 2", items[1].ID)
	}
}
