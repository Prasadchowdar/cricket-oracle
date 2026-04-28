import { MarketPanel, MarketRow } from "./BallMarkets";

export default function TeamMarkets({ result }) {
  return (
    <MarketPanel title="Team Markets">
      <MarketRow label="Total O/U 160.5" value={result?.total_over_under ?? "-"} />
      <MarketRow label="Projected" value={result?.projected_total ?? "-"} />
      <MarketRow label="Powerplay" value={result?.powerplay_result || "-"} muted={!result?.powerplay_result} />
      <MarketRow label="First Ten" value={result?.first_ten_result || "-"} muted={!result?.first_ten_result} />
    </MarketPanel>
  );
}
