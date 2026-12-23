import express from 'express';
import http from 'http';
import fs from 'fs';
import os from 'os';
import path from 'path';
import crypto from 'crypto';
import { execFile, spawn } from 'child_process';
import { promisify } from 'util';
import { fileURLToPath } from 'url';

const execFileAsync = promisify(execFile);
const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

const PORT = 3000;
const GO_PARSER_ROOT = path.resolve(__dirname, 'go-parser');
const RUST_PARSER_ROOT = path.resolve(__dirname, 'rust-parser');
const RUST_HASTE_ROOT = path.resolve(__dirname, 'rust-haste-parser');
const GO_BIN = path.resolve(GO_PARSER_ROOT, 'bin', 'odota-parser');
const RUST_BIN = path.resolve(RUST_PARSER_ROOT, 'bin', 'odota-parser-rs');
const HASTE_BIN = path.resolve(RUST_HASTE_ROOT, 'bin', 'odota-parser-haste');
const RESULTS_JSON = path.resolve(GO_PARSER_ROOT, 'bench', 'results.json');
const JAVA_BIN = '/tmp/toolchains/jdk/bin/java';
const JAVA_JAR = '/tmp/ref/odota-parser/target/stats-0.1.0.jar';

const ALLOWED_REPLAYS: Record<string, { id: string; path: string; label: string }> = {
  '6492864631': {
    id: '6492864631',
    path: '/tmp/replays/6492864631.dem',
    label: 'Match 6492864631 (Patch 7.31, Build 5227)',
  },
  '8552595443': {
    id: '8552595443',
    path: '/tmp/replays/8552595443.dem',
    label: 'Match 8552595443 (Patch 7.39+, Build 6601)',
  },
  '9058656823': {
    id: '9058656823',
    path: '/tmp/replays/9058656823_2141669421.dem.bz2',
    label: 'Match 9058656823 (odota/testfiles, Zstd .dem.bz2, Build 6966)',
  },
};

interface AllowedSourceEntry {
  id: string;
  repo: 'haste' | 'go' | 'rust';
  root: string;
  relPath: string;
}

const ALLOWED_SOURCE_ENTRIES: AllowedSourceEntry[] = [
  // Rust (blukai/haste)
  { id: 'rust-haste-parser/Cargo.toml', repo: 'haste', root: RUST_HASTE_ROOT, relPath: 'Cargo.toml' },
  { id: 'rust-haste-parser/src/main.rs', repo: 'haste', root: RUST_HASTE_ROOT, relPath: 'src/main.rs' },
  { id: 'rust-haste-parser/src/parser.rs', repo: 'haste', root: RUST_HASTE_ROOT, relPath: 'src/parser.rs' },
  { id: 'rust-haste-parser/src/stream.rs', repo: 'haste', root: RUST_HASTE_ROOT, relPath: 'src/stream.rs' },
  { id: 'rust-haste-parser/src/blob.rs', repo: 'haste', root: RUST_HASTE_ROOT, relPath: 'src/blob.rs' },
  { id: 'rust-haste-parser/src/entry.rs', repo: 'haste', root: RUST_HASTE_ROOT, relPath: 'src/entry.rs' },
  { id: 'rust-haste-parser/src/wards.rs', repo: 'haste', root: RUST_HASTE_ROOT, relPath: 'src/wards.rs' },
  { id: 'rust-haste-parser/src/visitors.rs', repo: 'haste', root: RUST_HASTE_ROOT, relPath: 'src/visitors.rs' },
  { id: 'rust-haste-parser/src/decompress.rs', repo: 'haste', root: RUST_HASTE_ROOT, relPath: 'src/decompress.rs' },
  // Rust (source2-demo 0.6.2)
  { id: 'rust-parser/Cargo.toml', repo: 'rust', root: RUST_PARSER_ROOT, relPath: 'Cargo.toml' },
  { id: 'rust-parser/src/main.rs', repo: 'rust', root: RUST_PARSER_ROOT, relPath: 'src/main.rs' },
  { id: 'rust-parser/src/blob.rs', repo: 'rust', root: RUST_PARSER_ROOT, relPath: 'src/blob.rs' },
  { id: 'rust-parser/src/parser.rs', repo: 'rust', root: RUST_PARSER_ROOT, relPath: 'src/parser.rs' },
  { id: 'rust-parser/src/entry.rs', repo: 'rust', root: RUST_PARSER_ROOT, relPath: 'src/entry.rs' },
  { id: 'rust-parser/src/wards.rs', repo: 'rust', root: RUST_PARSER_ROOT, relPath: 'src/wards.rs' },
  { id: 'rust-parser/src/visitors.rs', repo: 'rust', root: RUST_PARSER_ROOT, relPath: 'src/visitors.rs' },
  { id: 'rust-parser/src/decompress.rs', repo: 'rust', root: RUST_PARSER_ROOT, relPath: 'src/decompress.rs' },
  // Go 1.27.5 (dotabuff/manta)
  { id: 'go-parser/go.mod', repo: 'go', root: GO_PARSER_ROOT, relPath: 'go.mod' },
  { id: 'go-parser/cmd/odota-parser/main.go', repo: 'go', root: GO_PARSER_ROOT, relPath: 'cmd/odota-parser/main.go' },
  { id: 'go-parser/pkg/parser/blob.go', repo: 'go', root: GO_PARSER_ROOT, relPath: 'pkg/parser/blob.go' },
  { id: 'go-parser/pkg/parser/parser.go', repo: 'go', root: GO_PARSER_ROOT, relPath: 'pkg/parser/parser.go' },
  { id: 'go-parser/pkg/parser/entry.go', repo: 'go', root: GO_PARSER_ROOT, relPath: 'pkg/parser/entry.go' },
  { id: 'go-parser/pkg/parser/json_fast.go', repo: 'go', root: GO_PARSER_ROOT, relPath: 'pkg/parser/json_fast.go' },
  { id: 'go-parser/pkg/parser/wards.go', repo: 'go', root: GO_PARSER_ROOT, relPath: 'pkg/parser/wards.go' },
  { id: 'go-parser/pkg/parser/visitors.go', repo: 'go', root: GO_PARSER_ROOT, relPath: 'pkg/parser/visitors.go' },
  { id: 'go-parser/pkg/parser/decompress.go', repo: 'go', root: GO_PARSER_ROOT, relPath: 'pkg/parser/decompress.go' },
  { id: 'go-parser/pkg/parser/parser_test.go', repo: 'go', root: GO_PARSER_ROOT, relPath: 'pkg/parser/parser_test.go' },
  { id: 'go-parser/bench/run_benchmark.py', repo: 'go', root: GO_PARSER_ROOT, relPath: 'bench/run_benchmark.py' },
];

