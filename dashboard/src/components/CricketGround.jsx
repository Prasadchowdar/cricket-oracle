export default function CricketGround({ matchState }) {
  return (
    <section className="rounded-lg border border-white/10 bg-panel/80 p-4 shadow-panel">
      <div className="mb-4 flex items-center justify-between">
        <div>
          <div className="text-xs uppercase tracking-[0.16em] text-slate-400">Live Pairing</div>
          <h2 className="mt-1 text-xl font-semibold text-ink">
            {matchState?.batsman_name || "Striker Pending"}
          </h2>
        </div>
        <div className="text-right text-sm text-slate-300">
          <div>{matchState?.batsman_runs ?? 0} runs</div>
          <div>{matchState?.batsman_balls ?? 0} balls</div>
        </div>
      </div>

      <div className="relative h-64 rounded-lg border border-white/8 bg-[radial-gradient(circle_at_center,_rgba(52,211,153,0.32),_rgba(4,17,31,0.82)_65%)]">
        <div className="absolute inset-x-[32%] top-[12%] bottom-[12%] rounded-full border border-emerald-200/20" />
        <div className="absolute inset-x-[39%] top-[22%] bottom-[22%] rounded-full border border-emerald-200/15" />
        <div className="absolute left-1/2 top-[20%] h-[60%] w-12 -translate-x-1/2 rounded-full border border-amber-100/20 bg-amber-100/10" />
        <div className="absolute left-1/2 top-1/2 h-5 w-5 -translate-x-1/2 -translate-y-1/2 rounded-full border border-accent/60 bg-accent/20" />
        <div className="absolute bottom-4 left-4 rounded-lg border border-white/8 bg-slate-950/50 px-3 py-2 text-sm text-slate-300">
          <div className="text-xs uppercase tracking-[0.16em] text-slate-500">Bowler</div>
          <div className="mt-1 font-medium text-ink">{matchState?.bowler_name || "Awaiting spell"}</div>
        </div>
        <div className="absolute bottom-4 right-4 rounded-lg border border-white/8 bg-slate-950/50 px-3 py-2 text-right text-sm text-slate-300">
          <div className="text-xs uppercase tracking-[0.16em] text-slate-500">Boundaries</div>
          <div className="mt-1 font-mono text-ink">
            4s {matchState?.total_fours ?? 0} | 6s {matchState?.total_sixes ?? 0}
          </div>
        </div>
      </div>
    </section>
  );
}
