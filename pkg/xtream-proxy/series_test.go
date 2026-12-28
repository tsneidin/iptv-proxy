package xtreamproxy

import (
	"encoding/json"
	"testing"

	xtream "github.com/kludgarr/go.xtream-codes"
)

func TestSeriesInfoNumbers(t *testing.T) {
	for name, fields := range map[string]string{
		"quoted":          `"category_id":"12","rating":"9"`,
		"numericCategory": `"category_id":12,"rating":"9"`,
		"numericRating":   `"category_id":"12","rating":9`,
		"numericBoth":     `"category_id":12,"rating":9`,
	} {
		t.Run(name, func(t *testing.T) {
			var s xtream.Series
			if err := json.Unmarshal([]byte(`{"info":{`+fields+`},"episodes":{"1":[{"episode_num":1}]}}`), &s); err != nil {
				t.Fatal(err)
			}
			if s.Info.CategoryID == nil || s.Info.CategoryID.Int() != 12 || s.Info.Rating.Float64() != 9 || len(s.Episodes["1"]) != 1 {
				t.Fatal("incorrect series metadata or episodes")
			}
		})
	}
}

func TestSeriesEpisodeText(t *testing.T) {
	for _, raw := range []string{"123", `"123"`} {
		var s xtream.Series
		if err := json.Unmarshal([]byte(`{"info":{"episode_run_time":`+raw+`},"episodes":{"1":[{"id":`+raw+`,"added":`+raw+`}]}}`), &s); err != nil {
			t.Fatal(err)
		}
		ep := s.Episodes["1"][0]
		if s.Info.EpisodeRunTime.Int() != 123 || ep.ID.Int() != 123 || ep.Added.Unix() != 123 {
			t.Fatal("runtime, episode ID or date lost")
		}
	}
}
