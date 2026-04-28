package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"
	"time"

	"cricket-oracle/contracts"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/joho/godotenv"
)

type deploymentTarget struct {
	Name     string
	ABI      string
	Bytecode string
}

func main() {
	_ = godotenv.Load()

	rpcURL := strings.TrimSpace(os.Getenv("RPC_URL"))
	if rpcURL == "" {
		rpcURL = "https://sepolia-rollup.arbitrum.io/rpc"
	}

	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		log.Fatalf("connect rpc: %v", err)
	}
	defer client.Close()

	walletKeyHex := strings.TrimSpace(os.Getenv("ORACLE_WALLET_PRIVATE_KEY"))
	oracleKeyHex := strings.TrimSpace(os.Getenv("ORACLE_PRIVATE_KEY"))
	if walletKeyHex == "" || oracleKeyHex == "" {
		log.Fatal("ORACLE_PRIVATE_KEY and ORACLE_WALLET_PRIVATE_KEY are required")
	}

	walletKey, err := crypto.HexToECDSA(strings.TrimPrefix(walletKeyHex, "0x"))
	if err != nil {
		log.Fatalf("parse wallet key: %v", err)
	}
	oracleKey, err := crypto.HexToECDSA(strings.TrimPrefix(oracleKeyHex, "0x"))
	if err != nil {
		log.Fatalf("parse oracle key: %v", err)
	}

	walletAddress := crypto.PubkeyToAddress(walletKey.PublicKey)
	oracleAddress := crypto.PubkeyToAddress(oracleKey.PublicKey)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	balance, err := client.BalanceAt(ctx, walletAddress, nil)
	if err != nil {
		log.Fatalf("fetch wallet balance: %v", err)
	}
	minBalance := new(big.Int).Mul(big.NewInt(5), big.NewInt(1e16))
	if balance.Cmp(minBalance) < 0 {
		fmt.Printf("Warning: wallet balance is below 0.05 ETH (%s wei)\n", balance.String())
	}

	chainID := big.NewInt(421614)
	if rawChainID := strings.TrimSpace(os.Getenv("CHAIN_ID")); rawChainID != "" {
		if parsed, ok := new(big.Int).SetString(rawChainID, 10); ok {
			chainID = parsed
		}
	}

	targets := []deploymentTarget{
		{Name: "BallOracle", ABI: contracts.BallOracleABI, Bytecode: contracts.BallOracleBytecode},
		{Name: "OverOracle", ABI: contracts.OverOracleABI, Bytecode: contracts.OverOracleBytecode},
		{Name: "BatterOracle", ABI: contracts.BatterOracleABI, Bytecode: contracts.BatterOracleBytecode},
		{Name: "TeamOracle", ABI: contracts.TeamOracleABI, Bytecode: contracts.TeamOracleBytecode},
	}

	addresses := make(map[string]common.Address, len(targets))
	for _, target := range targets {
		address, err := deployContract(client, chainID, walletKey, walletAddress, oracleAddress, target)
		if err != nil {
			log.Fatalf("deploy %s: %v", target.Name, err)
		}
		addresses[target.Name] = address
		fmt.Printf("Deploying %s...   ok %s (https://sepolia.arbiscan.io/address/%s)\n", target.Name, address.Hex(), address.Hex())
	}

	fmt.Println()
	fmt.Println("Add to your .env:")
	fmt.Printf("BALL_CONTRACT_ADDRESS=%s\n", addresses["BallOracle"].Hex())
	fmt.Printf("OVER_CONTRACT_ADDRESS=%s\n", addresses["OverOracle"].Hex())
	fmt.Printf("BATTER_CONTRACT_ADDRESS=%s\n", addresses["BatterOracle"].Hex())
	fmt.Printf("TEAM_CONTRACT_ADDRESS=%s\n", addresses["TeamOracle"].Hex())
}

func deployContract(client *ethclient.Client, chainID *big.Int, walletKey *ecdsa.PrivateKey, walletAddress, oracleAddress common.Address, target deploymentTarget) (common.Address, error) {
	parsedABI, err := abi.JSON(strings.NewReader(target.ABI))
	if err != nil {
		return common.Address{}, fmt.Errorf("parse abi: %w", err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(walletKey, chainID)
	if err != nil {
		return common.Address{}, fmt.Errorf("create transactor: %w", err)
	}
	auth.From = walletAddress
	auth.Context = context.Background()

	address, tx, _, err := bind.DeployContract(auth, parsedABI, common.FromHex(target.Bytecode), client, walletAddress, oracleAddress)
	if err != nil {
		return common.Address{}, fmt.Errorf("deploy contract: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	receipt, err := bind.WaitMined(ctx, client, tx)
	if err != nil {
		return common.Address{}, fmt.Errorf("wait mined: %w", err)
	}
	if receipt.Status != types.ReceiptStatusSuccessful {
		return common.Address{}, fmt.Errorf("deployment reverted")
	}
	return address, nil
}
