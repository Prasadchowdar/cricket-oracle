import { MarketPanel, MarketRow } from "./BallMarkets";

export default function OverMarkets({ result }) {
  return (
    <MarketPanel title="This Over Markets">
      <MarketRow label="Runs O/U 6.5" value={result?.runs_over_under ?? "-"} />
      <MarketRow label="Fours O/U 1.5" value={result?.fours_result ?? "-"} />
      <MarketRow label="Sixes" value={result?.sixes_result ?? "-"} />
      <MarketRow label="Wicket" value={result?.wicket_result ?? "-"} />
      <MarketRow label="Maiden" value={result?.maiden_result ?? "-"} />
    </MarketPanel>
  );
}
