package chain

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"
	"log"
	"math"
	"math/big"
	"os"
	"strings"
	"sync"
	"time"

	"cricket-oracle/contracts"
	"cricket-oracle/internal/markets"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

const (
	defaultGasLimit = 500000
	gasBuffer       = 1.20
)

type TxResult struct {
	TxHash      string `json:"tx_hash"`
	BlockNumber uint64 `json:"block_number"`
	GasUsed     uint64 `json:"gas_used"`
	LatencyMs   int64  `json:"latency_ms"`
	Success     bool   `json:"success"`
	Error       string `json:"error,omitempty"`
	ResultType  string `json:"result_type"`
	ResultID    string `json:"result_id"`
}

type ContractAddresses struct {
	Ball   common.Address
	Over   common.Address
	Batter common.Address
	Team   common.Address
}

type PublishCallbacks struct {
	OnSubmitted func(result TxResult)
	OnConfirmed func(result TxResult)
	OnFailed    func(result TxResult, err error)
}

type contractHandle struct {
	name    string
	address common.Address
	abi     abi.ABI
	bound   *bind.BoundContract
}

type Publisher struct {
	client         *ethclient.Client
	rpcURL         string
	chainID        *big.Int
	walletKey      *ecdsa.PrivateKey
	walletAddress  common.Address
	oracleAddress  common.Address
	addresses      ContractAddresses
	ballContract   *contractHandle
	overContract   *contractHandle
	batterContract *contractHandle
	teamContract   *contractHandle
	sendMu         sync.Mutex
	nextNonce      uint64
	hasNextNonce   bool
}

func NewPublisherFromEnv(oracleAddress common.Address) (*Publisher, error) {
	rpcURL := strings.TrimSpace(os.Getenv("RPC_URL"))
	if rpcURL == "" {
		rpcURL = "https://sepolia-rollup.arbitrum.io/rpc"
	}

	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("connect rpc: %w", err)
	}

	chainID := big.NewInt(421614)
	if rawChainID := strings.TrimSpace(os.Getenv("CHAIN_ID")); rawChainID != "" {
		if parsed, ok := new(big.Int).SetString(rawChainID, 10); ok {
			chainID = parsed
		}
	}

	walletKeyHex := strings.TrimSpace(os.Getenv("ORACLE_WALLET_PRIVATE_KEY"))
	if walletKeyHex == "" {
		return nil, fmt.Errorf("ORACLE_WALLET_PRIVATE_KEY not configured")
	}

	walletKey, err := crypto.HexToECDSA(strings.TrimPrefix(walletKeyHex, "0x"))
	if err != nil {
		return nil, fmt.Errorf("parse wallet key: %w", err)
	}
	walletAddress := crypto.PubkeyToAddress(walletKey.PublicKey)

	addresses := ContractAddresses{
		Ball:   parseAddress(os.Getenv("BALL_CONTRACT_ADDRESS")),
		Over:   parseAddress(os.Getenv("OVER_CONTRACT_ADDRESS")),
		Batter: parseAddress(os.Getenv("BATTER_CONTRACT_ADDRESS")),
		Team:   parseAddress(os.Getenv("TEAM_CONTRACT_ADDRESS")),
	}

	publisher := &Publisher{
		client:        client,
		rpcURL:        rpcURL,
		chainID:       chainID,
		walletKey:     walletKey,
		walletAddress: walletAddress,
		oracleAddress: oracleAddress,
		addresses:     addresses,
	}

	if !isZeroAddress(addresses.Ball) {
		if publisher.ballContract, err = newContractHandle("BallOracle", addresses.Ball, contracts.BallOracleABI, client); err != nil {
			return nil, err
		}
	}
	if !isZeroAddress(addresses.Over) {
		if publisher.overContract, err = newContractHandle("OverOracle", addresses.Over, contracts.OverOracleABI, client); err != nil {
			return nil, err
		}
	}
	if !isZeroAddress(addresses.Batter) {
		if publisher.batterContract, err = newContractHandle("BatterOracle", addresses.Batter, contracts.BatterOracleABI, client); err != nil {
			return nil, err
		}
	}
	if !isZeroAddress(addresses.Team) {
		if publisher.teamContract, err = newContractHandle("TeamOracle", addresses.Team, contracts.TeamOracleABI, client); err != nil {
			return nil, err
		}
	}

	if err := publisher.validateContracts(); err != nil {
		return nil, err
	}

	return publisher, nil
}

