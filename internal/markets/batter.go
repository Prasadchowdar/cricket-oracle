package markets

import (
	"fmt"
	"math"
	"strings"

	"cricket-oracle/internal/state"
)

type BatterResult struct {
	ResultID      string  `json:"result_id"` // "batter_match001_kohli"
	MatchID       string  `json:"match_id"`
	BatsmanName   string  `json:"batsman_name"`
	Runs          int     `json:"runs"`
	Fours         int     `json:"fours"`
	Sixes         int     `json:"sixes"`
	BallsFaced    int     `json:"balls_faced"`
	StrikeRate    float64 `json:"strike_rate"`
	DismissalType string  `json:"dismissal_type"` // "CAUGHT","BOWLED","RUN_OUT","LBW","STUMPED","HIT_WICKET",""
	RunsOverUnder string  `json:"runs_over_under"`
	FoursResult   string  `json:"fours_result"`
	SixesResult   string  `json:"sixes_result"`
	SRResult      string  `json:"sr_result"`
	Timestamp     int64   `json:"timestamp"`
}

func ResolveBatterResult(matchID string, dismissed *state.BatterSnapshot, timestamp int64) BatterResult {
	strikeRate := 0.0
	if dismissed != nil && dismissed.BallsFaced > 0 {
		strikeRate = math.Round((float64(dismissed.Runs)/float64(dismissed.BallsFaced))*10000) / 100
	}

	runsOverUnder := "UNDER"
	foursResult := "UNDER"
	sixesResult := "UNDER"
	srResult := "UNDER"
	resultID := fmt.Sprintf("batter_%s_unknown", matchID)
	name := "Unknown Batter"

	if dismissed != nil {
		if dismissed.Runs > 30 {
			runsOverUnder = "OVER"
		}
		if dismissed.Fours >= 3 {
			foursResult = "OVER"
		}
		if dismissed.Sixes >= 2 {
			sixesResult = "OVER"
		}
		if strikeRate > 120 {
			srResult = "OVER"
		}

		name = dismissed.Name
		resultID = fmt.Sprintf("batter_%s_%s", matchID, sanitizeName(dismissed.Name))
	}

	return BatterResult{
		ResultID:      resultID,
		MatchID:       matchID,
		BatsmanName:   name,
		Runs:          valueOrZero(dismissed, func(b *state.BatterSnapshot) int { return b.Runs }),
		Fours:         valueOrZero(dismissed, func(b *state.BatterSnapshot) int { return b.Fours }),
		Sixes:         valueOrZero(dismissed, func(b *state.BatterSnapshot) int { return b.Sixes }),
		BallsFaced:    valueOrZero(dismissed, func(b *state.BatterSnapshot) int { return b.BallsFaced }),
		StrikeRate:    strikeRate,
		DismissalType: stringOrEmpty(dismissed, func(b *state.BatterSnapshot) string { return b.DismissalType }),
		RunsOverUnder: runsOverUnder,
		FoursResult:   foursResult,
		SixesResult:   sixesResult,
		SRResult:      srResult,
		Timestamp:     timestamp,
	}
}

func sanitizeName(name string) string {
	sanitized := strings.ToLower(strings.ReplaceAll(name, " ", "_"))
	return strings.ReplaceAll(sanitized, "-", "_")
}

func valueOrZero(snapshot *state.BatterSnapshot, getter func(*state.BatterSnapshot) int) int {
	if snapshot == nil {
		return 0
	}
	return getter(snapshot)
}

func stringOrEmpty(snapshot *state.BatterSnapshot, getter func(*state.BatterSnapshot) string) string {
	if snapshot == nil {
		return ""
	}
	return getter(snapshot)
}
