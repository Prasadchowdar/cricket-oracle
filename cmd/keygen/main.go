package main

import (
	"encoding/hex"
	"fmt"
	"log"

	"github.com/ethereum/go-ethereum/crypto"
)

func main() {
	oracleKey, err := crypto.GenerateKey()
	if err != nil {
		log.Fatal(err)
	}
	walletKey, err := crypto.GenerateKey()
	if err != nil {
		log.Fatal(err)
	}

	oracleAddress := crypto.PubkeyToAddress(oracleKey.PublicKey)
	walletAddress := crypto.PubkeyToAddress(walletKey.PublicKey)

	fmt.Println("==============================")
	fmt.Println("CRICKET ORACLE NODE - KEYS")
	fmt.Println("==============================")
	fmt.Println("Copy the following into your .env file:")
	fmt.Println()
	fmt.Printf("ORACLE_PRIVATE_KEY=0x%s\n", hex.EncodeToString(crypto.FromECDSA(oracleKey)))
	fmt.Printf("# Oracle address: %s\n", oracleAddress.Hex())
	fmt.Println()
	fmt.Printf("ORACLE_WALLET_PRIVATE_KEY=0x%s\n", hex.EncodeToString(crypto.FromECDSA(walletKey)))
	fmt.Printf("# Wallet address (fund with testnet ETH): %s\n", walletAddress.Hex())
	fmt.Println()
	fmt.Println("Fund wallet at: https://www.alchemy.com/faucets/arbitrum-sepolia")
	fmt.Println("Minimum needed: 0.1 Arbitrum Sepolia ETH")
	fmt.Println("==============================")
}