func (p *Publisher) PublishBallResult(result markets.BallResult, sig string) (TxResult, error) {
	return p.publishBallResult(result, sig, PublishCallbacks{})
}

func (p *Publisher) PublishOverResult(result markets.OverResult, sig string) (TxResult, error) {
	return p.publishOverResult(result, sig, PublishCallbacks{})
}

func (p *Publisher) PublishBatterResult(result markets.BatterResult, sig string) (TxResult, error) {
	return p.publishBatterResult(result, sig, PublishCallbacks{})
}

func (p *Publisher) PublishTeamUpdate(update markets.TeamUpdate, sig string) (TxResult, error) {
	return p.publishTeamUpdate(update, sig, PublishCallbacks{})
}

func (p *Publisher) PublishBallResultAsync(result markets.BallResult, sig string, callbacks PublishCallbacks) {
	go p.publishBallResult(result, sig, callbacks)
}

func (p *Publisher) PublishOverResultAsync(result markets.OverResult, sig string, callbacks PublishCallbacks) {
	go p.publishOverResult(result, sig, callbacks)
}

func (p *Publisher) PublishBatterResultAsync(result markets.BatterResult, sig string, callbacks PublishCallbacks) {
	go p.publishBatterResult(result, sig, callbacks)
}

func (p *Publisher) PublishTeamUpdateAsync(update markets.TeamUpdate, sig string, callbacks PublishCallbacks) {
	go p.publishTeamUpdate(update, sig, callbacks)
}

func (p *Publisher) WalletAddress() common.Address {
	return p.walletAddress
}

func (p *Publisher) OracleAddress() common.Address {
	return p.oracleAddress
}

func (p *Publisher) Addresses() ContractAddresses {
	return p.addresses
}

func (p *Publisher) Close() {
	if p != nil && p.client != nil {
		p.client.Close()
	}
}

func (p *Publisher) publishBallResult(result markets.BallResult, sig string, callbacks PublishCallbacks) (TxResult, error) {
	if p.ballContract == nil {
		return p.failResult("BALL", result.ResultID, "ball contract address not configured", callbacks)
	}
	args := []interface{}{
		result.ResultID,
		result.MatchID,
		big.NewInt(int64(result.OverNumber)),
		big.NewInt(int64(result.BallNumber)),
		big.NewInt(int64(result.RunsScored)),
		result.IsWicket,
		result.IsFour,
		result.IsSix,
		result.IsDot,
		result.DotOrRun,
		result.BoundaryResult,
		result.WicketResult,
		big.NewInt(result.Timestamp),
		mustDecodeSignature(sig),
	}
	return p.publish("BALL", result.ResultID, p.ballContract, "submitBallResult", args, callbacks)
}

func (p *Publisher) publishOverResult(result markets.OverResult, sig string, callbacks PublishCallbacks) (TxResult, error) {
	if p.overContract == nil {
		return p.failResult("OVER", result.ResultID, "over contract address not configured", callbacks)
	}
	args := []interface{}{
		result.ResultID,
		result.MatchID,
		big.NewInt(int64(result.OverNumber)),
		big.NewInt(int64(result.TotalRuns)),
		big.NewInt(int64(result.TotalFours)),
		big.NewInt(int64(result.TotalSixes)),
		big.NewInt(int64(result.TotalWickets)),
		scaleInt(result.Economy),
		result.RunsOverUnder,
		result.FoursResult,
		result.SixesResult,
		result.WicketResult,
		result.MaidenResult,
		big.NewInt(result.Timestamp),
		mustDecodeSignature(sig),
	}
	return p.publish("OVER", result.ResultID, p.overContract, "submitOverResult", args, callbacks)
}

func (p *Publisher) publishBatterResult(result markets.BatterResult, sig string, callbacks PublishCallbacks) (TxResult, error) {
	if p.batterContract == nil {
		return p.failResult("BATTER", result.ResultID, "batter contract address not configured", callbacks)
	}
	args := []interface{}{
		result.ResultID,
		result.MatchID,
		result.BatsmanName,
		big.NewInt(int64(result.Runs)),
		big.NewInt(int64(result.Fours)),
		big.NewInt(int64(result.Sixes)),
		big.NewInt(int64(result.BallsFaced)),
		scaleInt(result.StrikeRate),
		result.DismissalType,
		result.RunsOverUnder,
		result.FoursResult,
		result.SixesResult,
		result.SRResult,
		big.NewInt(result.Timestamp),
		mustDecodeSignature(sig),
	}
	return p.publish("BATTER", result.ResultID, p.batterContract, "submitBatterResult", args, callbacks)
}