const ALLOWED_SOURCE_MAP = new Map<string, AllowedSourceEntry>(
  ALLOWED_SOURCE_ENTRIES.map((e) => [e.id, e])
);

let liveBenchLock = false;

function readVmHwmMb(pid: number): number {
  try {
    const content = fs.readFileSync(`/proc/${pid}/status`, 'utf8');
    const match = content.match(/^VmHWM:\s+(\d+)\s+kB/m);
    if (match) {
      return Math.round((parseInt(match[1], 10) / 1024) * 100) / 100;
    }
  } catch {
    // Process may have exited or /proc unavailable
  }
  return 0;
}

function summarizeBlob(rawJson: string) {
  const blob = JSON.parse(rawJson) as Record<string, unknown>;
  const playersRaw = Array.isArray(blob.players) ? (blob.players as Record<string, unknown>[]) : [];
  const lastNum = (arr: unknown): number =>
    Array.isArray(arr) && arr.length > 0 && typeof arr[arr.length - 1] === 'number'
      ? (arr[arr.length - 1] as number)
      : 0;
  const arrLen = (arr: unknown): number => (Array.isArray(arr) ? arr.length : 0);
  const sumMap = (obj: unknown): number => {
    if (!obj || typeof obj !== 'object') return 0;
    let total = 0;
    for (const v of Object.values(obj as Record<string, unknown>)) {
      if (typeof v === 'number') total += v;
    }
    return total;
  };

  const players = playersRaw.map((p, idx) => ({
    slot: idx,
    team: idx < 5 ? 'Radiant' : 'Dire',
    goldFinal: lastNum(p.gold_t),
    xpFinal: lastNum(p.xp_t),
    lhFinal: lastNum(p.lh_t),
    dnFinal: lastNum(p.dn_t),
    networthFinal: lastNum(p.networth_t),
    heroDamageFinal: lastNum(p.hero_damage_t),
    kills: arrLen(p.kills_log),
    deaths: arrLen(p.deaths_log),
    assists: arrLen(p.assists_log),
    obsPlaced: arrLen(p.obs_log),
    senPlaced: arrLen(p.sen_log),
    purchases: arrLen(p.purchase_log),
    actionsTotal: sumMap(p.actions),
  }));

  const radiantGoldAdv = Array.isArray(blob.radiant_gold_adv)
    ? (blob.radiant_gold_adv as number[])
    : [];
  const radiantXpAdv = Array.isArray(blob.radiant_xp_adv)
    ? (blob.radiant_xp_adv as number[])
    : [];
  const teamfights = Array.isArray(blob.teamfights) ? blob.teamfights : [];
  const objectives = Array.isArray(blob.objectives) ? blob.objectives : [];
  const chat = Array.isArray(blob.chat) ? blob.chat : [];
  const pauses = Array.isArray(blob.pauses) ? blob.pauses : [];
  const cosmetics =
    blob.cosmetics && typeof blob.cosmetics === 'object'
      ? Object.keys(blob.cosmetics as Record<string, unknown>).length
      : 0;

  const previewObj = {
    version: blob.version,
    radiant_gold_adv: radiantGoldAdv,
    radiant_xp_adv: radiantXpAdv,
    teamfights_count: teamfights.length,
    first_teamfight: teamfights[0] ?? null,
    objectives_sample: objectives.slice(0, 6),
    chat_sample: chat.slice(0, 6),
    pauses,
    cosmetics_count: cosmetics,
    player_0_keys: playersRaw[0] ? Object.keys(playersRaw[0]) : [],
  };

  return {
    blobSummary: {
      version: typeof blob.version === 'number' ? blob.version : 22,
      durationMin: radiantGoldAdv.length,
      radiantGoldAdv,
      radiantXpAdv,
      teamfightsCount: teamfights.length,
      objectivesCount: objectives.length,
      chatCount: chat.length,
      pausesCount: pauses.length,
      cosmeticsCount: cosmetics,
      players,
    },
    blobPreview: JSON.stringify(previewObj, null, 2),
  };
}

