package logger

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

type AuditEntry struct {
	ResultType  string `json:"result_type"`
	ResultID    string `json:"result_id"`
	MatchID     string `json:"match_id"`
	PayloadHash string `json:"payload_hash"`
	Signature   string `json:"signature"`
	OracleAddr  string `json:"oracle_address"`
	TxHash      string `json:"tx_hash"`
	BlockNumber uint64 `json:"block_number"`
	GasUsed     uint64 `json:"gas_used"`
	LatencyMs   int64  `json:"latency_ms"`
	SettledAt   int64  `json:"settled_at"`
}

type AuditLogger struct {
	mu   sync.Mutex
	file *os.File
}

func NewAuditLogger(path string) (*AuditLogger, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open audit log: %w", err)
	}
	return &AuditLogger{file: file}, nil
}

func (l *AuditLogger) Append(entry AuditEntry) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	bytes, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("marshal audit entry: %w", err)
	}
	if _, err := l.file.Write(append(bytes, '\n')); err != nil {
		return fmt.Errorf("write audit entry: %w", err)
	}
	return l.file.Sync()
}

func (l *AuditLogger) Close() error {
	if l == nil || l.file == nil {
		return nil
	}
	return l.file.Close()
}
