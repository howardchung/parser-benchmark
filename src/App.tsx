import { useEffect, useState } from 'react';
import { BarChart3, CheckSquare, Terminal, Code2, Play, Loader2, Menu, X } from 'lucide-react';
import type { BenchmarkReport, LiveBenchmarkRun } from './types/benchmark';
import { BenchmarkView } from './components/BenchmarkView';
import { ParityView } from './components/ParityView';
import { LiveParserView } from './components/LiveParserView';
import { CodebaseView } from './components/CodebaseView';

type TabId = 'benchmarks' | 'parity' | 'parser' | 'code';

const NAV_ITEMS: { id: TabId; label: string; icon: typeof BarChart3; breadcrumb: string }[] = [
  { id: 'benchmarks', label: '/blob Benchmarks', icon: BarChart3, breadcrumb: '/blob Benchmarks' },
  { id: 'parity', label: '4-Way Parity', icon: CheckSquare, breadcrumb: '4-Way /blob Parity' },
  { id: 'parser', label: 'Live Parser', icon: Terminal, breadcrumb: 'Live Replay Parser' },
  { id: 'code', label: 'Source Code', icon: Code2, breadcrumb: 'Rust & Go Source' },
];

export default function App() {
  const [activeTab, setActiveTab] = useState<TabId>('benchmarks');
  const [report, setReport] = useState<BenchmarkReport | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [selectedReplayId, setSelectedReplayId] = useState<string>('8552595443');
  const [liveRun, setLiveRun] = useState<LiveBenchmarkRun | null>(null);
  const [isRunningLive, setIsRunningLive] = useState<boolean>(false);
  const [liveError, setLiveError] = useState<string | null>(null);
  const [mobileNavOpen, setMobileNavOpen] = useState<boolean>(false);

  useEffect(() => {
    fetch('/api/results')
      .then((res) => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        return res.json();
      })
      .then((data: BenchmarkReport) => {
        setReport(data);
        if (data.replays?.length) {
          setSelectedReplayId(data.replays[data.replays.length - 1].id);
        }
      })
      .catch((err) => setLoadError((err as Error).message));
  }, []);

  const handleRunLiveBenchmark = async () => {
    setActiveTab('benchmarks');
    setIsRunningLive(true);
    setLiveError(null);
    try {
      const res = await fetch('/api/benchmark/live', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ replayId: selectedReplayId }),
      });
      const data = await res.json();
      if (!res.ok) {
        throw new Error(data.error || `HTTP ${res.status}`);
      }
      setLiveRun(data as LiveBenchmarkRun);
    } catch (err) {
      setLiveError((err as Error).message);
    } finally {
      setIsRunningLive(false);
    }
  };

  const currentNav = NAV_ITEMS.find((n) => n.id === activeTab) ?? NAV_ITEMS[0];

  return (
    <div className="min-h-screen bg-zinc-50 text-zinc-900 flex">
      {/* Desktop Sidebar */}
      <aside className="hidden lg:flex lg:w-64 lg:flex-col lg:fixed lg:inset-y-0 border-r border-zinc-200 bg-white">
        <div className="flex h-14 items-center px-5 border-b border-zinc-200">
          <span className="font-display text-base font-bold tracking-tight text-zinc-900 whitespace-nowrap">
            odota/parser /blob
          </span>
        </div>

        <nav className="flex-1 space-y-1 p-3">
          {NAV_ITEMS.map((item) => {
            const Icon = item.icon;
            const active = item.id === activeTab;
            return (
              <button
                key={item.id}
                type="button"
                onClick={() => setActiveTab(item.id)}
                className={`flex w-full items-center gap-2.5 rounded-md px-3 py-2 text-sm font-medium transition-colors whitespace-nowrap cursor-pointer ${
                  active
                    ? 'bg-zinc-900 text-white'
                    : 'text-zinc-600 hover:bg-zinc-100 hover:text-zinc-900'
                }`}
              >
                <Icon className="h-4 w-4 shrink-0" />
                {item.label}
              </button>
            );
          })}
        </nav>

        {report && (
          <div className="border-t border-zinc-200 p-4 text-xs text-zinc-500 space-y-1.5">
            <div className="font-medium text-zinc-700">4-Way /blob Engines</div>
            <div className="truncate">Rust 1.100 · blukai/haste</div>
            <div className="truncate">Rust 1.100 · source2-demo 0.6.2</div>
            <div className="truncate">Go 1.27.5 · dotabuff/manta</div>
            <div className="truncate">JDK 25 · clarity 5.2.0</div>
            <div className="pt-1 font-mono text-[11px] text-zinc-400">
              GET /blob · {report.replays.length} Valve .dem replays
            </div>
          </div>
        )}
      </aside>

      {/* Mobile Drawer */}
      {mobileNavOpen && (
        <div className="fixed inset-0 z-50 lg:hidden flex">
          <div
            className="fixed inset-0 bg-zinc-950/40"
            onClick={() => setMobileNavOpen(false)}
          />
          <div className="relative z-10 flex w-64 flex-col bg-white border-r border-zinc-200">
            <div className="flex h-14 items-center justify-between px-4 border-b border-zinc-200">
              <span className="font-display text-base font-bold tracking-tight text-zinc-900">
                odota/parser /blob
              </span>
              <button
                type="button"
                onClick={() => setMobileNavOpen(false)}
                aria-label="Close navigation"
                className="rounded-md p-1.5 text-zinc-500 hover:bg-zinc-100"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
            <nav className="space-y-1 p-3">
              {NAV_ITEMS.map((item) => {
                const Icon = item.icon;
                const active = item.id === activeTab;
                return (
                  <button
                    key={item.id}
                    type="button"
                    onClick={() => {
                      setActiveTab(item.id);
                      setMobileNavOpen(false);
                    }}
                    className={`flex w-full items-center gap-2.5 rounded-md px-3 py-2.5 text-sm font-medium ${
                      active ? 'bg-zinc-900 text-white' : 'text-zinc-700 hover:bg-zinc-100'
                    }`}
                  >
                    <Icon className="h-4 w-4 shrink-0" />
                    {item.label}
                  </button>
                );
              })}
            </nav>
          </div>
        </div>
      )}

      {/* Main Content Area */}
      <div className="flex flex-1 flex-col lg:pl-64 min-w-0">
        {/* Clean 3-zone top bar: breadcrumb left, 1 primary action right */}
        <header className="sticky top-0 z-20 flex h-14 items-center justify-between gap-4 border-b border-zinc-200 bg-white px-4 sm:px-8">
          <div className="flex items-center gap-3 min-w-0">
            <button
              type="button"
              onClick={() => setMobileNavOpen(true)}
              aria-label="Open navigation"
              className="rounded-md p-1.5 text-zinc-600 hover:bg-zinc-100 lg:hidden"
            >
              <Menu className="h-4 w-4" />
            </button>
            <div className="flex items-center gap-2 text-sm truncate">
              <span className="text-zinc-400 hidden sm:inline">odota/parser</span>
              <span className="text-zinc-300 hidden sm:inline">/</span>
              <span className="font-medium text-zinc-900 truncate">{currentNav.breadcrumb}</span>
            </div>
          </div>

          <button
            type="button"
            onClick={handleRunLiveBenchmark}
            disabled={isRunningLive || !report}
            className="inline-flex items-center gap-1.5 whitespace-nowrap shrink-0 rounded-md bg-zinc-900 px-3.5 py-2 text-xs font-medium text-white hover:bg-zinc-800 disabled:opacity-50 transition-colors cursor-pointer"
          >
            {isRunningLive ? (
              <Loader2 className="h-3.5 w-3.5 animate-spin" />
            ) : (
              <Play className="h-3.5 w-3.5" />
            )}
            {isRunningLive ? 'Running /blob Benchmark...' : 'Run Live /blob Benchmark'}
          </button>
        </header>

        <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-8 sm:px-8">
          {loadError ? (
            <div className="rounded-lg border border-red-200 bg-red-50 p-6 text-sm text-red-800">
              Unable to load benchmark report: {loadError}
            </div>
          ) : !report ? (
            <div className="space-y-4">
              <div className="h-8 w-64 animate-pulse rounded bg-zinc-200" />
              <div className="grid grid-cols-1 gap-4 sm:grid-cols-4">
                {[0, 1, 2, 3].map((i) => (
                  <div key={i} className="h-28 animate-pulse rounded-lg bg-zinc-200" />
                ))}
              </div>
              <div className="h-72 animate-pulse rounded-lg bg-zinc-200" />
            </div>
          ) : (
            <>
              {activeTab === 'benchmarks' && (
                <BenchmarkView
                  report={report}
                  selectedReplayId={selectedReplayId}
                  onSelectReplay={setSelectedReplayId}
                  liveRun={liveRun}
                  isRunningLive={isRunningLive}
                  liveError={liveError}
                  onRunLive={handleRunLiveBenchmark}
                />
              )}
              {activeTab === 'parity' && (
                <ParityView
                  report={report}
                  selectedReplayId={selectedReplayId}
                  onSelectReplay={setSelectedReplayId}
                />
              )}
              {activeTab === 'parser' && <LiveParserView report={report} />}
              {activeTab === 'code' && <CodebaseView />}
            </>
          )}
        </main>
      </div>
    </div>
  );
}
