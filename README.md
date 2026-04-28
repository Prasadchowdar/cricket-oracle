# Cricket Oracle

Production-grade cricket oracle node that simulates live T20 ball-by-ball data, resolves four betting market categories, signs every result with secp256k1, publishes to Ethereum Sepolia, broadcasts live updates over WebSocket, and renders a real-time trading-style dashboard.

## Stack

- Go 1.21+ for the oracle service, signing engine, publisher, CLI tools, and audit logger
- Solidity 0.8.19 for four independent oracle settlement contracts
- React 18 + Vite + Tailwind CSS + Zustand + Recharts for the dashboard
- Ethereum Sepolia RPC: `https://ethereum-sepolia-rpc.publicnode.com`

## Architecture

- `internal/simulator`: generates one `BallDelivery` every 30 seconds with powerplay and death-over modifiers
- `internal/state`: maintains the live innings snapshot and dismissed-batter state
- `internal/markets`: resolves ball, over, batter, and team market results
- `internal/signing`: hashes each result with Solidity-compatible ABI encoding and signs with `ORACLE_PRIVATE_KEY`
- `contracts`: four dual-key contracts that verify both `msg.sender == walletAddress` and `ecrecover(hash, sig) == oracleAddress`
- `internal/chain`: publishes signed results with `ORACLE_WALLET_PRIVATE_KEY`
- `internal/websocket`: serves `ws://localhost:8080/ws` and `GET /health`
- `internal/logger`: appends confirmed settlements to `audit.log`
- `dashboard`: live dark-mode operator UI with scorecard, wagon wheel, market panels, transaction feed, and latency chart

## Environment

Copy `.env.example` to `.env` and fill in:

- `ORACLE_PRIVATE_KEY`: signing key, used only for off-chain result signatures
- `ORACLE_WALLET_PRIVATE_KEY`: funded wallet key that sends settlement transactions
- contract addresses after deployment
- optional `MATCH_ID_PREFIX` if you want a custom unique match id namespace across restarts

## Commands

- `make setup`: download Go and dashboard dependencies
- `make keys`: print a fresh signing key and funded wallet key pair
- `make deploy`: deploy all four contracts to Ethereum Sepolia
- `make run`: start the oracle node, WebSocket server, and market settlement loop
- `make dashboard`: start the dashboard dev server
- `make build-go`: compile the oracle binary
- `make build-dashboard`: produce the dashboard production bundle

## Runtime Notes

- Internal over numbering is zero-based and the dashboard displays `over_number + 1`
- On-chain float values use `x100` fixed-point encoding
- If contract addresses are unset, the oracle still runs, signs, simulates, broadcasts, and emits `TX_FAILED` events instead of settling on-chain

## Deployment Stop Point

The codebase is complete and buildable without live keys. To complete testnet deployment:

1. Run `make keys`
2. Fund the wallet with Ethereum Sepolia ETH
3. Run `make deploy`
4. Add deployed addresses to `.env`
5. Run `make run`
6. Start the UI with `make dashboard`
