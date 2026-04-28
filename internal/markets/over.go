package markets

import (
	"fmt"
	"math"

	"cricket-oracle/internal/state"
)

type OverResult struct {
	ResultID      string  `json:"result_id"` // "over_match001_12"
	MatchID       string  `json:"match_id"`
	OverNumber    int     `json:"over_number"`
	TotalRuns     int     `json:"total_runs"`
	TotalFours    int     `json:"total_fours"`
	TotalSixes    int     `json:"total_sixes"`
	TotalWickets  int     `json:"total_wickets"`
	Economy       float64 `json:"economy"`
	RunsOverUnder string  `json:"runs_over_under"` // "OVER" or "UNDER" vs 6.5 line
	FoursResult   string  `json:"fours_result"`    // "OVER" or "UNDER" vs 1.5 line
	SixesResult   string  `json:"sixes_result"`    // "SIX" or "NO_SIX"
	WicketResult  string  `json:"wicket_result"`   // "WICKET" or "NO_WICKET"
	MaidenResult  string  `json:"maiden_result"`   // "MAIDEN" or "NOT_MAIDEN"
	Timestamp     int64   `json:"timestamp"`
}

func ResolveOverResult(snapshot state.MatchState) OverResult {
	runsOverUnder := "UNDER"
	if snapshot.CurrentOverRuns > 6 {
		runsOverUnder = "OVER"
	}

	foursResult := "UNDER"
	if snapshot.CurrentOverFours >= 2 {
		foursResult = "OVER"
	}

	sixesResult := "NO_SIX"
	if snapshot.CurrentOverSixes >= 1 {
		sixesResult = "SIX"
	}

	wicketResult := "NO_WICKET"
	if snapshot.CurrentOverWickets >= 1 {
		wicketResult = "WICKET"
	}

	maidenResult := "NOT_MAIDEN"
	if snapshot.CurrentOverRuns == 0 {
		maidenResult = "MAIDEN"
	}

	economy := math.Round(float64(snapshot.CurrentOverRuns)*100) / 100
	return OverResult{
		ResultID:      fmt.Sprintf("over_%s_%d", snapshot.MatchID, snapshot.OverNumber),
		MatchID:       snapshot.MatchID,
		OverNumber:    snapshot.OverNumber,
		TotalRuns:     snapshot.CurrentOverRuns,
		TotalFours:    snapshot.CurrentOverFours,
		TotalSixes:    snapshot.CurrentOverSixes,
		TotalWickets:  snapshot.CurrentOverWickets,
		Economy:       economy,
		RunsOverUnder: runsOverUnder,
		FoursResult:   foursResult,
		SixesResult:   sixesResult,
		WicketResult:  wicketResult,
		MaidenResult:  maidenResult,
		Timestamp:     snapshot.Timestamp,
	}
}
