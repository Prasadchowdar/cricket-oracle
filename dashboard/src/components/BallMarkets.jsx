export default function BallMarkets({ result }) {
  return (
    <MarketPanel title="This Ball Markets">
      <MarketRow label="Dot / Run" value={result?.dot_or_run ?? "-"} />
      <MarketRow label="Boundary" value={result?.boundary ?? "-"} />
      <MarketRow label="Wicket" value={result?.wicket ?? "-"} />
    </MarketPanel>
  );
}

export function MarketPanel({ title, children }) {
  return (
    <section className="rounded-lg border border-white/10 bg-panel/80 p-4 shadow-panel">
      <div className="mb-3 text-xs uppercase tracking-[0.16em] text-slate-400">{title}</div>
      <div className="space-y-3">{children}</div>
    </section>
  );
}

export function MarketRow({ label, value, muted = false }) {
  return (
    <div className="flex items-center justify-between gap-3 rounded-lg border border-white/6 bg-slate-950/45 px-3 py-2">
      <span className="text-sm text-slate-300">{label}</span>
      <span className={`font-mono text-sm ${muted ? "text-slate-500" : "text-ink"}`}>{value}</span>
    </div>
  );
}
