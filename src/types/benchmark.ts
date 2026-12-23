export interface ReplayMeta {
  id: string;
  label: string;
  patch: string;
  build: number;
  size_bytes: number;
  size_mb: number;
  blob_bytes: number;
  duration_min: number;
  teamfights: number;
}

export interface EngineReplayStats {
  cold_ms: number;
  warm_runs_ms: number[];
  warm_mean_ms: number;
  warm_median_ms: number;
  warm_min_ms: number;
  warm_max_ms: number;
  throughput_mb_s: number;
  blob_bytes: number;
  peak_rss_mb: number;
}

export interface EngineResult {
  name: string;
  endpoint: string;
  startup_ms: number;
  peak_rss_mb: number;
  replays: Record<string, EngineReplayStats>;
}

export interface CliReplayStats {
  runs_ms: number[];
  mean_ms: number;
  min_ms: number;
  throughput_mb_s: number;
}

export interface CliEngineResult {
  name: string;
  replays: Record<string, CliReplayStats>;
}

export interface ParityMetricRow {
  key: string;
  label: string;
  category: 'top' | 'timeseries' | 'logs' | 'counters';
  java: number | string;
  go: number | string;
  rust: number | string;
  haste: number | string;
  exact_match: boolean;
}

export interface ParityReport {
  metrics_matched: number;
  metrics_total: number;
  metric_parity_pct: number;
  haste_exact_fields: number;
  rust_exact_fields: number;
  go_exact_fields: number;
  total_blob_fields: number;
  haste_field_parity_pct: number;
  rust_field_parity_pct: number;
  go_field_parity_pct: number;
  haste_differing_fields: string[];
  rust_differing_fields: string[];
  go_differing_fields: string[];
  java_blob_bytes: number;
  go_blob_bytes: number;
  rust_blob_bytes: number;
  haste_blob_bytes: number;
  rows: ParityMetricRow[];
}

export interface BenchmarkReport {
  generated_at: string;
  target_endpoint: string;
  environment: {
    cpu: string;
    cores: number;
    os: string;
    rust_version: string;
    haste_library: string;
    rust_library: string;
    go_version: string;
    go_library: string;
    java_version: string;
    java_library: string;
    warm_iterations: number;
    binary_sizes_mb: {
      rust_haste: number;
      rust: number;
      go: number;
      java_jar: number;
    };
  };
  replays: ReplayMeta[];
  engines: {
    rust_haste: EngineResult;
    rust_source2_demo: EngineResult;
    go_stream: EngineResult;
    go_buffer: EngineResult;
    java_filtered: EngineResult;
    java_unfiltered: EngineResult;
  };
  cli: {
    rust_haste: CliEngineResult;
    rust: CliEngineResult;
    go: CliEngineResult;
  };
  parity: Record<string, ParityReport>;
  capabilities?: {
    hasteBinaryAvailable: boolean;
    rustBinaryAvailable: boolean;
    goBinaryAvailable: boolean;
    javaJarAvailable: boolean;
    availableReplays: string[];
  };
}

export interface LiveEngineMetrics {
  startupMs: number;
  parseMs: number;
  blobBytes: number;
  teamfights: number;
  peakRssMb: number;
  throughputMbs: number;
}

export interface LiveBenchmarkRun {
  replayId: string;
  label: string;
  endpoint: string;
  timestamp: string;
  rustHaste: LiveEngineMetrics | null;
  rust: LiveEngineMetrics | null;
  goStream: LiveEngineMetrics;
  javaFiltered: LiveEngineMetrics | null;
}

export interface BlobPlayerSummary {
  slot: number;
  team: 'Radiant' | 'Dire';
  goldFinal: number;
  xpFinal: number;
  lhFinal: number;
  dnFinal: number;
  networthFinal: number;
  heroDamageFinal: number;
  kills: number;
  deaths: number;
  assists: number;
  obsPlaced: number;
  senPlaced: number;
  purchases: number;
  actionsTotal: number;
}

export interface BlobSummary {
  version: number;
  durationMin: number;
  radiantGoldAdv: number[];
  radiantXpAdv: number[];
  teamfightsCount: number;
  objectivesCount: number;
  chatCount: number;
  pausesCount: number;
  cosmeticsCount: number;
  players: BlobPlayerSummary[];
}

export interface LiveParseResult {
  source: string;
  engine: 'haste' | 'go' | 'rust';
  mode: 'stream' | 'buffer';
  format: 'blob' | 'ndjson';
  sizeBytes: number;
  wallMs: number;
  blobBytes: number;
  stats: {
    entries: number;
    game_build: number;
    final_tick: number;
    game_start_time: number;
    epilogue_seen: boolean;
    duration_ms: number;
    type_counts?: Record<string, number>;
  };
  blobSummary: BlobSummary | null;
  blobPreview: string | null;
  sampleEvents: Record<string, unknown>[];
}

export interface SourceFileInfo {
  path: string;
  repo: 'haste' | 'go' | 'rust';
  relPath: string;
  lines: number;
  bytes: number;
}