func (p *Publisher) publishTeamUpdate(result markets.TeamUpdate, sig string, callbacks PublishCallbacks) (TxResult, error) {
	if p.teamContract == nil {
		return p.failResult("TEAM", result.ResultID, "team contract address not configured", callbacks)
	}
	args := []interface{}{
		result.ResultID,
		result.MatchID,
		big.NewInt(int64(result.OverNumber)),
		big.NewInt(int64(result.TotalRuns)),
		big.NewInt(int64(result.TotalWickets)),
		big.NewInt(int64(result.TotalFours)),
		big.NewInt(int64(result.TotalSixes)),
		scaleInt(result.RunRate),
		scaleInt(float64(result.ProjectedTotal)),
		result.TotalOverUnder,
		result.PowerplayResult,
		result.FirstTenResult,
		big.NewInt(result.Timestamp),
		mustDecodeSignature(sig),
	}
	return p.publish("TEAM", result.ResultID, p.teamContract, "submitTeamUpdate", args, callbacks)
}

func (p *Publisher) publish(resultType, resultID string, contract *contractHandle, method string, args []interface{}, callbacks PublishCallbacks) (TxResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	start := time.Now()
	var tx *types.Transaction

	for attempt := 1; attempt <= 2; attempt++ {
		p.sendMu.Lock()
		auth, err := p.newTransactorLocked(ctx, resultType, resultID, contract, method, args)
		if err != nil {
			p.sendMu.Unlock()
			return p.failResult(resultType, resultID, err.Error(), callbacks)
		}

		tx, err = contract.bound.Transact(auth, method, args...)
		if err == nil {
			p.nextNonce = auth.Nonce.Uint64() + 1
			p.hasNextNonce = true
			p.sendMu.Unlock()
			break
		}

		p.resetNonceLocked()
		p.sendMu.Unlock()
		log.Printf("[%s %s] submit transaction to %s failed on attempt %d: %v", resultType, resultID, contract.address.Hex(), attempt, err)
		if attempt < 2 && isRetryableNonceError(err) {
			log.Printf("[%s %s] refreshing nonce and retrying submission", resultType, resultID)
			continue
		}
		return p.failResult(resultType, resultID, err.Error(), callbacks)
	}

	log.Printf("[%s %s] submitted tx %s to %s", resultType, resultID, tx.Hash().Hex(), contract.address.Hex())

	if callbacks.OnSubmitted != nil {
		callbacks.OnSubmitted(TxResult{
			TxHash:     tx.Hash().Hex(),
			Success:    true,
			ResultType: resultType,
			ResultID:   resultID,
		})
	}

	receipt, err := bind.WaitMined(ctx, p.client, tx)
	if err != nil {
		log.Printf("[%s %s] wait mined failed for tx %s: %v", resultType, resultID, tx.Hash().Hex(), err)
		return p.failResultWithHash(resultType, resultID, tx.Hash().Hex(), err.Error(), callbacks)
	}

	result := TxResult{
		TxHash:      tx.Hash().Hex(),
		BlockNumber: receipt.BlockNumber.Uint64(),
		GasUsed:     receipt.GasUsed,
		LatencyMs:   time.Since(start).Milliseconds(),
		Success:     receipt.Status == types.ReceiptStatusSuccessful,
		ResultType:  resultType,
		ResultID:    resultID,
	}
	if !result.Success {
		result.Error = "transaction reverted"
		log.Printf("[%s %s] tx %s reverted in block %d", resultType, resultID, result.TxHash, result.BlockNumber)
		if callbacks.OnFailed != nil {
			callbacks.OnFailed(result, fmt.Errorf(result.Error))
		}
		return result, fmt.Errorf(result.Error)
	}

	if callbacks.OnConfirmed != nil {
		callbacks.OnConfirmed(result)
	}
	return result, nil
}

