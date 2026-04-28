const shortHash = (tx) => {
  if (tx.txHash) {
    return `${tx.txHash.slice(0, 8)}...${tx.txHash.slice(-6)}`;
  }
  if (tx.resultID) {
    return tx.resultID;
  }
  return "submission failed";
};

export default function TransactionFeed({ transactions }) {
  return (
    <section className="rounded-lg border border-white/10 bg-panel/80 p-4 shadow-panel">
      <div className="mb-4 flex items-center justify-between">
        <div>
          <div className="text-xs uppercase tracking-[0.16em] text-slate-400">Transaction Feed</div>
          <h2 className="mt-1 text-xl font-semibold text-ink">Settlement Stream</h2>
        </div>
        <div className="font-mono text-sm text-slate-400">{transactions.length} recent</div>
      </div>

      <div className="space-y-3">
        {transactions.length === 0 ? (
          <div className="rounded-lg border border-dashed border-white/10 px-4 py-8 text-center text-sm text-slate-500">
            Waiting for chain events
          </div>
        ) : (
          transactions.map((tx) => (
            <div
              key={tx.resultKey || tx.txHash || `${tx.status}-${tx.timestamp}`}
              className="flex items-center justify-between gap-3 rounded-lg border border-white/6 bg-slate-950/45 px-3 py-2"
            >
              <div>
                <div className="font-mono text-sm text-ink">{shortHash(tx)}</div>
                {tx.txHash ? (
                  <a
                    href={`https://sepolia.etherscan.io/tx/${tx.txHash}`}
                    target="_blank"
                    rel="noreferrer"
                    className="text-xs text-accent hover:text-teal-200"
                  >
                    View on Etherscan
                  </a>
                ) : (
                  <div className="text-xs text-slate-500">{tx.error || "Awaiting submission"}</div>
                )}
              </div>
              <div className="text-right">
                <div
                  className={`text-xs font-semibold uppercase tracking-[0.16em] ${
                    tx.status === "CONFIRMED"
                      ? "text-emerald-300"
                      : tx.status === "FAILED"
                        ? "text-rose-300"
                        : "text-amber-300"
                  }`}
                >
                  {tx.status}
                </div>
                <div className="mt-1 font-mono text-sm text-slate-300">
                  {typeof tx.latencyMs === "number" ? `${tx.latencyMs}ms` : "--"}
                </div>
              </div>
            </div>
          ))
        )}
      </div>
    </section>
  );
}
