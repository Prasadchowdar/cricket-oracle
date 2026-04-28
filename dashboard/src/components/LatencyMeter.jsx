import {
  CartesianGrid,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis
} from "recharts";

export default function LatencyMeter({ latencyHistory }) {
  const chartData = [...latencyHistory].reverse();

  return (
    <section className="rounded-lg border border-white/10 bg-panel/80 p-4 shadow-panel">
      <div className="mb-4 flex items-center justify-between">
        <div>
          <div className="text-xs uppercase tracking-[0.16em] text-slate-400">Latency Meter</div>
          <h2 className="mt-1 text-xl font-semibold text-ink">Confirmation Pace</h2>
        </div>
        <div className="font-mono text-sm text-slate-400">
          {chartData.length ? `${chartData.at(-1)?.latency ?? 0}ms` : "--"}
        </div>
      </div>

      <div className="h-64">
        <ResponsiveContainer width="100%" height="100%">
          <LineChart data={chartData}>
            <CartesianGrid stroke="rgba(148,163,184,0.08)" vertical={false} />
            <XAxis dataKey="name" stroke="#64748b" tickLine={false} axisLine={false} />
            <YAxis stroke="#64748b" tickLine={false} axisLine={false} width={42} />
            <Tooltip
              contentStyle={{
                background: "#08111e",
                border: "1px solid rgba(148,163,184,0.2)",
                borderRadius: "8px"
              }}
            />
            <Line
              type="monotone"
              dataKey="latency"
              stroke="#4fd1c5"
              strokeWidth={3}
              dot={{ r: 2, fill: "#f6c760" }}
              activeDot={{ r: 4 }}
            />
          </LineChart>
        </ResponsiveContainer>
      </div>
    </section>
  );
}
