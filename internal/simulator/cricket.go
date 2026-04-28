package simulator

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"sync"
	"time"
)

const (
	DeliveryInterval = 30 * time.Second
	MatchResetDelay  = 10 * time.Second
)

type BallDelivery struct {
	Timestamp     int64  `json:"timestamp"`
	MatchID       string `json:"match_id"`
	InningsNum    int    `json:"innings_num"` // 1 or 2
	OverNumber    int    `json:"over_number"` // 0-19
	BallNumber    int    `json:"ball_number"` // 1-6
	RunsScored    int    `json:"runs_scored"` // 0,1,2,3,4,6
	IsWicket      bool   `json:"is_wicket"`
	IsFour        bool   `json:"is_four"`
	IsSix         bool   `json:"is_six"`
	IsDot         bool   `json:"is_dot"`
	IsWide        bool   `json:"is_wide"`
	IsNoBall      bool   `json:"is_no_ball"`
	DismissalType string `json:"dismissal_type"` // "CAUGHT","BOWLED","RUN_OUT","LBW","STUMPED","HIT_WICKET",""
	BatsmanName   string `json:"batsman_name"`
	BowlerName    string `json:"bowler_name"`
}

type MatchSimulator struct {
	mu          sync.Mutex
	rng         *rand.Rand
	sessionID   string
	matchSeq    int
	matchID     string
	inningsNum  int
	overNumber  int
	ballNumber  int
	wickets     int
	strikerIdx  int
	nonStriker  int
	currentTeam int
}

type weightedOutcome struct {
	label  string
	weight float64
}

var battingOrders = [][]string{
	{
		"Rohit Sharma",
		"Yashasvi Jaiswal",
		"Virat Kohli",
		"Suryakumar Yadav",
		"Rishabh Pant",
		"Hardik Pandya",
		"Ravindra Jadeja",
		"Axar Patel",
		"Jasprit Bumrah",
		"Arshdeep Singh",
		"Mohammed Siraj",
	},
	{
		"David Warner",
		"Travis Head",
		"Steve Smith",
		"Marnus Labuschagne",
		"Glenn Maxwell",
		"Marcus Stoinis",
		"Josh Inglis",
		"Pat Cummins",
		"Mitchell Starc",
		"Adam Zampa",
		"Josh Hazlewood",
	},
}

var bowlingUnits = [][]string{
	{"Mitchell Starc", "Pat Cummins", "Josh Hazlewood", "Adam Zampa", "Marcus Stoinis"},
	{"Jasprit Bumrah", "Mohammed Siraj", "Arshdeep Singh", "Hardik Pandya", "Ravindra Jadeja"},
}

var wicketOutcomes = []weightedOutcome{
	{label: "CAUGHT", weight: 45},
	{label: "BOWLED", weight: 25},
	{label: "LBW", weight: 15},
	{label: "RUN_OUT", weight: 8},
	{label: "STUMPED", weight: 5},
	{label: "HIT_WICKET", weight: 2},
}

func NewMatchSimulator() *MatchSimulator {
	s := &MatchSimulator{
		rng:       rand.New(rand.NewSource(time.Now().UnixNano())),
		sessionID: resolveSessionID(),
	}
	s.resetMatchLocked()
	return s
}

func (s *MatchSimulator) Start(ctx context.Context) <-chan BallDelivery {
	out := make(chan BallDelivery)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(DeliveryInterval):
				ball := s.NextBall()
				select {
				case out <- ball:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out
}

func (s *MatchSimulator) NextBall() BallDelivery {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.inningsCompleteLocked() {
		if s.inningsNum == 1 {
			s.advanceToNextInningsLocked()
		} else {
			time.Sleep(MatchResetDelay)
			s.resetMatchLocked()
		}
	}

	battingTeam := battingOrders[s.currentTeam]
	bowlingTeam := bowlingUnits[s.currentTeam]
	batsmanName := battingTeam[s.strikerIdx]
	bowlerName := bowlingTeam[s.overNumber%len(bowlingTeam)]

	runsScored, isWide, isNoBall, isFour, isSix, isDot := s.sampleScoringOutcomeLocked()
	isWicket := false
	dismissalType := ""

	if !isWide && !isNoBall && s.rollWicketLocked() && s.wickets < 10 {
		isWicket = true
		dismissalType = s.sampleWeightedLabelLocked(wicketOutcomes)
		s.wickets++
		if s.wickets < len(battingTeam)-1 {
			s.strikerIdx = s.wickets + 1
		}
	}

	delivery := BallDelivery{
		Timestamp:     time.Now().UnixMilli(),
		MatchID:       s.matchID,
		InningsNum:    s.inningsNum,
		OverNumber:    s.overNumber,
		BallNumber:    s.ballNumber + 1,
		RunsScored:    runsScored,
		IsWicket:      isWicket,
		IsFour:        isFour,
		IsSix:         isSix,
		IsDot:         isDot,
		IsWide:        isWide,
		IsNoBall:      isNoBall,
		DismissalType: dismissalType,
		BatsmanName:   batsmanName,
		BowlerName:    bowlerName,
	}

	s.advanceBallLocked(runsScored, isWicket)
	return delivery
}

func (s *MatchSimulator) CurrentMatchID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.matchID
}

