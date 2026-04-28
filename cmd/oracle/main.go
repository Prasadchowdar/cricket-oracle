package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"cricket-oracle/internal/chain"
	"cricket-oracle/internal/logger"
	"cricket-oracle/internal/markets"
	"cricket-oracle/internal/signing"
	"cricket-oracle/internal/simulator"
	"cricket-oracle/internal/state"
	oraclews "cricket-oracle/internal/websocket"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	signer, err := signing.NewSignerFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	publisher, err := chain.NewPublisherFromEnv(signer.OracleAddress())
	if err != nil {
		log.Fatal(err)
	}
	defer publisher.Close()

	wsPort := envInt("WS_PORT", 8080)
	hub := oraclews.NewHub(signer.OracleAddress().Hex(), publisher.Addresses())
	hub.Start(wsPort)

	auditLogPath := os.Getenv("AUDIT_LOG_PATH")
	if auditLogPath == "" {
		auditLogPath = "./audit.log"
	}
	auditLogger, err := logger.NewAuditLogger(auditLogPath)
	if err != nil {
		log.Fatal(err)
	}
	defer auditLogger.Close()

	simulatorEngine := simulator.NewMatchSimulator()
	matchState := state.NewMatchState(simulatorEngine.CurrentMatchID())

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	ballCh := simulatorEngine.Start(ctx)

	log.Printf("Cricket Oracle Node running. Oracle: %s", signer.OracleAddress().Hex())
	hub.Broadcast(oraclews.OracleEvent{
		Type:      oraclews.EventMatchStart,
		MatchID:   matchState.MatchID,
		Timestamp: time.Now().UnixMilli(),
	})

	currentMatchID := matchState.MatchID
	currentInnings := matchState.InningsNum

	for {
		select {
		case <-ctx.Done():
			return
		case ball, ok := <-ballCh:
			if !ok {
				return
			}

			if ball.MatchID != currentMatchID {
				hub.Broadcast(oraclews.OracleEvent{
					Type:      oraclews.EventMatchEnd,
					MatchID:   currentMatchID,
					Timestamp: time.Now().UnixMilli(),
				})
				matchState = state.NewMatchState(ball.MatchID)
				currentMatchID = ball.MatchID
				currentInnings = ball.InningsNum
				hub.Broadcast(oraclews.OracleEvent{
					Type:      oraclews.EventMatchStart,
					MatchID:   currentMatchID,
					Timestamp: time.Now().UnixMilli(),
				})
			} else if ball.InningsNum != currentInnings {
				hub.Broadcast(oraclews.OracleEvent{
					Type:      oraclews.EventInningsEnd,
					MatchID:   currentMatchID,
					Timestamp: time.Now().UnixMilli(),
				})
				matchState = state.NewMatchState(ball.MatchID)
				currentInnings = ball.InningsNum
				hub.Broadcast(oraclews.OracleEvent{
					Type:      oraclews.EventInningsStart,
					MatchID:   currentMatchID,
					Timestamp: time.Now().UnixMilli(),
				})
			}

			matchState.ProcessBall(ball)
			snapshot := matchState.GetSnapshot()
			hub.SetMatchState(snapshot)

			ballResult := markets.ResolveBallResult(ball)
			signedBall, err := signer.Sign(ballResult)
			if err != nil {
				log.Printf("sign ball result: %v", err)
				continue
			}

			hub.Broadcast(oraclews.OracleEvent{
				Type:       oraclews.EventBallDelivered,
				MatchID:    snapshot.MatchID,
				MatchState: &snapshot,
				BallResult: &ballResult,
				Timestamp:  time.Now().UnixMilli(),
			})
			hub.Broadcast(oraclews.OracleEvent{
				Type:         oraclews.EventResultSigned,
				MatchID:      snapshot.MatchID,
				SignedResult: signedBall,
				Timestamp:    time.Now().UnixMilli(),
			})

			publisher.PublishBallResultAsync(ballResult, signedBall.Signature, publishCallbacks(hub, auditLogger, signedBall))

			if matchState.IsOverComplete() {
				overResult := markets.ResolveOverResult(snapshot)
				signedOver, err := signer.Sign(overResult)
				if err == nil {
					hub.Broadcast(oraclews.OracleEvent{
						Type:       oraclews.EventOverComplete,
						MatchID:    snapshot.MatchID,
						MatchState: &snapshot,
						OverResult: &overResult,
						Timestamp:  time.Now().UnixMilli(),
					})
					hub.Broadcast(oraclews.OracleEvent{
						Type:         oraclews.EventResultSigned,
						MatchID:      snapshot.MatchID,
						SignedResult: signedOver,
						Timestamp:    time.Now().UnixMilli(),
					})
					publisher.PublishOverResultAsync(overResult, signedOver.Signature, publishCallbacks(hub, auditLogger, signedOver))
				} else {
					log.Printf("sign over result: %v", err)
				}

				teamUpdate := markets.ResolveTeamUpdate(snapshot)
				signedTeam, err := signer.Sign(teamUpdate)
				if err == nil {
					hub.Broadcast(oraclews.OracleEvent{
						Type:       oraclews.EventTeamUpdate,
						MatchID:    snapshot.MatchID,
						MatchState: &snapshot,
						TeamUpdate: &teamUpdate,
						Timestamp:  time.Now().UnixMilli(),
					})
					hub.Broadcast(oraclews.OracleEvent{
						Type:         oraclews.EventResultSigned,
						MatchID:      snapshot.MatchID,
						SignedResult: signedTeam,
						Timestamp:    time.Now().UnixMilli(),
					})
					publisher.PublishTeamUpdateAsync(teamUpdate, signedTeam.Signature, publishCallbacks(hub, auditLogger, signedTeam))
				} else {
					log.Printf("sign team update: %v", err)
				}

				matchState.ResetOver()
			}

			if matchState.IsBatterOut() {
				dismissed := matchState.GetDismissedBatter()
				batterResult := markets.ResolveBatterResult(snapshot.MatchID, dismissed, snapshot.Timestamp)
				signedBatter, err := signer.Sign(batterResult)
				if err == nil {
					hub.Broadcast(oraclews.OracleEvent{
						Type:         oraclews.EventBatterDismissed,
						MatchID:      snapshot.MatchID,
						MatchState:   &snapshot,
						BatterResult: &batterResult,
						Timestamp:    time.Now().UnixMilli(),
					})
					hub.Broadcast(oraclews.OracleEvent{
						Type:         oraclews.EventResultSigned,
						MatchID:      snapshot.MatchID,
						SignedResult: signedBatter,
						Timestamp:    time.Now().UnixMilli(),
					})
					publisher.PublishBatterResultAsync(batterResult, signedBatter.Signature, publishCallbacks(hub, auditLogger, signedBatter))
				} else {
					log.Printf("sign batter result: %v", err)
				}
			}

			if snapshot.IsInningsComplete {
				hub.Broadcast(oraclews.OracleEvent{
					Type:       oraclews.EventInningsEnd,
					MatchID:    snapshot.MatchID,
					MatchState: &snapshot,
					Timestamp:  time.Now().UnixMilli(),
				})
			}
		}
	}
}

