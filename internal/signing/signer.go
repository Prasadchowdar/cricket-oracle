package signing

import (
	"crypto/ecdsa"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"math/big"
	"os"
	"strings"
	"time"

	"cricket-oracle/internal/markets"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

type SignedResult struct {
	ResultType  string      `json:"result_type"`
	ResultID    string      `json:"result_id"`
	MatchID     string      `json:"match_id"`
	Payload     interface{} `json:"payload"`
	PayloadHash string      `json:"payload_hash"`
	Signature   string      `json:"signature"`
	OracleAddr  string      `json:"oracle_address"`
	SignedAt    int64       `json:"signed_at"`
}

type Signer struct {
	privateKey *ecdsa.PrivateKey
	oracleAddr common.Address
}

func NewSignerFromEnv() (*Signer, error) {
	keyHex := strings.TrimSpace(os.Getenv("ORACLE_PRIVATE_KEY"))
	if keyHex == "" {
		privateKey, err := crypto.GenerateKey()
		if err != nil {
			return nil, fmt.Errorf("generate oracle key: %w", err)
		}
		address := crypto.PubkeyToAddress(privateKey.PublicKey)
		fmt.Printf("Generated ORACLE_PRIVATE_KEY=%s\n", hexKey(privateKey))
		fmt.Printf("Oracle address: %s\n", address.Hex())
		return nil, errors.New("save key to .env and restart")
	}
	return NewSignerFromHex(keyHex)
}

func NewSignerFromHex(keyHex string) (*Signer, error) {
	privateKey, err := crypto.HexToECDSA(strings.TrimPrefix(keyHex, "0x"))
	if err != nil {
		return nil, fmt.Errorf("parse oracle private key: %w", err)
	}
	return &Signer{
		privateKey: privateKey,
		oracleAddr: crypto.PubkeyToAddress(privateKey.PublicKey),
	}, nil
}

func (s *Signer) Sign(payload interface{}) (*SignedResult, error) {
	hash, resultType, resultID, matchID, err := s.hashPayload(payload)
	if err != nil {
		return nil, err
	}
	signature, err := crypto.Sign(hash, s.privateKey)
	if err != nil {
		return nil, fmt.Errorf("sign payload: %w", err)
	}
	return &SignedResult{
		ResultType:  resultType,
		ResultID:    resultID,
		MatchID:     matchID,
		Payload:     payload,
		PayloadHash: "0x" + hex.EncodeToString(hash),
		Signature:   "0x" + hex.EncodeToString(signature),
		OracleAddr:  s.oracleAddr.Hex(),
		SignedAt:    time.Now().UnixMilli(),
	}, nil
}

func (s *Signer) OracleAddress() common.Address {
	return s.oracleAddr
}

func HashForContract(payload interface{}) ([]byte, error) {
	hash, _, _, _, err := hashPayload(payload)
	return hash, err
}

func hexKey(privateKey *ecdsa.PrivateKey) string {
	return "0x" + hex.EncodeToString(crypto.FromECDSA(privateKey))
}

func (s *Signer) hashPayload(payload interface{}) ([]byte, string, string, string, error) {
	hash, resultType, resultID, matchID, err := hashPayload(payload)
	return hash, resultType, resultID, matchID, err
}

func hashPayload(payload interface{}) ([]byte, string, string, string, error) {
	switch typed := payload.(type) {
	case markets.BallResult:
		hash, err := hashValues(
			"string", typed.ResultID,
			"string", typed.MatchID,
			"uint256", typed.OverNumber,
			"uint256", typed.BallNumber,
			"uint256", typed.RunsScored,
			"bool", typed.IsWicket,
			"bool", typed.IsFour,
			"bool", typed.IsSix,
			"bool", typed.IsDot,
			"string", typed.DotOrRun,
			"string", typed.BoundaryResult,
			"string", typed.WicketResult,
			"uint256", typed.Timestamp,
		)
		return hash, "BALL", typed.ResultID, typed.MatchID, err
	case markets.OverResult:
		hash, err := hashValues(
			"string", typed.ResultID,
			"string", typed.MatchID,
			"uint256", typed.OverNumber,
			"uint256", typed.TotalRuns,
			"uint256", typed.TotalFours,
			"uint256", typed.TotalSixes,
			"uint256", typed.TotalWickets,
			"uint256", scaledFloat(typed.Economy),
			"string", typed.RunsOverUnder,
			"string", typed.FoursResult,
			"string", typed.SixesResult,
			"string", typed.WicketResult,
			"string", typed.MaidenResult,
			"uint256", typed.Timestamp,
		)
		return hash, "OVER", typed.ResultID, typed.MatchID, err
	case markets.BatterResult:
		hash, err := hashValues(
			"string", typed.ResultID,
			"string", typed.MatchID,
			"string", typed.BatsmanName,
			"uint256", typed.Runs,
			"uint256", typed.Fours,
			"uint256", typed.Sixes,
			"uint256", typed.BallsFaced,
			"uint256", scaledFloat(typed.StrikeRate),
			"string", typed.DismissalType,
			"string", typed.RunsOverUnder,
			"string", typed.FoursResult,
			"string", typed.SixesResult,
			"string", typed.SRResult,
			"uint256", typed.Timestamp,
		)
		return hash, "BATTER", typed.ResultID, typed.MatchID, err
	case markets.TeamUpdate:
		hash, err := hashValues(
			"string", typed.ResultID,
			"string", typed.MatchID,
			"uint256", typed.OverNumber,
			"uint256", typed.TotalRuns,
			"uint256", typed.TotalWickets,
			"uint256", typed.TotalFours,
			"uint256", typed.TotalSixes,
			"uint256", scaledFloat(typed.RunRate),
			"uint256", scaledFloat(float64(typed.ProjectedTotal)),
			"string", typed.TotalOverUnder,
			"string", typed.PowerplayResult,
			"string", typed.FirstTenResult,
			"uint256", typed.Timestamp,
		)
		return hash, "TEAM", typed.ResultID, typed.MatchID, err
	default:
		return nil, "", "", "", fmt.Errorf("unsupported payload type %T", payload)
	}
}

func hashValues(pairs ...interface{}) ([]byte, error) {
	if len(pairs)%2 != 0 {
		return nil, errors.New("hashValues requires type/value pairs")
	}

	arguments := make(abi.Arguments, 0, len(pairs)/2)
	values := make([]interface{}, 0, len(pairs)/2)
	for idx := 0; idx < len(pairs); idx += 2 {
		typeName, ok := pairs[idx].(string)
		if !ok {
			return nil, errors.New("invalid abi type")
		}
		abiType, err := abi.NewType(typeName, "", nil)
		if err != nil {
			return nil, fmt.Errorf("new abi type %s: %w", typeName, err)
		}
		arguments = append(arguments, abi.Argument{Type: abiType})
		values = append(values, normalizeABIValue(typeName, pairs[idx+1]))
	}

	packed, err := arguments.Pack(values...)
	if err != nil {
		return nil, fmt.Errorf("pack abi values: %w", err)
	}
	return crypto.Keccak256(packed), nil
}

func normalizeABIValue(typeName string, value interface{}) interface{} {
	switch typeName {
	case "uint256":
		switch typed := value.(type) {
		case int:
			return bigIntFromInt64(int64(typed))
		case int64:
			return bigIntFromInt64(typed)
		case uint64:
			return bigIntFromUint64(typed)
		case uint:
			return bigIntFromUint64(uint64(typed))
		default:
			return value
		}
	default:
		return value
	}
}

func bigIntFromInt64(value int64) *big.Int {
	return big.NewInt(value)
}

func bigIntFromUint64(value uint64) *big.Int {
	return new(big.Int).SetUint64(value)
}

func scaledFloat(value float64) int64 {
	return int64(math.Round(value * 100))
}