func (s *MatchSimulator) advanceBallLocked(runsScored int, isWicket bool) {
	if !isWicket && runsScored%2 == 1 {
		s.strikerIdx, s.nonStriker = s.nonStriker, s.strikerIdx
	}

	s.ballNumber++
	if s.ballNumber >= 6 {
		s.ballNumber = 0
		s.overNumber++
		s.strikerIdx, s.nonStriker = s.nonStriker, s.strikerIdx
	}
}

func (s *MatchSimulator) inningsCompleteLocked() bool {
	return s.wickets >= 10 || s.overNumber >= 20
}

func (s *MatchSimulator) advanceToNextInningsLocked() {
	s.inningsNum = 2
	s.overNumber = 0
	s.ballNumber = 0
	s.wickets = 0
	s.strikerIdx = 0
	s.nonStriker = 1
	s.currentTeam = 1
}

func (s *MatchSimulator) resetMatchLocked() {
	s.matchSeq++
	s.matchID = fmt.Sprintf("%s_%03d", s.sessionID, s.matchSeq)
	s.inningsNum = 1
	s.overNumber = 0
	s.ballNumber = 0
	s.wickets = 0
	s.strikerIdx = 0
	s.nonStriker = 1
	s.currentTeam = 0
}

func (s *MatchSimulator) sampleScoringOutcomeLocked() (runs int, isWide, isNoBall, isFour, isSix, isDot bool) {
	outcomes := []weightedOutcome{
		{label: "DOT", weight: 35},
		{label: "ONE", weight: 25},
		{label: "TWO", weight: 10},
		{label: "THREE", weight: 3},
		{label: "FOUR", weight: 15},
		{label: "SIX", weight: 7},
		{label: "WIDE", weight: 3},
		{label: "NO_BALL", weight: 1},
	}

	if s.overNumber <= 5 {
		boostOutcome(outcomes, "FOUR", 1.20)
		boostOutcome(outcomes, "SIX", 1.20)
	} else if s.overNumber >= 16 {
		boostOutcome(outcomes, "FOUR", 1.20)
		boostOutcome(outcomes, "SIX", 1.30)
	}

	switch s.sampleWeightedLabelLocked(outcomes) {
	case "DOT":
		return 0, false, false, false, false, true
	case "ONE":
		return 1, false, false, false, false, false
	case "TWO":
		return 2, false, false, false, false, false
	case "THREE":
		return 3, false, false, false, false, false
	case "FOUR":
		return 4, false, false, true, false, false
	case "SIX":
		return 6, false, false, false, true, false
	case "WIDE":
		return 1, true, false, false, false, false
	case "NO_BALL":
		return 1, false, true, false, false, false
	default:
		return 0, false, false, false, false, true
	}
}

func (s *MatchSimulator) rollWicketLocked() bool {
	weight := 6.0
	if s.overNumber <= 5 {
		weight *= 0.70
	} else if s.overNumber >= 16 {
		weight *= 1.20
	}
	return s.rng.Float64()*100 < weight
}

func (s *MatchSimulator) sampleWeightedLabelLocked(outcomes []weightedOutcome) string {
	total := 0.0
	for _, outcome := range outcomes {
		total += outcome.weight
	}
	if total == 0 {
		return outcomes[0].label
	}

	target := s.rng.Float64() * total
	cursor := 0.0
	for _, outcome := range outcomes {
		cursor += outcome.weight
		if target <= cursor {
			return outcome.label
		}
	}
	return outcomes[len(outcomes)-1].label
}

func boostOutcome(outcomes []weightedOutcome, label string, factor float64) {
	for idx := range outcomes {
		if outcomes[idx].label == label {
			outcomes[idx].weight *= factor
			return
		}
	}
}

func resolveSessionID() string {
	if configured := os.Getenv("MATCH_ID_PREFIX"); configured != "" {
		return configured
	}
	return fmt.Sprintf("match_%s", time.Now().UTC().Format("20060102_150405"))
}