async function runParserFile(
  engine: 'haste' | 'go' | 'rust',
  filePath: string,
  mode: 'stream' | 'buffer',
  format: 'blob' | 'ndjson'
) {
  const bin = engine === 'haste' ? HASTE_BIN : engine === 'rust' ? RUST_BIN : GO_BIN;
  const ext = format === 'blob' ? 'json' : 'ndjson';
  const tmpOut = path.join(os.tmpdir(), `odota-${engine}-${crypto.randomBytes(8).toString('hex')}.${ext}`);
  const t0 = performance.now();

  try {
    const args = ['-file', filePath, '-out', tmpOut, '-mode', mode, '-stats'];
    if (format === 'blob') {
      args.push('-blob');
    }
    const { stderr } = await execFileAsync(bin, args, {
      maxBuffer: 8 * 1024 * 1024,
      timeout: 120_000,
    });
    const wallMs = Math.round((performance.now() - t0) * 10) / 10;
    const statsLine = stderr.trim().split('\n').pop() || '{}';
    const stats = JSON.parse(statsLine);

    if (format === 'blob') {
      const raw = fs.readFileSync(tmpOut, 'utf8');
      const blobBytes = Buffer.byteLength(raw, 'utf8');
      const { blobSummary, blobPreview } = summarizeBlob(raw);
      return {
        wallMs,
        stats,
        blobBytes,
        blobSummary,
        blobPreview,
        sampleEvents: [] as Record<string, unknown>[],
      };
    }

    const sampleEvents: Record<string, unknown>[] = [];
    let outputBytes = 0;
    if (fs.existsSync(tmpOut)) {
      outputBytes = fs.statSync(tmpOut).size;
      const fd = fs.openSync(tmpOut, 'r');
      const chunk = Buffer.alloc(1024 * 1024);
      const bytesRead = fs.readSync(fd, chunk, 0, chunk.length, 0);
      fs.closeSync(fd);
      const lines = chunk.subarray(0, bytesRead).toString('utf8').split('\n');
      const seenTypes = new Map<string, number>();
      for (const line of lines) {
        if (!line.startsWith('{') || !line.endsWith('}')) continue;
        try {
          const obj = JSON.parse(line) as Record<string, unknown>;
          const t = String(obj.type || '');
          const count = seenTypes.get(t) || 0;
          if (count < 8 && sampleEvents.length < 120) {
            sampleEvents.push(obj);
            seenTypes.set(t, count + 1);
          }
        } catch {
          // Ignore partial trailing line
        }
      }
    }

    return {
      wallMs,
      stats,
      blobBytes: outputBytes,
      blobSummary: null,
      blobPreview: null,
      sampleEvents,
    };
  } finally {
    if (fs.existsSync(tmpOut)) {
      try {
        fs.unlinkSync(tmpOut);
      } catch {
        // Ignore cleanup failure
      }
    }
  }
}

