package pokeapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGetPokemon(t *testing.T) {
	cases := []struct {
		name     string
		status   int
		body     string
		wantErr  bool
		requests int // after asking twice
	}{
		{name: "success is cached", status: 200, body: `{"name":"pidgey"}`, requests: 1},
		{name: "not found is not cached", status: 404, body: `Not Found`, wantErr: true, requests: 2},
		{name: "bad JSON is not cached", status: 200, body: `{`, wantErr: true, requests: 2},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				w.WriteHeader(c.status)
				w.Write([]byte(c.body))
			}))
			defer server.Close()

			client := NewClient(server.URL, time.Minute)
			for range 2 {
				_, err := client.GetPokemon("pidgey")
				if (err != nil) != c.wantErr {
					t.Errorf("error = %v, wantErr %v", err, c.wantErr)
				}
			}
			if requests != c.requests {
				t.Errorf("requests = %d, want %d", requests, c.requests)
			}
		})
	}
}