func (p *Publisher) newTransactorLocked(
	ctx context.Context,
	resultType string,
	resultID string,
	contract *contractHandle,
	method string,
	args []interface{},
) (*bind.TransactOpts, error) {
	auth, err := bind.NewKeyedTransactorWithChainID(p.walletKey, p.chainID)
	if err != nil {
		return nil, fmt.Errorf("create transactor: %w", err)
	}
	auth.Context = ctx
	auth.From = p.walletAddress

	nonce, err := p.nextNonceLocked(ctx, resultType, resultID)
	if err != nil {
		return nil, err
	}
	auth.Nonce = new(big.Int).SetUint64(nonce)

	if tipCap, tipErr := p.client.SuggestGasTipCap(ctx); tipErr == nil {
		header, headerErr := p.client.HeaderByNumber(ctx, nil)
		if headerErr != nil {
			log.Printf("[%s %s] header RPC failed while building EIP-1559 tx: %v", resultType, resultID, headerErr)
		} else if header.BaseFee != nil {
			bufferedTip := applyGasBuffer(tipCap)
			auth.GasTipCap = bufferedTip
			auth.GasFeeCap = new(big.Int).Add(new(big.Int).Mul(header.BaseFee, big.NewInt(2)), bufferedTip)
		} else {
			log.Printf("[%s %s] header RPC returned nil base fee, falling back to legacy gas pricing", resultType, resultID)
		}
	} else {
		log.Printf("[%s %s] suggest gas tip cap RPC failed: %v", resultType, resultID, tipErr)
	}

	if auth.GasFeeCap == nil || auth.GasTipCap == nil {
		gasPrice, gasPriceErr := p.client.SuggestGasPrice(ctx)
		if gasPriceErr != nil {
			log.Printf("[%s %s] suggest gas price RPC failed: %v", resultType, resultID, gasPriceErr)
			return nil, fmt.Errorf("suggest gas price: %w", gasPriceErr)
		}
		auth.GasPrice = applyGasBuffer(gasPrice)
	}

	gasLimit, gasErr := p.estimateGasLimit(ctx, resultType, resultID, contract, method, args, auth)
	if gasErr != nil {
		log.Printf("[%s %s] estimate gas RPC failed, falling back to static gas limit %d: %v", resultType, resultID, defaultGasLimit, gasErr)
		auth.GasLimit = defaultGasLimit
	} else {
		auth.GasLimit = gasLimit
	}

	log.Printf(
		"[%s %s] prepared tx nonce=%d gas_limit=%d gas_tip_cap=%s gas_fee_cap=%s gas_price=%s",
		resultType,
		resultID,
		auth.Nonce.Uint64(),
		auth.GasLimit,
		bigHex(auth.GasTipCap),
		bigHex(auth.GasFeeCap),
		bigHex(auth.GasPrice),
	)

	return auth, nil
}

func (p *Publisher) nextNonceLocked(ctx context.Context, resultType, resultID string) (uint64, error) {
	nonce, err := p.client.PendingNonceAt(ctx, p.walletAddress)
	if err != nil {
		log.Printf("[%s %s] pending nonce RPC failed for wallet %s: %v", resultType, resultID, p.walletAddress.Hex(), err)
		if p.hasNextNonce {
			log.Printf("[%s %s] falling back to cached nonce %d", resultType, resultID, p.nextNonce)
			return p.nextNonce, nil
		}
		return 0, fmt.Errorf("fetch nonce: %w", err)
	}

	if !p.hasNextNonce || nonce > p.nextNonce {
		p.nextNonce = nonce
		p.hasNextNonce = true
	}
	return p.nextNonce, nil
}

func (p *Publisher) resetNonceLocked() {
	p.nextNonce = 0
	p.hasNextNonce = false
}

func (p *Publisher) estimateGasLimit(
	ctx context.Context,
	resultType string,
	resultID string,
	contract *contractHandle,
	method string,
	args []interface{},
	auth *bind.TransactOpts,
) (uint64, error) {
	input, err := contract.abi.Pack(method, args...)
	if err != nil {
		return 0, fmt.Errorf("pack tx data: %w", err)
	}

	callMsg := ethereum.CallMsg{
		From:      p.walletAddress,
		To:        &contract.address,
		Data:      input,
		GasTipCap: auth.GasTipCap,
		GasFeeCap: auth.GasFeeCap,
		GasPrice:  auth.GasPrice,
	}

	estimatedGas, err := p.client.EstimateGas(ctx, callMsg)
	if err != nil {
		return 0, err
	}

	buffered := uint64(math.Ceil(float64(estimatedGas) * gasBuffer))
	if buffered < defaultGasLimit {
		buffered = defaultGasLimit
	}
	log.Printf("[%s %s] estimated gas=%d buffered_limit=%d contract=%s", resultType, resultID, estimatedGas, buffered, contract.name)
	return buffered, nil
}

