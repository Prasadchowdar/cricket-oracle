const overLabel = (matchState) => {
  if (!matchState) {
    return "Over 1.0";
  }
  return `Over ${matchState.over_number + 1}.${matchState.ball_number}`;
};

const strikeRate = (matchState) => {
  if (!matchState?.batsman_balls) {
    return "0.00";
  }
  return ((matchState.batsman_runs / matchState.batsman_balls) * 100).toFixed(2);
};

export default function Scorecard({ connected, matchState }) {
  return (
    <section className="rounded-lg border border-white/10 bg-panel/80 px-5 py-4 shadow-panel backdrop-blur">
      <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
        <div className="space-y-2">
          <div className="flex items-center gap-3 text-xs uppercase tracking-[0.18em] text-slate-400">
            <span className="font-semibold text-ink">Cricket Oracle</span>
            <span
              className={`inline-flex items-center gap-2 rounded-full border px-3 py-1 tracking-[0.12em] ${
                connected
                  ? "border-emerald-400/40 bg-emerald-400/10 text-emerald-300"
                  : "border-rose-400/40 bg-rose-400/10 text-rose-300"
              }`}
            >
              <span
                className={`h-2 w-2 rounded-full ${connected ? "bg-emerald-300" : "bg-rose-300"}`}
              />
              {connected ? "Connected" : "Offline"}
            </span>
          </div>
          <div className="flex flex-wrap items-baseline gap-3">
            <h1 className="text-3xl font-semibold text-ink">India vs Australia</h1>
            <span className="font-mono text-sm text-slate-400">{overLabel(matchState)}</span>
          </div>
        </div>

        <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
          <Metric label="Score" value={`${matchState?.team_score ?? 0}/${matchState?.team_wickets ?? 0}`} />
          <Metric label="Run Rate" value={(matchState?.run_rate ?? 0).toFixed(2)} />
          <Metric label="Projected" value={matchState?.projected_total ?? 0} />
          <Metric label="Batter SR" value={strikeRate(matchState)} />
        </div>
      </div>
    </section>
  );
}

function Metric({ label, value }) {
  return (
    <div className="rounded-lg border border-white/8 bg-slate-900/70 px-3 py-2">
      <div className="text-[11px] uppercase tracking-[0.14em] text-slate-500">{label}</div>
      <div className="mt-1 font-mono text-lg text-ink">{value}</div>
    </div>
  );
}
