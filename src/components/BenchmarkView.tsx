import React from 'react';
import { ArrowDownRight, Play, Loader2 } from 'lucide-react';
import type { BenchmarkReport, LiveBenchmarkRun } from '../types/benchmark';

interface BenchmarkViewProps {
  report: BenchmarkReport;
  selectedReplayId: string;
  onSelectReplay: (id: string) => void;
  liveRun: LiveBenchmarkRun | null;
  isRunningLive: boolean;
  liveError: string | null;
  onRunLive: () => void;
}

const ENGINE_SERIES = [
  {
    key: 'rust_haste' as const,
    shortLabel: 'Rust · blukai/haste',
    detail: 'rustc 1.100.1 · streaming DemPacket · fxhash keys',
    barClass: 'bg-rose-600',
    coldClass: 'bg-rose-200',
    textClass: 'text-rose-700',
  },
  {
    key: 'rust_source2_demo' as const,
    shortLabel: 'Rust · source2-demo 0.6.2',
    detail: 'rustc 1.100.1 · mimalloc · native /blob aggregator',
    barClass: 'bg-orange-600',
    coldClass: 'bg-orange-200',
    textClass: 'text-orange-700',
  },
  {
    key: 'go_stream' as const,
    shortLabel: 'Go 1.27.5 · Manta (Stream)',
    detail: 'manta.NewStreamParser · streaming HTTP reader + /blob',
    barClass: 'bg-emerald-600',
    coldClass: 'bg-emerald-200',
    textClass: 'text-emerald-700',
  },
  {
    key: 'go_buffer' as const,
    shortLabel: 'Go 1.27.5 · Manta (Buffer)',
    detail: 'manta.NewParser · buffered read + /blob',
    barClass: 'bg-sky-600',
    coldClass: 'bg-sky-200',
    textClass: 'text-sky-700',
  },
  {
    key: 'java_filtered' as const,
    shortLabel: 'Java · Clarity 5.2.0 (Filtered)',
    detail: 'odota/parser default · ENTITY_FILTER=true',
    barClass: 'bg-amber-500',
    coldClass: 'bg-amber-200',
    textClass: 'text-amber-700',
  },
  {
    key: 'java_unfiltered' as const,
    shortLabel: 'Java · Clarity 5.2.0 (Full Decode)',
    detail: 'ENTITY_FILTER=false · full entity decode',
    barClass: 'bg-zinc-500',
    coldClass: 'bg-zinc-300',
    textClass: 'text-zinc-600',
  },
];