func (p *Publisher) validateContracts() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	for _, contract := range []*contractHandle{p.ballContract, p.overContract, p.batterContract, p.teamContract} {
		if contract == nil {
			continue
		}

		authorizedWallet, err := p.readAddressGetter(ctx, contract, "walletAddress")
		if err != nil {
			return fmt.Errorf("read %s walletAddress: %w", contract.name, err)
		}
		if authorizedWallet != p.walletAddress {
			return fmt.Errorf("%s wallet mismatch: contract=%s env=%s", contract.name, authorizedWallet.Hex(), p.walletAddress.Hex())
		}

		authorizedOracle, err := p.readAddressGetter(ctx, contract, "oracleAddress")
		if err != nil {
			return fmt.Errorf("read %s oracleAddress: %w", contract.name, err)
		}
		if authorizedOracle != p.oracleAddress {
			return fmt.Errorf("%s oracle mismatch: contract=%s env=%s", contract.name, authorizedOracle.Hex(), p.oracleAddress.Hex())
		}
	}

	return nil
}

func (p *Publisher) failResult(resultType, resultID, message string, callbacks PublishCallbacks) (TxResult, error) {
	return p.failResultWithHash(resultType, resultID, "", message, callbacks)
}

func (p *Publisher) failResultWithHash(resultType, resultID, txHash, message string, callbacks PublishCallbacks) (TxResult, error) {
	result := TxResult{
		TxHash:     txHash,
		Success:    false,
		Error:      message,
		ResultType: resultType,
		ResultID:   resultID,
	}
	err := fmt.Errorf(message)
	if callbacks.OnFailed != nil {
		callbacks.OnFailed(result, err)
	}
	return result, err
}

func newContractHandle(name string, address common.Address, abiJSON string, backend bind.ContractBackend) (*contractHandle, error) {
	parsedABI, err := abi.JSON(strings.NewReader(abiJSON))
	if err != nil {
		return nil, fmt.Errorf("parse contract abi: %w", err)
	}
	return &contractHandle{
		name:    name,
		address: address,
		abi:     parsedABI,
		bound:   bind.NewBoundContract(address, parsedABI, backend, backend, backend),
	}, nil
}

func parseAddress(raw string) common.Address {
	value := strings.TrimSpace(raw)
	if value == "" {
		return common.Address{}
	}
	return common.HexToAddress(value)
}

func isZeroAddress(address common.Address) bool {
	return address == (common.Address{})
}

func mustDecodeSignature(sig string) []byte {
	decoded, err := hex.DecodeString(strings.TrimPrefix(sig, "0x"))
	if err != nil {
		return []byte{}
	}
	return decoded
}

func scaleInt(value float64) *big.Int {
	return big.NewInt(int64(math.Round(value * 100)))
}

func applyGasBuffer(value *big.Int) *big.Int {
	result := new(big.Int).Mul(value, big.NewInt(int64(gasBuffer*100)))
	result = result.Div(result, big.NewInt(100))
	if result.Sign() == 0 {
		return new(big.Int).Set(value)
	}
	return result
}

func bigHex(value *big.Int) string {
	if value == nil {
		return "nil"
	}
	return value.String()
}

func isRetryableNonceError(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "nonce too low") ||
		strings.Contains(message, "nonce too high") ||
		strings.Contains(message, "replacement transaction underpriced")
}

func (p *Publisher) readAddressGetter(ctx context.Context, contract *contractHandle, getter string) (common.Address, error) {
	input, err := contract.abi.Pack(getter)
	if err != nil {
		return common.Address{}, fmt.Errorf("pack %s: %w", getter, err)
	}

	output, err := p.client.CallContract(ctx, ethereum.CallMsg{
		To:   &contract.address,
		Data: input,
	}, nil)
	if err != nil {
		return common.Address{}, err
	}

	values, err := contract.abi.Unpack(getter, output)
	if err != nil {
		return common.Address{}, fmt.Errorf("unpack %s: %w", getter, err)
	}
	if len(values) != 1 {
		return common.Address{}, fmt.Errorf("unexpected %s return arity %d", getter, len(values))
	}

	address, ok := values[0].(common.Address)
	if !ok {
		return common.Address{}, fmt.Errorf("unexpected %s return type %T", getter, values[0])
	}
	return address, nil
}