async function startLoopbackReplayServer(
  _replayId: string,
  replayPath: string
): Promise<{ server: http.Server; replayUrl: string; sizeBytes: number }> {
  const sizeBytes = fs.statSync(replayPath).size;
  const expectedPath = `/${path.basename(replayPath)}`;

  const server = http.createServer((req, res) => {
    if (req.method !== 'GET' || req.url !== expectedPath) {
      res.writeHead(404);
      res.end('Not Found');
      return;
    }
    res.writeHead(200, {
      'Content-Type': 'application/octet-stream',
      'Content-Length': String(sizeBytes),
    });
    fs.createReadStream(replayPath).pipe(res);
  });

  await new Promise<void>((resolve, reject) => {
    server.once('error', reject);
    server.listen(0, '127.0.0.1', () => resolve());
  });

  const addr = server.address();
  if (!addr || typeof addr === 'string') {
    server.close();
    throw new Error('Failed to bind ephemeral loopback replay server');
  }

  return {
    server,
    replayUrl: `http://127.0.0.1:${addr.port}${expectedPath}`,
    sizeBytes,
  };
}

async function runHttpBlobBenchmark(
  bin: string,
  args: string[],
  env: NodeJS.ProcessEnv,
  port: number,
  replayUrl: string,
  sizeBytes: number
): Promise<{
  startupMs: number;
  parseMs: number;
  blobBytes: number;
  teamfights: number;
  peakRssMb: number;
  throughputMbs: number;
}> {
  const sizeMb = sizeBytes / (1024 * 1024);
  const proc = spawn(bin, args, { env, stdio: 'ignore' });
  const bootStart = performance.now();

  try {
    let healthy = false;
    while (performance.now() - bootStart < 15_000) {
      try {
        const res = await fetch(`http://127.0.0.1:${port}/healthz`);
        if (res.ok) {
          healthy = true;
          break;
        }
      } catch {
        await new Promise((r) => setTimeout(r, 30));
      }
    }
    if (!healthy) {
      throw new Error(`Engine on port ${port} did not become healthy`);
    }
    const startupMs = Math.round((performance.now() - bootStart) * 10) / 10;

    const parseStart = performance.now();
    const res = await fetch(
      `http://127.0.0.1:${port}/blob?replay_url=${encodeURIComponent(replayUrl)}`
    );
    if (!res.ok) {
      const errText = await res.text().catch(() => '');
      throw new Error(`HTTP ${res.status} on /blob: ${errText.slice(0, 120)}`);
    }
    const buf = Buffer.from(await res.arrayBuffer());
    const parseMs = Math.round((performance.now() - parseStart) * 10) / 10;
    const peakRssMb = proc.pid ? readVmHwmMb(proc.pid) : 0;

    const parsed = JSON.parse(buf.toString('utf8')) as { teamfights?: unknown[] };
    const teamfights = Array.isArray(parsed.teamfights) ? parsed.teamfights.length : 0;
    const throughputMbs = Math.round((sizeMb / (parseMs / 1000)) * 100) / 100;

    return {
      startupMs,
      parseMs,
      blobBytes: buf.length,
      teamfights,
      peakRssMb,
      throughputMbs,
    };
  } finally {
    proc.kill('SIGTERM');
    await new Promise((r) => setTimeout(r, 150));
    if (!proc.killed) {
      proc.kill('SIGKILL');
    }
  }
}

