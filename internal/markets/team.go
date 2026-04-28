package markets

import (
	"fmt"

	"cricket-oracle/internal/state"
)

type TeamUpdate struct {
	ResultID        string  `json:"result_id"` // "team_match001_over12"
	MatchID         string  `json:"match_id"`
	OverNumber      int     `json:"over_number"`
	TotalRuns       int     `json:"total_runs"`
	TotalWickets    int     `json:"total_wickets"`
	TotalFours      int     `json:"total_fours"`
	TotalSixes      int     `json:"total_sixes"`
	RunRate         float64 `json:"run_rate"`
	ProjectedTotal  int     `json:"projected_total"`
	TotalOverUnder  string  `json:"total_over_under"`
	PowerplayResult string  `json:"powerplay_result"`
	FirstTenResult  string  `json:"first_ten_result"`
	Timestamp       int64   `json:"timestamp"`
}

func ResolveTeamUpdate(snapshot state.MatchState) TeamUpdate {
	totalOverUnder := "UNDER"
	if snapshot.ProjectedTotal > 160 {
		totalOverUnder = "OVER"
	}

	powerplayResult := ""
	if snapshot.OverNumber == 5 {
		if snapshot.TeamScore > 45 {
			powerplayResult = "OVER"
		} else {
			powerplayResult = "UNDER"
		}
	}

	firstTenResult := ""
	if snapshot.OverNumber == 9 {
		if snapshot.TeamScore > 75 {
			firstTenResult = "OVER"
		} else {
			firstTenResult = "UNDER"
		}
	}

	return TeamUpdate{
		ResultID:        fmt.Sprintf("team_%s_over%d", snapshot.MatchID, snapshot.OverNumber),
		MatchID:         snapshot.MatchID,
		OverNumber:      snapshot.OverNumber,
		TotalRuns:       snapshot.TeamScore,
		TotalWickets:    snapshot.TeamWickets,
		TotalFours:      snapshot.TotalFours,
		TotalSixes:      snapshot.TotalSixes,
		RunRate:         snapshot.RunRate,
		ProjectedTotal:  snapshot.ProjectedTotal,
		TotalOverUnder:  totalOverUnder,
		PowerplayResult: powerplayResult,
		FirstTenResult:  firstTenResult,
		Timestamp:       snapshot.Timestamp,
	}
}
