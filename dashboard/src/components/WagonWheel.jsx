export default function WagonWheel({ shots }) {
  return (
    <section className="rounded-lg border border-white/10 bg-panel/80 p-4 shadow-panel">
      <div className="mb-4 flex items-center justify-between">
        <div>
          <div className="text-xs uppercase tracking-[0.16em] text-slate-400">Wagon Wheel</div>
          <h2 className="mt-1 text-xl font-semibold text-ink">Shot Map</h2>
        </div>
        <div className="font-mono text-sm text-slate-400">{shots.length} deliveries</div>
      </div>

      <div className="flex justify-center">
        <svg viewBox="-140 -140 280 280" className="h-72 w-full max-w-[360px]">
          <circle cx="0" cy="0" r="96" fill="rgba(15, 23, 42, 0.65)" stroke="rgba(148, 163, 184, 0.28)" strokeDasharray="6 6" />
          <circle cx="0" cy="0" r="64" fill="none" stroke="rgba(148, 163, 184, 0.14)" />
          <rect x="-8" y="-60" width="16" height="120" rx="8" fill="rgba(245, 158, 11, 0.12)" stroke="rgba(245, 158, 11, 0.24)" />
          {shots.map((shot) =>
            shot.outcome === "WICKET" ? (
              <circle key={shot.id} cx="0" cy="0" r="6" fill={shot.color} />
            ) : (
              <line
                key={shot.id}
                x1="0"
                y1="0"
                x2={shot.x}
                y2={shot.y}
                stroke={shot.color}
                strokeWidth="3"
                strokeLinecap="round"
              />
            )
          )}
        </svg>
      </div>
    </section>
  );
}
