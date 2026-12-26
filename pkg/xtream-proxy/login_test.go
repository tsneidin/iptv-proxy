package xtreamproxy

import (
	"encoding/json"
	xtream "github.com/tellytv/go.xtream-codes"
	"testing"
)

func TestActiveConnections(t *testing.T) {
	for _, value := range []string{"2", `"2"`, "0", `"0"`, `"bad"`} {
		t.Run(value, func(t *testing.T) {
			var response xtream.AuthenticationResponse
			err := json.Unmarshal([]byte(`{"user_info":{"active_cons":`+value+`}}`), &response)
			if value == `"bad"` {
				if err == nil {
					t.Fatal("accepted invalid count")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			want := xtream.FlexInt(2)
			if value == "0" || value == `"0"` {
				want = 0
			}
			if got := response.UserInfo.ActiveConnections; got != want {
				t.Fatalf("got %d, want %d", got, want)
			}
		})
	}
}
