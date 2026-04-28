import { MarketPanel, MarketRow } from "./BallMarkets";

export default function BatterMarkets({ result }) {
  return (
    <MarketPanel title={`Batter Markets${result?.batsman_name ? ` · ${result.batsman_name}` : ""}`}>
      <MarketRow label="Runs O/U 30.5" value={result?.runs_over_under ?? "-"} />
      <MarketRow label="Fours O/U 2.5" value={result?.fours_result ?? "-"} />
      <MarketRow label="Sixes O/U 1.5" value={result?.sixes_result ?? "-"} />
      <MarketRow label="SR O/U 120" value={result?.sr_result ?? "-"} />
      <MarketRow label="Dismissal" value={result?.dismissal_type ?? "-"} muted={!result?.dismissal_type} />
    </MarketPanel>
  );
}