export const BenchmarkView: React.FC<BenchmarkViewProps> = ({
  report,
  selectedReplayId,
  onSelectReplay,
  liveRun,
  isRunningLive,
  liveError,
  onRunLive,
}) => {
  const replay = report.replays.find((r) => r.id === selectedReplayId) ?? report.replays[0];
  const hasteStats = report.engines.rust_haste.replays[replay.id];
  const rustStats = report.engines.rust_source2_demo.replays[replay.id];
  const goStreamStats = report.engines.go_stream.replays[replay.id];
  const javaFilteredStats = report.engines.java_filtered.replays[replay.id];
  const javaFullStats = report.engines.java_unfiltered.replays[replay.id];
  const parity = report.parity[replay.id];
  const hasteCli = report.cli.rust_haste.replays[replay.id];
  const rustCli = report.cli.rust.replays[replay.id];
  const goCli = report.cli.go.replays[replay.id];

  // Identify fastest warm-mean engine for the selected replay
  const rankedWarm = ENGINE_SERIES.map((s) => ({
    ...s,
    stats: report.engines[s.key].replays[replay.id],
    engine: report.engines[s.key],
  })).sort((a, b) => a.stats.warm_mean_ms - b.stats.warm_mean_ms);
  const fastest = rankedWarm[0];
  const fastestVsJavaFiltered = javaFilteredStats.warm_mean_ms / fastest.stats.warm_mean_ms;
  const fastestVsJavaFull = javaFullStats.warm_mean_ms / fastest.stats.warm_mean_ms;

  const fastestBootMs = Math.min(
    report.engines.rust_haste.startup_ms,
    report.engines.rust_source2_demo.startup_ms
  );
  const startupSpeedupRust = report.engines.java_filtered.startup_ms / Math.max(fastestBootMs, 0.1);

  const lowestRssEngine = ENGINE_SERIES.map((s) => ({
    ...s,
    rss: report.engines[s.key].replays[replay.id].peak_rss_mb,
  })).sort((a, b) => a.rss - b.rss)[0];
  const highestRss = Math.max(
    ...ENGINE_SERIES.map((s) => report.engines[s.key].replays[replay.id].peak_rss_mb)
  );
  const rssReductionVsMaxPct = ((highestRss - lowestRssEngine.rss) / highestRss) * 100;

  const maxLatencyMs = Math.max(
    ...ENGINE_SERIES.flatMap((s) => {
      const r = report.engines[s.key].replays[replay.id];
      return [r.cold_ms, r.warm_mean_ms];
    })
  );

  const maxThroughput = Math.max(
    ...ENGINE_SERIES.map((s) => report.engines[s.key].replays[replay.id].throughput_mb_s)
  );

  const maxRss = Math.max(
    ...ENGINE_SERIES.map((s) => report.engines[s.key].replays[replay.id].peak_rss_mb)
  );

  return (
    <div className="space-y-8">
      {/* Header & replay selector */}
      <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-zinc-900">
            4-Way /blob Endpoint Benchmarks
          </h1>
          <p className="mt-1 text-sm text-zinc-600">
            <span className="font-mono text-xs text-zinc-800">GET /blob?replay_url=...</span> · Rust{' '}
            <span className="font-mono text-xs">blukai/haste</span> vs Rust{' '}
            <span className="font-mono text-xs">source2-demo 0.6.2</span> vs Go{' '}
            <span className="font-mono text-xs">1.27.5 (manta)</span> vs Java{' '}
            <span className="font-mono text-xs">JDK 25 (clarity 5.2.0)</span> ·{' '}
            {report.environment.cores} vCPUs · {report.environment.warm_iterations} warm runs
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-1 rounded-lg bg-zinc-200/70 p-1 self-start lg:self-auto">
          {report.replays.map((r) => {
            const active = r.id === replay.id;
            return (
              <button
                key={r.id}
                type="button"
                onClick={() => onSelectReplay(r.id)}
                className={`whitespace-nowrap shrink-0 rounded-md px-3 py-1.5 text-xs font-medium transition-colors cursor-pointer ${
                  active
                    ? 'bg-white text-zinc-900 shadow-xs'
                    : 'text-zinc-600 hover:text-zinc-900'
                }`}
              >
                Match {r.id} ({r.size_mb} MiB · {r.duration_min}m)
              </button>
            );
          })}
        </div>
      </div>

      {/* 4-column KPI strip */}
      <div className="grid grid-cols-1 gap-px overflow-hidden rounded-lg border border-zinc-200 bg-zinc-200 sm:grid-cols-2 xl:grid-cols-4">
        <div className="bg-white p-5">
          <div className="text-xs font-medium text-zinc-500">Fastest /blob Engine (Warm Mean)</div>
          <div className="mt-2 flex items-baseline gap-2">
            <span className={`font-mono text-3xl font-semibold tracking-tight tabular-nums ${fastest.textClass}`}>
              {fastestVsJavaFiltered.toFixed(2)}×
            </span>
            <span className="text-xs text-zinc-500 tabular-nums">
              ({fastestVsJavaFull.toFixed(2)}× vs full)
            </span>
          </div>
          <div className="mt-2 text-xs text-zinc-500 tabular-nums">
            <span className="font-medium text-zinc-800">{fastest.shortLabel}</span>{' '}
            {fastest.stats.warm_mean_ms.toLocaleString()} ms vs Java {javaFilteredStats.warm_mean_ms.toLocaleString()} ms
          </div>
        </div>

        <div className="bg-white p-5">
          <div className="text-xs font-medium text-zinc-500">Cold Server Boot Latency</div>
          <div className="mt-2 flex items-baseline gap-2">
            <span className="font-mono text-3xl font-semibold tracking-tight text-zinc-900 tabular-nums">
              {fastestBootMs.toFixed(1)} ms
            </span>
            <span className="text-xs text-zinc-500 tabular-nums">
              {startupSpeedupRust.toFixed(0)}× vs JVM
            </span>
          </div>
          <div className="mt-2 text-xs text-zinc-500 tabular-nums">
            Haste: {report.engines.rust_haste.startup_ms.toFixed(1)} ms · Go: {report.engines.go_stream.startup_ms.toFixed(1)} ms · Java:{' '}
            {report.engines.java_filtered.startup_ms.toFixed(1)} ms
          </div>
        </div>

        <div className="bg-white p-5">
          <div className="text-xs font-medium text-zinc-500">Lowest Peak RSS (Match {replay.id})</div>
          <div className="mt-2 flex items-baseline gap-2">
            <span className="font-mono text-3xl font-semibold tracking-tight text-zinc-900 tabular-nums">
              {lowestRssEngine.rss.toFixed(0)} MB
            </span>
            <span className="inline-flex items-center text-xs font-medium text-emerald-700">
              <ArrowDownRight className="mr-0.5 h-3.5 w-3.5" />
              -{rssReductionVsMaxPct.toFixed(0)}% vs max
            </span>
          </div>
          <div className="mt-2 text-xs text-zinc-500 tabular-nums">
            Haste: {hasteStats.peak_rss_mb.toFixed(0)} MB · s2d: {rustStats.peak_rss_mb.toFixed(0)} MB · Go: {goStreamStats.peak_rss_mb.toFixed(0)} MB
          </div>
        </div>

        <div className="bg-white p-5">
          <div className="text-xs font-medium text-zinc-500">4-Way /blob Parity</div>
          <div className="mt-2 flex items-baseline gap-2">
            <span className="font-mono text-3xl font-semibold tracking-tight text-emerald-700 tabular-nums">
              {parity.metric_parity_pct.toFixed(1)}%
            </span>
            <span className="text-xs text-zinc-500 tabular-nums">
              {parity.metrics_matched}/{parity.metrics_total} metrics
            </span>
          </div>
          <div className="mt-2 text-xs text-zinc-500 tabular-nums">
            Deep: Haste {parity.haste_field_parity_pct}% · s2d {parity.rust_field_parity_pct}% · Go {parity.go_field_parity_pct}%
          </div>
        </div>
      </div>

      {/* Live 4-way /blob benchmark card */}
      {(isRunningLive || liveRun || liveError) && (
        <div className="rounded-lg border border-zinc-200 bg-white p-5">
          <div className="flex flex-wrap items-center justify-between gap-4 border-b border-zinc-100 pb-3">
            <div>
              <h2 className="text-sm font-semibold text-zinc-900">
                Live 4-Way /blob Container Benchmark
              </h2>
              <p className="text-xs text-zinc-500">
                Sequential cold HTTP server boot +{' '}
                <span className="font-mono">GET /blob?replay_url=http://127.0.0.1/...</span> against compiled Haste, source2-demo, Go 1.27.5, and Java binaries
              </p>
            </div>
            {liveRun && (
              <span className="font-mono text-xs text-zinc-500 tabular-nums">
                {new Date(liveRun.timestamp).toLocaleTimeString()} · Match {liveRun.replayId}
              </span>
            )}
          </div>

          {isRunningLive && (
            <div className="flex items-center gap-3 py-6 text-sm text-zinc-600">
              <Loader2 className="h-4 w-4 animate-spin text-zinc-900" />
              <span>
                Running Rust (blukai/haste), Rust (source2-demo), Go 1.27.5 (manta), and Java (clarity) on Match {selectedReplayId} /blob. This takes ~15–30 seconds...
              </span>
            </div>
          )}

          {liveError && !isRunningLive && (
            <div className="py-4 text-sm text-red-700">{liveError}</div>
          )}

          {liveRun && !isRunningLive && (
            <div className="mt-4 grid grid-cols-1 gap-6 md:grid-cols-2 xl:grid-cols-4">
              {liveRun.rustHaste && (
                <div>
                  <div className="text-xs font-medium text-rose-700">
                    Rust · blukai/haste
                  </div>
                  <div className="mt-2 grid grid-cols-3 gap-3 font-mono text-sm tabular-nums">
                    <div>
                      <div className="text-xs font-sans text-zinc-500">/blob Time</div>
                      <div className="mt-0.5 font-semibold text-zinc-900">
                        {liveRun.rustHaste.parseMs.toLocaleString()} ms
                      </div>
                    </div>
                    <div>
                      <div className="text-xs font-sans text-zinc-500">Boot</div>
                      <div className="mt-0.5 font-semibold text-zinc-900">
                        {liveRun.rustHaste.startupMs} ms
                      </div>
                    </div>
                    <div>
                      <div className="text-xs font-sans text-zinc-500">Peak RSS</div>
                      <div className="mt-0.5 font-semibold text-zinc-900">
                        {liveRun.rustHaste.peakRssMb} MB
                      </div>
                    </div>
                  </div>
                  <div className="mt-2 text-xs text-zinc-500 tabular-nums">
                    {liveRun.rustHaste.blobBytes.toLocaleString()} B · {liveRun.rustHaste.teamfights} fights ·{' '}
                    {liveRun.rustHaste.throughputMbs} MB/s
                  </div>
                </div>
              )}

              {liveRun.rust && (
                <div className="border-t border-zinc-100 pt-4 md:border-l md:border-t-0 md:pl-6 md:pt-0">
                  <div className="text-xs font-medium text-orange-700">
                    Rust · source2-demo 0.6.2
                  </div>
                  <div className="mt-2 grid grid-cols-3 gap-3 font-mono text-sm tabular-nums">
                    <div>
                      <div className="text-xs font-sans text-zinc-500">/blob Time</div>
                      <div className="mt-0.5 font-semibold text-zinc-900">
                        {liveRun.rust.parseMs.toLocaleString()} ms
                      </div>
                    </div>
                    <div>
                      <div className="text-xs font-sans text-zinc-500">Boot</div>
                      <div className="mt-0.5 font-semibold text-zinc-900">
                        {liveRun.rust.startupMs} ms
                      </div>
                    </div>
                    <div>
                      <div className="text-xs font-sans text-zinc-500">Peak RSS</div>
                      <div className="mt-0.5 font-semibold text-zinc-900">
                        {liveRun.rust.peakRssMb} MB
                      </div>
                    </div>
                  </div>
                  <div className="mt-2 text-xs text-zinc-500 tabular-nums">
                    {liveRun.rust.blobBytes.toLocaleString()} B · {liveRun.rust.teamfights} fights ·{' '}
                    {liveRun.rust.throughputMbs} MB/s
                  </div>
                </div>
              )}

              <div className="border-t border-zinc-100 pt-4 md:border-l md:border-t-0 md:pl-6 md:pt-0">
                <div className="text-xs font-medium text-emerald-700">
                  Go 1.27.5 · dotabuff/manta (Stream)
                </div>
                <div className="mt-2 grid grid-cols-3 gap-3 font-mono text-sm tabular-nums">
                  <div>
                    <div className="text-xs font-sans text-zinc-500">/blob Time</div>
                    <div className="mt-0.5 font-semibold text-zinc-900">
                      {liveRun.goStream.parseMs.toLocaleString()} ms
                    </div>
                  </div>
                  <div>
                    <div className="text-xs font-sans text-zinc-500">Boot</div>
                    <div className="mt-0.5 font-semibold text-zinc-900">
                      {liveRun.goStream.startupMs} ms
                    </div>
                  </div>
                  <div>
                    <div className="text-xs font-sans text-zinc-500">Peak RSS</div>
                    <div className="mt-0.5 font-semibold text-zinc-900">
                      {liveRun.goStream.peakRssMb} MB
                    </div>
                  </div>
                </div>
                <div className="mt-2 text-xs text-zinc-500 tabular-nums">
                  {liveRun.goStream.blobBytes.toLocaleString()} B · {liveRun.goStream.teamfights} fights ·{' '}
                  {liveRun.goStream.throughputMbs} MB/s
                </div>
              </div>

              {liveRun.javaFiltered ? (
                <div className="border-t border-zinc-100 pt-4 md:border-l md:border-t-0 md:pl-6 md:pt-0">
                  <div className="text-xs font-medium text-amber-700">
                    Java · skadistats/clarity (Filtered)
                  </div>
                  <div className="mt-2 grid grid-cols-3 gap-3 font-mono text-sm tabular-nums">
                    <div>
                      <div className="text-xs font-sans text-zinc-500">/blob Time</div>
                      <div className="mt-0.5 font-semibold text-zinc-900">
                        {liveRun.javaFiltered.parseMs.toLocaleString()} ms
                      </div>
                    </div>
                    <div>
                      <div className="text-xs font-sans text-zinc-500">Boot</div>
                      <div className="mt-0.5 font-semibold text-zinc-900">
                        {liveRun.javaFiltered.startupMs} ms
                      </div>
                    </div>
                    <div>
                      <div className="text-xs font-sans text-zinc-500">Peak RSS</div>
                      <div className="mt-0.5 font-semibold text-zinc-900">
                        {liveRun.javaFiltered.peakRssMb} MB
                      </div>
                    </div>
                  </div>
                  <div className="mt-2 text-xs text-zinc-500 tabular-nums">
                    {liveRun.javaFiltered.blobBytes.toLocaleString()} B · {liveRun.javaFiltered.teamfights} fights ·{' '}
                    {liveRun.javaFiltered.throughputMbs} MB/s
                  </div>
                </div>
              ) : (
                <div className="flex items-center text-xs text-zinc-500 md:border-l md:border-zinc-100 md:pl-6">
                  Java JAR unavailable in runtime environment; measured native Rust &amp; Go engines.
                </div>
              )}
            </div>
          )}
        </div>
      )}

      {/* Charts grid: Latency (left) + Throughput & Memory (right) */}
      <div className="grid grid-cols-1 gap-6 xl:grid-cols-12">
        {/* Latency chart */}
        <section className="rounded-lg border border-zinc-200 bg-white p-6 xl:col-span-7">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div>
              <h2 className="text-base font-semibold text-zinc-900">
                /blob Latency: Warm Mean vs Cold First Request
              </h2>
              <p className="text-xs text-zinc-500">
                Lower is faster · {replay.label} ({replay.size_mb} MiB → {(replay.blob_bytes / 1024).toFixed(1)} KiB JSON blob)
              </p>
            </div>
            <div className="flex items-center gap-4 text-xs text-zinc-600">
              <span className="flex items-center gap-1.5">
                <span className="inline-block h-2.5 w-2.5 rounded-xs bg-zinc-800" />
                Warm mean
              </span>
              <span className="flex items-center gap-1.5">
                <span className="inline-block h-2.5 w-2.5 rounded-xs bg-zinc-300" />
                Cold first parse
              </span>
            </div>
          </div>

          <div className="mt-6 space-y-5">
            {ENGINE_SERIES.map((series) => {
              const stats = report.engines[series.key].replays[replay.id];
              const warmPct = (stats.warm_mean_ms / maxLatencyMs) * 100;
              const coldPct = (stats.cold_ms / maxLatencyMs) * 100;
              return (
                <div key={series.key}>
                  <div className="flex items-baseline justify-between gap-2 text-sm">
                    <div className="min-w-0">
                      <span className="font-medium text-zinc-900">{series.shortLabel}</span>
                      <span className="ml-2 text-xs text-zinc-500 hidden sm:inline">
                        {series.detail}
                      </span>
                    </div>
                    <div className="font-mono text-xs text-zinc-700 tabular-nums whitespace-nowrap">
                      <strong className="font-semibold text-zinc-900">
                        {stats.warm_mean_ms.toLocaleString()} ms
                      </strong>
                      <span className="mx-1.5 text-zinc-300">/</span>
                      <span className="text-zinc-500">{stats.cold_ms.toLocaleString()} ms cold</span>
                    </div>
                  </div>
                  <div className="mt-2 space-y-1.5">
                    <div className="h-3 w-full overflow-hidden rounded-xs bg-zinc-100">
                      <div
                        className={`h-full rounded-xs transition-all duration-300 ${series.barClass}`}
                        style={{ width: `${Math.max(warmPct, 2)}%` }}
                      />
                    </div>
                    <div className="h-2 w-full overflow-hidden rounded-xs bg-zinc-100">
                      <div
                        className={`h-full rounded-xs transition-all duration-300 ${series.coldClass}`}
                        style={{ width: `${Math.max(coldPct, 2)}%` }}
                      />
                    </div>
                  </div>
                </div>
              );
            })}
          </div>
        </section>

        {/* Throughput & Peak RSS */}
        <section className="rounded-lg border border-zinc-200 bg-white p-6 xl:col-span-5 flex flex-col justify-between space-y-6">
          <div>
            <h2 className="text-base font-semibold text-zinc-900">Throughput (Warm Mean)</h2>
            <p className="text-xs text-zinc-500">Higher is faster · MiB/s parsed to aggregated /blob JSON</p>
            <div className="mt-4 space-y-3">
              {ENGINE_SERIES.map((series) => {
                const stats = report.engines[series.key].replays[replay.id];
                const pct = (stats.throughput_mb_s / maxThroughput) * 100;
                return (
                  <div key={series.key}>
                    <div className="flex items-center justify-between text-xs">
                      <span className="font-medium text-zinc-700">{series.shortLabel}</span>
                      <span className="font-mono font-medium text-zinc-900 tabular-nums">
                        {stats.throughput_mb_s.toFixed(2)} MB/s
                      </span>
                    </div>
                    <div className="mt-1.5 h-2.5 w-full overflow-hidden rounded-xs bg-zinc-100">
                      <div
                        className={`h-full rounded-xs ${series.barClass}`}
                        style={{ width: `${Math.max(pct, 3)}%` }}
                      />
                    </div>
                  </div>
                );
              })}
            </div>
          </div>

          <div className="border-t border-zinc-100 pt-5">
            <h2 className="text-base font-semibold text-zinc-900">
              Peak Process Memory (VmHWM · Match {replay.id})
            </h2>
            <p className="text-xs text-zinc-500">
              Lower is better · Binary sizes: Haste {report.environment.binary_sizes_mb.rust_haste} MB · source2-demo{' '}
              {report.environment.binary_sizes_mb.rust} MB · Go {report.environment.binary_sizes_mb.go} MB · Java JAR{' '}
              {report.environment.binary_sizes_mb.java_jar} MB
            </p>
            <div className="mt-4 space-y-3">
              {ENGINE_SERIES.map((series) => {
                const rss = report.engines[series.key].replays[replay.id].peak_rss_mb;
                const pct = (rss / maxRss) * 100;
                return (
                  <div key={series.key}>
                    <div className="flex items-center justify-between text-xs">
                      <span className="font-medium text-zinc-700">{series.shortLabel}</span>
                      <span className="font-mono font-medium text-zinc-900 tabular-nums">
                        {rss.toFixed(1)} MB
                      </span>
                    </div>
                    <div className="mt-1.5 h-2.5 w-full overflow-hidden rounded-xs bg-zinc-100">
                      <div
                        className={`h-full rounded-xs ${series.barClass}`}
                        style={{ width: `${Math.max(pct, 3)}%` }}
                      />
                    </div>
                  </div>
                );
              })}
            </div>
          </div>
        </section>
      </div>

      {/* Full numerical comparison table */}
      <section className="overflow-hidden rounded-lg border border-zinc-200 bg-white">
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-zinc-200 px-6 py-4">
          <div>
            <h2 className="text-base font-semibold text-zinc-900">Complete /blob Benchmark Matrix</h2>
            <p className="text-xs text-zinc-500">
              Match {replay.id} · Patch {replay.patch} (Build {replay.build}) · CLI <span className="font-mono">-blob</span> mean: Haste{' '}
              <span className="font-mono text-zinc-700 tabular-nums">{hasteCli.mean_ms.toLocaleString()} ms</span> · source2-demo{' '}
              <span className="font-mono text-zinc-700 tabular-nums">{rustCli.mean_ms.toLocaleString()} ms</span> · Go{' '}
              <span className="font-mono text-zinc-700 tabular-nums">{goCli.mean_ms.toLocaleString()} ms</span>
            </p>
          </div>
          <button
            type="button"
            onClick={onRunLive}
            disabled={isRunningLive}
            className="inline-flex items-center gap-1.5 whitespace-nowrap shrink-0 rounded-md border border-zinc-200 bg-zinc-50 px-3 py-1.5 text-xs font-medium text-zinc-700 hover:bg-zinc-100 disabled:opacity-50 cursor-pointer"
          >
            <Play className="h-3.5 w-3.5" />
            Re-run Live on Match {replay.id}
          </button>
        </div>
        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead>
              <tr className="border-b border-zinc-200 bg-zinc-50 text-xs font-medium text-zinc-500">
                <th className="px-6 py-3">Engine Configuration</th>
                <th className="px-4 py-3 text-right">Boot</th>
                <th className="px-4 py-3 text-right">Cold /blob</th>
                <th className="px-4 py-3 text-right">Warm Mean</th>
                <th className="px-4 py-3 text-right">Warm Median</th>
                <th className="px-4 py-3 text-right">Throughput</th>
                <th className="px-4 py-3 text-right">Blob Size</th>
                <th className="px-6 py-3 text-right">Peak RSS</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-zinc-100 font-mono text-xs tabular-nums">
              {ENGINE_SERIES.map((series) => {
                const eng = report.engines[series.key];
                const st = eng.replays[replay.id];
                const isBest = series.key === fastest.key;
                return (
                  <tr
                    key={series.key}
                    className={isBest ? 'bg-emerald-50/40 hover:bg-emerald-50/70' : 'hover:bg-zinc-50'}
                  >
                    <td className="px-6 py-3.5 font-sans">
                      <div className="font-medium text-zinc-900">{series.shortLabel}</div>
                      <div className="text-xs text-zinc-500">{series.detail}</div>
                    </td>
                    <td className="px-4 py-3.5 text-right text-zinc-700">
                      {eng.startup_ms.toFixed(1)} ms
                    </td>
                    <td className="px-4 py-3.5 text-right text-zinc-700">
                      {st.cold_ms.toLocaleString()} ms
                    </td>
                    <td className="px-4 py-3.5 text-right font-semibold text-zinc-900">
                      {st.warm_mean_ms.toLocaleString()} ms
                    </td>
                    <td className="px-4 py-3.5 text-right text-zinc-600">
                      {st.warm_median_ms.toLocaleString()} ms
                    </td>
                    <td className="px-4 py-3.5 text-right text-zinc-900">
                      {st.throughput_mb_s.toFixed(2)} MB/s
                    </td>
                    <td className="px-4 py-3.5 text-right text-zinc-600">
                      {st.blob_bytes.toLocaleString()} B
                    </td>
                    <td className="px-6 py-3.5 text-right text-zinc-900">
                      {st.peak_rss_mb.toFixed(1)} MB
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      </section>

      {/* Engineering takeaways */}
      <section className="grid grid-cols-1 gap-6 lg:grid-cols-3">
        <div className="rounded-lg border border-zinc-200 bg-white p-5">
          <h3 className="text-sm font-semibold text-zinc-900">01. Rust blukai/haste Sweeps Speed &amp; Memory Across All 3 Replays</h3>
          <p className="mt-2 text-sm leading-relaxed text-zinc-600">
            Streaming forward-only packet decode with pre-hashed <span className="font-mono text-xs text-zinc-800">u64</span> fxhash field keys puts{' '}
            <span className="font-mono text-xs text-zinc-800">blukai/haste</span> #1 on every match: <span className="font-mono text-xs text-zinc-800">658 ms</span> (2.48× vs Java), <span className="font-mono text-xs text-zinc-800">1,951 ms</span> (1.79× vs Java), and <span className="font-mono text-xs text-zinc-800">4,510 ms</span> on the 64-min Zstd match (1.93× vs Java, 1.69× vs Go Stream), using 42–67% less peak RSS in a 2.62 MB binary.
          </p>
        </div>

        <div className="rounded-lg border border-zinc-200 bg-white p-5">
          <h3 className="text-sm font-semibold text-zinc-900">02. Go 1.27.5 Stream vs Rust source2-demo Tradeoffs</h3>
          <p className="mt-2 text-sm leading-relaxed text-zinc-600">
            <span className="font-mono text-xs text-zinc-800">Go 1.27.5 (manta.NewStreamParser)</span> ranks #2 on both large Patch 7.39+/7.40+ replays (<span className="font-mono text-xs text-zinc-800">2,595 ms</span> and <span className="font-mono text-xs text-zinc-800">7,615 ms</span>), while Rust&apos;s{' '}
            <span className="font-mono text-xs text-zinc-800">source2-demo 0.6.2</span> preserves full entity serial handles for 98.7%–99.5% deep 630-field parity and exact Java byte counts on Patches 7.31 &amp; 7.39+.
          </p>
        </div>

        <div className="rounded-lg border border-zinc-200 bg-white p-5">
          <h3 className="text-sm font-semibold text-zinc-900">03. Magic-Byte Zstd Sniffing &amp; 100% 4-Way /blob Parity</h3>
          <p className="mt-2 text-sm leading-relaxed text-zinc-600">
            Match 9058656823 from <span className="font-mono text-xs text-zinc-800">odota/testfiles</span> carries a legacy <span className="font-mono text-xs text-zinc-800">.dem.bz2</span> extension while containing Zstandard frames. All four engines auto-detect compression via magic bytes and hit 31/31 (100.0%) headline /blob parity across all 3 replays.
          </p>
        </div>
      </section>
    </div>
  );
};