func publishCallbacks(hub *oraclews.Hub, auditLogger *logger.AuditLogger, signed *signing.SignedResult) chain.PublishCallbacks {
	return chain.PublishCallbacks{
		OnSubmitted: func(result chain.TxResult) {
			hub.Broadcast(oraclews.OracleEvent{
				Type:       oraclews.EventTxSubmitted,
				MatchID:    signed.MatchID,
				ResultType: result.ResultType,
				ResultID:   result.ResultID,
				TxHash:     result.TxHash,
				Timestamp:  time.Now().UnixMilli(),
			})
		},
		OnConfirmed: func(result chain.TxResult) {
			if result.ResultType == "BALL" {
				hub.RecordBallSettlement()
			}
			if result.ResultType == "OVER" {
				hub.RecordOverSettlement()
			}

			hub.Broadcast(oraclews.OracleEvent{
				Type:        oraclews.EventTxConfirmed,
				MatchID:     signed.MatchID,
				ResultType:  result.ResultType,
				ResultID:    result.ResultID,
				TxHash:      result.TxHash,
				TxLatencyMs: result.LatencyMs,
				BlockNumber: result.BlockNumber,
				Timestamp:   time.Now().UnixMilli(),
			})

			if err := auditLogger.Append(logger.AuditEntry{
				ResultType:  signed.ResultType,
				ResultID:    signed.ResultID,
				MatchID:     signed.MatchID,
				PayloadHash: signed.PayloadHash,
				Signature:   signed.Signature,
				OracleAddr:  signed.OracleAddr,
				TxHash:      result.TxHash,
				BlockNumber: result.BlockNumber,
				GasUsed:     result.GasUsed,
				LatencyMs:   result.LatencyMs,
				SettledAt:   time.Now().UnixMilli(),
			}); err != nil {
				log.Printf("append audit log: %v", err)
			}
		},
		OnFailed: func(result chain.TxResult, err error) {
			hub.Broadcast(oraclews.OracleEvent{
				Type:       oraclews.EventTxFailed,
				MatchID:    signed.MatchID,
				ResultType: result.ResultType,
				ResultID:   result.ResultID,
				TxHash:     result.TxHash,
				Error:      err.Error(),
				Timestamp:  time.Now().UnixMilli(),
			})
		},
	}
}

func envInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}