async function startServer() {
  for (const bin of [HASTE_BIN, RUST_BIN, GO_BIN]) {
    try {
      if (fs.existsSync(bin)) {
        fs.chmodSync(bin, 0o755);
      }
    } catch {
      // Ignore chmod error on read-only mount
    }
  }

  const app = express();
  app.use(express.json({ limit: '1mb' }));

  app.get('/api/results', (_req, res) => {
    try {
      const raw = fs.readFileSync(RESULTS_JSON, 'utf8');
      const data = JSON.parse(raw);
      res.json({
        ...data,
        capabilities: {
          hasteBinaryAvailable: fs.existsSync(HASTE_BIN),
          rustBinaryAvailable: fs.existsSync(RUST_BIN),
          goBinaryAvailable: fs.existsSync(GO_BIN),
          javaJarAvailable: fs.existsSync(JAVA_BIN) && fs.existsSync(JAVA_JAR),
          availableReplays: Object.values(ALLOWED_REPLAYS)
            .filter((r) => fs.existsSync(r.path))
            .map((r) => r.id),
        },
      });
    } catch (err) {
      res.status(500).json({ error: `Unable to load benchmark results: ${(err as Error).message}` });
    }
  });

  app.get('/api/source/list', (_req, res) => {
    const files = ALLOWED_SOURCE_ENTRIES.map((entry) => {
      const full = path.resolve(entry.root, entry.relPath);
      if (!full.startsWith(entry.root + path.sep) || !fs.existsSync(full)) {
        return null;
      }
      const content = fs.readFileSync(full, 'utf8');
      return {
        path: entry.id,
        repo: entry.repo,
        relPath: entry.relPath,
        lines: content.split('\n').length,
        bytes: Buffer.byteLength(content, 'utf8'),
      };
    }).filter(Boolean);
    res.json({ files });
  });

  app.get('/api/source/file', (req, res) => {
    const id = typeof req.query.path === 'string' ? req.query.path : '';
    const entry = ALLOWED_SOURCE_MAP.get(id);
    if (!entry) {
      res.status(400).json({ error: 'File path is not in the allowlisted Go/Rust parser repositories' });
      return;
    }
    const resolved = path.resolve(entry.root, entry.relPath);
    if (!resolved.startsWith(entry.root + path.sep) || !fs.existsSync(resolved)) {
      res.status(404).json({ error: 'Source file not found' });
      return;
    }
    const content = fs.readFileSync(resolved, 'utf8');
    res.json({
      path: entry.id,
      repo: entry.repo,
      relPath: entry.relPath,
      content,
      lines: content.split('\n').length,
    });
  });

  app.post('/api/parse/sample', async (req, res) => {
    const replayId = typeof req.body?.replayId === 'string' ? req.body.replayId : '';
    const engine: 'haste' | 'rust' | 'go' =
      req.body?.engine === 'haste' ? 'haste' : req.body?.engine === 'rust' ? 'rust' : 'go';
    const mode = req.body?.mode === 'buffer' ? 'buffer' : 'stream';
    const format = req.body?.format === 'ndjson' ? 'ndjson' : 'blob';
    const replay = ALLOWED_REPLAYS[replayId];
    if (!replay || !fs.existsSync(replay.path)) {
      res.status(400).json({ error: 'Requested sample replay is unavailable on disk' });
      return;
    }
    const targetBin = engine === 'haste' ? HASTE_BIN : engine === 'rust' ? RUST_BIN : GO_BIN;
    if (!fs.existsSync(targetBin)) {
      res.status(503).json({ error: `Compiled ${engine} binary not found` });
      return;
    }
    try {
      const stat = fs.statSync(replay.path);
      const effectiveMode = engine === 'haste' ? 'stream' : engine === 'rust' ? 'buffer' : mode;
      const result = await runParserFile(engine, replay.path, effectiveMode, format);
      res.json({
        source: replay.label,
        engine,
        mode: effectiveMode,
        format,
        sizeBytes: stat.size,
        wallMs: result.wallMs,
        stats: result.stats,
        blobBytes: result.blobBytes,
        blobSummary: result.blobSummary,
        blobPreview: result.blobPreview,
        sampleEvents: result.sampleEvents,
      });
    } catch (err) {
      res.status(500).json({ error: `Parse failed: ${(err as Error).message}` });
    }
  });

  app.post(
    '/api/parse/upload',
    express.raw({ type: 'application/octet-stream', limit: '100mb' }),
    async (req, res) => {
      const engine: 'haste' | 'rust' | 'go' =
        req.query.engine === 'haste' ? 'haste' : req.query.engine === 'rust' ? 'rust' : 'go';
      const mode = req.query.mode === 'buffer' ? 'buffer' : 'stream';
      const format = req.query.format === 'ndjson' ? 'ndjson' : 'blob';
      const targetBin = engine === 'haste' ? HASTE_BIN : engine === 'rust' ? RUST_BIN : GO_BIN;
      if (!fs.existsSync(targetBin)) {
        res.status(503).json({ error: `Compiled ${engine} binary not found` });
        return;
      }
      const body = req.body as Buffer;
      if (!Buffer.isBuffer(body) || body.length < 16) {
        res.status(400).json({ error: 'Upload a valid Dota 2 .dem, .dem.bz2, or .dem.zst replay file' });
        return;
      }
      const tmpIn = path.join(os.tmpdir(), `odota-upload-${crypto.randomBytes(8).toString('hex')}.dem`);
      try {
        fs.writeFileSync(tmpIn, body);
        const effectiveMode = engine === 'haste' ? 'stream' : engine === 'rust' ? 'buffer' : mode;
        const result = await runParserFile(engine, tmpIn, effectiveMode, format);
        res.json({
          source: 'Uploaded replay',
          engine,
          mode: effectiveMode,
          format,
          sizeBytes: body.length,
          wallMs: result.wallMs,
          stats: result.stats,
          blobBytes: result.blobBytes,
          blobSummary: result.blobSummary,
          blobPreview: result.blobPreview,
          sampleEvents: result.sampleEvents,
        });
      } catch (err) {
        res.status(500).json({ error: `Unable to parse uploaded replay: ${(err as Error).message}` });
      } finally {
        if (fs.existsSync(tmpIn)) {
          try {
            fs.unlinkSync(tmpIn);
          } catch {
            // Ignore cleanup failure
          }
        }
      }
    }
  );

  app.post('/api/benchmark/live', async (req, res) => {
    if (liveBenchLock) {
      res.status(429).json({ error: 'A live benchmark run is already in progress' });
      return;
    }
    const replayId = typeof req.body?.replayId === 'string' ? req.body.replayId : '6492864631';
    const replay = ALLOWED_REPLAYS[replayId];
    if (!replay || !fs.existsSync(replay.path)) {
      res.status(400).json({ error: 'Invalid or unavailable replay ID' });
      return;
    }
    if (!fs.existsSync(GO_BIN)) {
      res.status(503).json({ error: 'Go parser binary unavailable' });
      return;
    }

    liveBenchLock = true;
    let replaySrv: http.Server | null = null;
    try {
      const loopback = await startLoopbackReplayServer(replayId, replay.path);
      replaySrv = loopback.server;

      let rustHaste = null;
      if (fs.existsSync(HASTE_BIN)) {
        rustHaste = await runHttpBlobBenchmark(
          HASTE_BIN,
          ['-serve', '-port', '5629'],
          process.env,
          5629,
          loopback.replayUrl,
          loopback.sizeBytes
        );
      }

      let rust = null;
      if (fs.existsSync(RUST_BIN)) {
        rust = await runHttpBlobBenchmark(
          RUST_BIN,
          ['-serve', '-port', '5630'],
          process.env,
          5630,
          loopback.replayUrl,
          loopback.sizeBytes
        );
      }

      const goStream = await runHttpBlobBenchmark(
        GO_BIN,
        ['-serve', '-port', '5631', '-mode', 'stream'],
        { ...process.env, GOMEMLIMIT: '1400MiB' },
        5631,
        loopback.replayUrl,
        loopback.sizeBytes
      );

      let javaFiltered = null;
      if (fs.existsSync(JAVA_BIN) && fs.existsSync(JAVA_JAR)) {
        javaFiltered = await runHttpBlobBenchmark(
          JAVA_BIN,
          ['-Xmx1400m', '-jar', JAVA_JAR],
          { ...process.env, PORT: '5632' },
          5632,
          loopback.replayUrl,
          loopback.sizeBytes
        );
      }

      res.json({
        replayId,
        label: replay.label,
        endpoint: 'GET /blob?replay_url=...',
        timestamp: new Date().toISOString(),
        rustHaste,
        rust,
        goStream,
        javaFiltered,
      });
    } catch (err) {
      res.status(500).json({ error: `Live /blob benchmark failed: ${(err as Error).message}` });
    } finally {
      if (replaySrv) {
        replaySrv.close();
      }
      liveBenchLock = false;
    }
  });

  if (process.env.NODE_ENV !== 'production') {
    const { createServer: createViteServer } = await import('vite');
    const vite = await createViteServer({
      server: { middlewareMode: true },
      appType: 'spa',
    });
    app.use(vite.middlewares);
  } else {
    const distDir = path.resolve(__dirname, 'dist');
    app.use(express.static(distDir));
    app.get('*', (_req, res) => {
      res.sendFile(path.join(distDir, 'index.html'));
    });
  }

  app.listen(PORT, '0.0.0.0', () => {
    console.log(`odota/parser 4-Way /blob Benchmark Workbench running at http://0.0.0.0:${PORT}`);
  });
}

startServer();
