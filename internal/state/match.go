package state

import (
	"math"
	"sync"

	"cricket-oracle/internal/simulator"
)

type MatchState struct {
	MatchID            string                  `json:"match_id"`
	InningsNum         int                     `json:"innings_num"`
	OverNumber         int                     `json:"over_number"`
	BallNumber         int                     `json:"ball_number"`
	TeamScore          int                     `json:"team_score"`
	TeamWickets        int                     `json:"team_wickets"`
	TotalFours         int                     `json:"total_fours"`
	TotalSixes         int                     `json:"total_sixes"`
	CurrentOverRuns    int                     `json:"current_over_runs"`
	CurrentOverFours   int                     `json:"current_over_fours"`
	CurrentOverSixes   int                     `json:"current_over_sixes"`
	CurrentOverWickets int                     `json:"current_over_wickets"`
	BatsmanName        string                  `json:"batsman_name"`
	BatsmanRuns        int                     `json:"batsman_runs"`
	BatsmanFours       int                     `json:"batsman_fours"`
	BatsmanSixes       int                     `json:"batsman_sixes"`
	BatsmanBalls       int                     `json:"batsman_balls"`
	BowlerName         string                  `json:"bowler_name"`
	RunRate            float64                 `json:"run_rate"`
	ProjectedTotal     int                     `json:"projected_total"`
	LastBall           *simulator.BallDelivery `json:"last_ball"`
	IsInningsComplete  bool                    `json:"is_innings_complete"`
	Timestamp          int64                   `json:"timestamp"`

	mu            sync.RWMutex
	batters       map[string]*BatterSnapshot
	lastBatterOut bool
	lastDismissed *BatterSnapshot
}

type BatterSnapshot struct {
	Name          string `json:"name"`
	Runs          int    `json:"runs"`
	Fours         int    `json:"fours"`
	Sixes         int    `json:"sixes"`
	BallsFaced    int    `json:"balls_faced"`
	DismissalType string `json:"dismissal_type"`
}

func NewMatchState(matchID string) *MatchState {
	return &MatchState{
		MatchID:    matchID,
		InningsNum: 1,
		batters:    make(map[string]*BatterSnapshot),
	}
}

func (m *MatchState) ProcessBall(ball simulator.BallDelivery) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.MatchID != ball.MatchID {
		m.resetForMatchLocked(ball.MatchID, ball.InningsNum)
	} else if m.InningsNum != ball.InningsNum {
		m.resetForInningsLocked(ball.InningsNum)
	}

	m.MatchID = ball.MatchID
	m.InningsNum = ball.InningsNum
	m.OverNumber = ball.OverNumber
	m.BallNumber = ball.BallNumber
	m.BowlerName = ball.BowlerName
	m.Timestamp = ball.Timestamp
	m.lastBatterOut = ball.IsWicket

	ballCopy := ball
	m.LastBall = &ballCopy

	stats := m.ensureBatterLocked(ball.BatsmanName)
	stats.Name = ball.BatsmanName
	stats.Runs += ball.RunsScored
	if !ball.IsWide && !ball.IsNoBall {
		stats.BallsFaced++
	}
	if ball.IsFour {
		stats.Fours++
	}
	if ball.IsSix {
		stats.Sixes++
	}

	m.TeamScore += ball.RunsScored
	if ball.IsFour {
		m.TotalFours++
		m.CurrentOverFours++
	}
	if ball.IsSix {
		m.TotalSixes++
		m.CurrentOverSixes++
	}
	if ball.IsWicket {
		m.TeamWickets++
		m.CurrentOverWickets++
		stats.DismissalType = ball.DismissalType
		dismissed := *stats
		m.lastDismissed = &dismissed
	}
	m.CurrentOverRuns += ball.RunsScored

	m.BatsmanName = stats.Name
	m.BatsmanRuns = stats.Runs
	m.BatsmanFours = stats.Fours
	m.BatsmanSixes = stats.Sixes
	m.BatsmanBalls = stats.BallsFaced

	m.RecalculateRunRate()
	m.RecalculateProjected()
	m.IsInningsComplete = m.TeamWickets >= 10 || (m.OverNumber == 19 && m.BallNumber == 6)
}

func (m *MatchState) GetSnapshot() MatchState {
	m.mu.RLock()
	defer m.mu.RUnlock()

	snapshot := *m
	snapshot.mu = sync.RWMutex{}
	snapshot.batters = nil
	snapshot.lastDismissed = nil
	if m.lastDismissed != nil {
		copyDismissed := *m.lastDismissed
		snapshot.lastDismissed = &copyDismissed
	}
	if m.LastBall != nil {
		lastBallCopy := *m.LastBall
		snapshot.LastBall = &lastBallCopy
	}
	return snapshot
}

func (m *MatchState) IsOverComplete() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.LastBall != nil && m.BallNumber == 6
}

func (m *MatchState) IsBatterOut() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.lastBatterOut
}

func (m *MatchState) InningsComplete() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.IsInningsComplete
}

func (m *MatchState) ResetOver() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.CurrentOverRuns = 0
	m.CurrentOverFours = 0
	m.CurrentOverSixes = 0
	m.CurrentOverWickets = 0
}

func (m *MatchState) ResetInnings() {
	m.mu.Lock()
	defer m.mu.Unlock()
	nextInnings := m.InningsNum + 1
	if nextInnings > 2 {
		nextInnings = 1
	}
	m.resetForInningsLocked(nextInnings)
}

func (m *MatchState) RecalculateRunRate() {
	overs := float64(m.OverNumber) + float64(m.BallNumber)/6.0
	if overs <= 0 {
		m.RunRate = 0
		return
	}
	m.RunRate = math.Round((float64(m.TeamScore)/overs)*100) / 100
}

func (m *MatchState) RecalculateProjected() {
	m.ProjectedTotal = int(math.Round(m.RunRate * 20))
}

func (m *MatchState) GetDismissedBatter() *BatterSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.lastDismissed == nil {
		return nil
	}
	copyDismissed := *m.lastDismissed
	return &copyDismissed
}

func (m *MatchState) resetForMatchLocked(matchID string, inningsNum int) {
	m.MatchID = matchID
	m.resetForInningsLocked(inningsNum)
}

func (m *MatchState) resetForInningsLocked(inningsNum int) {
	m.InningsNum = inningsNum
	m.OverNumber = 0
	m.BallNumber = 0
	m.TeamScore = 0
	m.TeamWickets = 0
	m.TotalFours = 0
	m.TotalSixes = 0
	m.CurrentOverRuns = 0
	m.CurrentOverFours = 0
	m.CurrentOverSixes = 0
	m.CurrentOverWickets = 0
	m.BatsmanName = ""
	m.BatsmanRuns = 0
	m.BatsmanFours = 0
	m.BatsmanSixes = 0
	m.BatsmanBalls = 0
	m.BowlerName = ""
	m.RunRate = 0
	m.ProjectedTotal = 0
	m.LastBall = nil
	m.IsInningsComplete = false
	m.Timestamp = 0
	m.batters = make(map[string]*BatterSnapshot)
	m.lastBatterOut = false
	m.lastDismissed = nil
}

func (m *MatchState) ensureBatterLocked(name string) *BatterSnapshot {
	stats, ok := m.batters[name]
	if ok {
		return stats
	}
	stats = &BatterSnapshot{Name: name}
	m.batters[name] = stats
	return stats
}
