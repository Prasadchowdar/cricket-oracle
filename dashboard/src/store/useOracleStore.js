import { create } from "zustand";

const MAX_BALL_HISTORY = 30;
const MAX_TRANSACTIONS = 20;
const MAX_LATENCY = 20;

const emptyState = {
  connected: false,
  matchState: null,
  lastBall: null,
  lastBallResult: null,
  lastOverResult: null,
  lastBatterResult: null,
  lastTeamUpdate: null,
  ballHistory: [],
  overHistory: [],
  transactions: [],
  latencyHistory: [],
  wagonWheelShots: []
};

const hashSeed = (value) =>
  [...value].reduce((acc, char, index) => acc + char.charCodeAt(0) * (index + 3), 0);

const seededUnit = (seed, offset = 0) => {
  const raw = Math.sin(seed * 12.9898 + offset * 78.233) * 43758.5453;
  return raw - Math.floor(raw);
};

const makeShot = (event) => {
  const ball = event.match_state?.last_ball;
  const result = event.ball_result;
  if (!ball || !result) {
    return null;
  }

  const seed = hashSeed(`${ball.match_id}-${ball.over_number}-${ball.ball_number}-${ball.runs_scored}`);
  const spread = seededUnit(seed, 1);
  const sector = seededUnit(seed, 2);
  const angle = (sector * 130 + 25) * (Math.PI / 180);

  if (result.is_wicket) {
    return {
      id: result.result_id,
      x: 0,
      y: 0,
      color: "#f87171",
      outcome: "WICKET"
    };
  }

  let radius = 22;
  let color = "#cbd5f5";
  if (result.is_dot) {
    radius = 16;
    color = "#64748b";
  } else if (result.is_four) {
    radius = 94;
    color = "#34d399";
  } else if (result.is_six) {
    radius = 112;
    color = "#f6c760";
  } else {
    radius = 42 + result.runs_scored * 10;
  }

  const x = Math.cos(angle) * radius * (spread > 0.5 ? 1 : -1);
  const y = -Math.abs(Math.sin(angle) * radius);

  return {
    id: result.result_id,
    x,
    y,
    color,
    outcome: result.boundary
  };
};

const trimHead = (items, max) => items.slice(0, max);

const eventResultKey = (event) =>
  event.result_type && event.result_id ? `${event.result_type}:${event.result_id}` : "";

const upsertTransaction = (transactions, nextTx) => {
  const existing = transactions.find((entry) =>
    nextTx.resultKey
      ? entry.resultKey === nextTx.resultKey
      : entry.txHash && entry.txHash === nextTx.txHash
  );
  if (!existing) {
    return trimHead([nextTx, ...transactions], MAX_TRANSACTIONS);
  }

  return trimHead(
    transactions.map((entry) =>
      (nextTx.resultKey
        ? entry.resultKey === nextTx.resultKey
        : entry.txHash === nextTx.txHash)
        ? { ...entry, ...nextTx }
        : entry
    ),
    MAX_TRANSACTIONS
  );
};

export const useOracleStore = create((set) => ({
  ...emptyState,
  setConnected: (connected) => set({ connected }),
  reset: () => set({ ...emptyState }),
  handleWebSocketEvent: (event) =>
    set((state) => {
      const next = {};

      if (event.match_state) {
        next.matchState = event.match_state;
        next.lastBall = event.match_state.last_ball ?? state.lastBall;
      }

      switch (event.type) {
        case "MATCH_START":
        case "INNINGS_START":
          return {
            ...state,
            matchState: event.match_state ?? state.matchState,
            lastBall: event.match_state?.last_ball ?? null,
            lastBallResult: null,
            lastOverResult: null,
            lastBatterResult: null,
            lastTeamUpdate: null,
            ballHistory: [],
            overHistory: [],
            transactions: [],
            latencyHistory: [],
            wagonWheelShots: []
          };
        case "BALL_DELIVERED": {
          const ballResult = event.ball_result ?? null;
          const shot = makeShot(event);
          return {
            ...state,
            ...next,
            lastBallResult: ballResult,
            ballHistory: trimHead(
              ballResult ? [ballResult, ...state.ballHistory] : state.ballHistory,
              MAX_BALL_HISTORY
            ),
            wagonWheelShots: shot ? [...state.wagonWheelShots, shot] : state.wagonWheelShots
          };
        }
        case "OVER_COMPLETE":
          return {
            ...state,
            ...next,
            lastOverResult: event.over_result ?? state.lastOverResult,
            overHistory: event.over_result
              ? [...state.overHistory, event.over_result]
              : state.overHistory
          };
        case "BATTER_DISMISSED":
          return {
            ...state,
            ...next,
            lastBatterResult: event.batter_result ?? state.lastBatterResult
          };
        case "TEAM_UPDATE":
          return {
            ...state,
            ...next,
            lastTeamUpdate: event.team_update ?? state.lastTeamUpdate
          };
        case "TX_SUBMITTED":
        case "TX_CONFIRMED":
        case "TX_FAILED": {
          const resultKey = eventResultKey(event);
          const txEntry = {
            resultKey,
            resultType: event.result_type || "",
            resultID: event.result_id || "",
            txHash: event.tx_hash || "",
            blockNumber: event.block_number ?? null,
            latencyMs: event.tx_latency_ms ?? null,
            status:
              event.type === "TX_SUBMITTED"
                ? "PENDING"
                : event.type === "TX_CONFIRMED"
                  ? "CONFIRMED"
                  : "FAILED",
            error: event.error ?? "",
            timestamp: event.timestamp
          };
          return {
            ...state,
            transactions: upsertTransaction(state.transactions, txEntry),
            latencyHistory:
              typeof event.tx_latency_ms === "number"
                ? trimHead(
                    [
                      {
                        name: `${state.latencyHistory.length + 1}`,
                        latency: event.tx_latency_ms
                      },
                      ...state.latencyHistory
                    ],
                    MAX_LATENCY
                  )
                : state.latencyHistory
          };
        }
        default:
          return {
            ...state,
            ...next
          };
      }
    })
}));
