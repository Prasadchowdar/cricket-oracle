package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"cricket-oracle/internal/chain"
	"cricket-oracle/internal/markets"
	"cricket-oracle/internal/signing"
	"cricket-oracle/internal/state"

	gws "github.com/gorilla/websocket"
)

const (
	EventBallDelivered   = "BALL_DELIVERED"
	EventOverComplete    = "OVER_COMPLETE"
	EventBatterDismissed = "BATTER_DISMISSED"
	EventTeamUpdate      = "TEAM_UPDATE"
	EventResultSigned    = "RESULT_SIGNED"
	EventTxSubmitted     = "TX_SUBMITTED"
	EventTxConfirmed     = "TX_CONFIRMED"
	EventTxFailed        = "TX_FAILED"
	EventInningsStart    = "INNINGS_START"
	EventInningsEnd      = "INNINGS_END"
	EventMatchEnd        = "MATCH_END"
	EventMatchStart      = "MATCH_START"
)

type OracleEvent struct {
	Type         string                `json:"type"`
	MatchID      string                `json:"match_id"`
	ResultType   string                `json:"result_type,omitempty"`
	ResultID     string                `json:"result_id,omitempty"`
	MatchState   *state.MatchState     `json:"match_state,omitempty"`
	BallResult   *markets.BallResult   `json:"ball_result,omitempty"`
	OverResult   *markets.OverResult   `json:"over_result,omitempty"`
	BatterResult *markets.BatterResult `json:"batter_result,omitempty"`
	TeamUpdate   *markets.TeamUpdate   `json:"team_update,omitempty"`
	SignedResult *signing.SignedResult `json:"signed_result,omitempty"`
	TxHash       string                `json:"tx_hash,omitempty"`
	TxLatencyMs  int64                 `json:"tx_latency_ms,omitempty"`
	BlockNumber  uint64                `json:"block_number,omitempty"`
	Error        string                `json:"error,omitempty"`
	Timestamp    int64                 `json:"timestamp"`
}

type Hub struct {
	mu            sync.RWMutex
	clients       map[*clientConn]struct{}
	upgrader      gws.Upgrader
	currentState  *state.MatchState
	oracleAddress string
	addresses     chain.ContractAddresses
	startedAt     time.Time
	totalBalls    uint64
	totalOvers    uint64
}

type clientConn struct {
	conn *gws.Conn
	mu   sync.Mutex
}

func NewHub(oracleAddress string, addresses chain.ContractAddresses) *Hub {
	hub := &Hub{
		clients:       make(map[*clientConn]struct{}),
		oracleAddress: oracleAddress,
		addresses:     addresses,
		startedAt:     time.Now(),
		upgrader: gws.Upgrader{
			CheckOrigin: func(*http.Request) bool { return true },
		},
	}
	go hub.pingLoop()
	return hub
}

func (h *Hub) Start(port int) {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", h.handleWS)
	mux.HandleFunc("/health", h.handleHealth)

	server := &http.Server{
		Addr:              ":" + strconv.Itoa(port),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("websocket server error: %v", err)
		}
	}()
}

func (h *Hub) Broadcast(event OracleEvent) {
	h.mu.RLock()
	if event.MatchState != nil {
		snapshot := event.MatchState.GetSnapshot()
		h.currentState = &snapshot
	}
	clients := make([]*clientConn, 0, len(h.clients))
	for client := range h.clients {
		clients = append(clients, client)
	}
	h.mu.RUnlock()

	payload, err := json.Marshal(event)
	if err != nil {
		return
	}

	for _, client := range clients {
		if err := client.write(gws.TextMessage, payload); err != nil {
			h.removeClient(client)
		}
	}
}

func (h *Hub) SetMatchState(snapshot state.MatchState) {
	h.mu.Lock()
	defer h.mu.Unlock()
	copySnapshot := snapshot.GetSnapshot()
	h.currentState = &copySnapshot
}

func (h *Hub) RecordBallSettlement() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.totalBalls++
}

func (h *Hub) RecordOverSettlement() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.totalOvers++
}

func (h *Hub) handleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := &clientConn{conn: conn}
	h.mu.Lock()
	h.clients[client] = struct{}{}
	currentState := h.currentState
	h.mu.Unlock()

	if currentState != nil {
		snapshot := currentState.GetSnapshot()
		initial := OracleEvent{
			Type:       EventMatchStart,
			MatchID:    snapshot.MatchID,
			MatchState: &snapshot,
			Timestamp:  time.Now().UnixMilli(),
		}
		payload, _ := json.Marshal(initial)
		if err := client.write(gws.TextMessage, payload); err != nil {
			h.removeClient(client)
			return
		}
	}

	go h.readLoop(client)
}

func (h *Hub) handleHealth(w http.ResponseWriter, _ *http.Request) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	currentOver := 0
	currentBall := 0
	matchID := ""
	if h.currentState != nil {
		currentOver = h.currentState.OverNumber
		currentBall = h.currentState.BallNumber
		matchID = h.currentState.MatchID
	}

	response := map[string]interface{}{
		"status":              "ok",
		"oracle_address":      h.oracleAddress,
		"ball_contract":       h.addresses.Ball.Hex(),
		"over_contract":       h.addresses.Over.Hex(),
		"batter_contract":     h.addresses.Batter.Hex(),
		"team_contract":       h.addresses.Team.Hex(),
		"match_id":            matchID,
		"current_over":        currentOver,
		"current_ball":        currentBall,
		"total_balls_settled": h.totalBalls,
		"total_overs_settled": h.totalOvers,
		"uptime_seconds":      int64(time.Since(h.startedAt).Seconds()),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

func (h *Hub) readLoop(client *clientConn) {
	defer h.removeClient(client)
	client.conn.SetReadLimit(1024)
	client.conn.SetReadDeadline(time.Now().Add(65 * time.Second))
	client.conn.SetPongHandler(func(string) error {
		client.conn.SetReadDeadline(time.Now().Add(65 * time.Second))
		return nil
	})

	for {
		if _, _, err := client.conn.ReadMessage(); err != nil {
			return
		}
	}
}

func (h *Hub) pingLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		h.mu.RLock()
		clients := make([]*clientConn, 0, len(h.clients))
		for client := range h.clients {
			clients = append(clients, client)
		}
		h.mu.RUnlock()

		for _, client := range clients {
			if err := client.write(gws.PingMessage, nil); err != nil {
				h.removeClient(client)
			}
		}
	}
}

func (h *Hub) removeClient(client *clientConn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[client]; !ok {
		return
	}
	delete(h.clients, client)
	_ = client.conn.Close()
}

func (c *clientConn) write(messageType int, payload []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return c.conn.WriteMessage(messageType, payload)
}
