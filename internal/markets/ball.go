package markets

import (
	"fmt"

	"cricket-oracle/internal/simulator"
)

type BallResult struct {
	ResultID       string `json:"result_id"` // "ball_match001_12_3"
	MatchID        string `json:"match_id"`
	OverNumber     int    `json:"over_number"`
	BallNumber     int    `json:"ball_number"`
	RunsScored     int    `json:"runs_scored"`
	IsWicket       bool   `json:"is_wicket"`
	IsFour         bool   `json:"is_four"`
	IsSix          bool   `json:"is_six"`
	IsDot          bool   `json:"is_dot"`
	DotOrRun       string `json:"dot_or_run"` // "DOT" or "RUN"
	BoundaryResult string `json:"boundary"`   // "BOUNDARY" or "NOT_BOUNDARY"
	WicketResult   string `json:"wicket"`     // "WICKET" or "NO_WICKET"
	Timestamp      int64  `json:"timestamp"`
}

func ResolveBallResult(ball simulator.BallDelivery) BallResult {
	dotOrRun := "RUN"
	if ball.RunsScored == 0 && !ball.IsWide && !ball.IsNoBall {
		dotOrRun = "DOT"
	}

	boundaryResult := "NOT_BOUNDARY"
	if ball.IsFour || ball.IsSix {
		boundaryResult = "BOUNDARY"
	}

	wicketResult := "NO_WICKET"
	if ball.IsWicket {
		wicketResult = "WICKET"
	}

	return BallResult{
		ResultID:       fmt.Sprintf("ball_%s_%d_%d", ball.MatchID, ball.OverNumber, ball.BallNumber),
		MatchID:        ball.MatchID,
		OverNumber:     ball.OverNumber,
		BallNumber:     ball.BallNumber,
		RunsScored:     ball.RunsScored,
		IsWicket:       ball.IsWicket,
		IsFour:         ball.IsFour,
		IsSix:          ball.IsSix,
		IsDot:          ball.IsDot,
		DotOrRun:       dotOrRun,
		BoundaryResult: boundaryResult,
		WicketResult:   wicketResult,
		Timestamp:      ball.Timestamp,
	}
}
