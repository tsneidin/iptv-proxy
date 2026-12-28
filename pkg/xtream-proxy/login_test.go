package xtreamproxy

import (
	"encoding/json"
	xtream "github.com/kludgarr/go.xtream-codes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestActiveConnections(t *testing.T) {
	for _, value := range []string{"2", `"2"`, "0", `"0"`, `"bad"`} {
		t.Run(value, func(t *testing.T) {
			var response xtream.AuthenticationResponse
			err := json.Unmarshal([]byte(`{"user_info":{"active_cons":`+value+`}}`), &response)
			if err != nil {
				t.Fatal(err)
			}
			want := 2
			if value == `"bad"` || value == "0" || value == `"0"` {
				want = 0
			}
			if got := response.UserInfo.ActiveConnections.Int(); got != want {
				t.Fatalf("got %d, want %d", got, want)
			}
		})
	}
}

func TestSeriesLoginAndPlayerHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("action") {
		case "":
			if r.UserAgent() != "go.xstream-codes (Go-http-client/1.1)" {
				t.Error("unexpected login agent")
			}
			w.Write([]byte(`{"user_info":{"auth":1,"username":"fixture-user","active_cons":1},"server_info":{"port":80}}`))
		case "get_series_info":
			if r.UserAgent() != "fixture-player" {
				t.Error("player agent not forwarded")
			}
			w.Write([]byte(`{"info":{"category_id":12,"rating":8.5,"episode_run_time":42},"episodes":{"1":[{"id":321,"added":1700000000,"episode_num":1}]}}`))
		default:
			http.Error(w, "unexpected request", 400)
		}
	}))
	defer srv.Close()
	c, err := New("fixture-user", "fixture-password", srv.URL, "fixture-player")
	if err != nil {
		t.Fatal(err)
	}
	s, err := c.GetSeriesInfo("123")
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Episodes["1"]) != 1 || s.Episodes["1"][0].ID.Int() != 321 || s.Info.Rating.Float64() != 8.5 {
		t.Fatal("lost episode or fractional rating")
	}
}
