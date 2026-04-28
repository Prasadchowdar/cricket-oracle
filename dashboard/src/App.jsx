import BallMarkets from "./components/BallMarkets";
import BatterMarkets from "./components/BatterMarkets";
import CricketGround from "./components/CricketGround";
import LatencyMeter from "./components/LatencyMeter";
import OverMarkets from "./components/OverMarkets";
import Scorecard from "./components/Scorecard";
import TeamMarkets from "./components/TeamMarkets";
import TransactionFeed from "./components/TransactionFeed";
import WagonWheel from "./components/WagonWheel";
import { useWebSocket } from "./hooks/useWebSocket";
import { useOracleStore } from "./store/useOracleStore";

export default function App() {
  useWebSocket();

  const {
    connected,
    matchState,
    lastBallResult,
    lastOverResult,
    lastBatterResult,
    lastTeamUpdate,
    transactions,
    latencyHistory,
    wagonWheelShots
  } = useOracleStore((state) => state);

  return (
    <main className="panel-grid min-h-screen px-4 py-5 text-ink sm:px-6">
      <div className="mx-auto flex max-w-7xl flex-col gap-5">
        <Scorecard connected={connected} matchState={matchState} />

        <section className="grid gap-5 xl:grid-cols-[1.15fr_0.85fr]">
          <div className="grid gap-5">
            <div className="grid gap-5 lg:grid-cols-[1.05fr_0.95fr]">
              <WagonWheel shots={wagonWheelShots} />
              <CricketGround matchState={matchState} />
            </div>
            <div className="grid gap-5 md:grid-cols-2 xl:grid-cols-4">
              <BallMarkets result={lastBallResult} />
              <OverMarkets result={lastOverResult} />
              <BatterMarkets result={lastBatterResult} />
              <TeamMarkets result={lastTeamUpdate} />
            </div>
          </div>

          <div className="grid gap-5 lg:grid-cols-2 xl:grid-cols-1">
            <TransactionFeed transactions={transactions} />
            <LatencyMeter latencyHistory={latencyHistory} />
          </div>
        </section>
      </div>
    </main>
  );
}
