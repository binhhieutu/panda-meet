const fs = require("fs");
const path = require("path");
const { execFileSync } = require("child_process");
const { performance } = require("perf_hooks");
const WebSocket = globalThis.WebSocket;

const API = "http://127.0.0.1:8080";
const WS_BASE = "ws://127.0.0.1:8080";
const RUN_ID = `ceiling-${Date.now()}`;
const WORKSPACE_ID = "11111111-1111-4111-8111-111111111111";
const PASSWORD = "PandaMeet123!";
const USERS = [
  ["alice", "alice@panda.test"],
  ["bob", "bob@panda.test"],
  ["charlie", "charlie@panda.test"],
  ["dana", "dana@panda.test"],
  ["erin", "erin@panda.test"],
];
const STOP_P99_MS = 10000;
const REQUEST_TIMEOUT_MS = 10000;
const MODE = process.env.CEILING_MODE || "all";
const outDir = path.join(process.cwd(), ".codex", "qa");
const COMPOSE_FILES = ["docker-compose.panda.yml", "docker-compose.codex-local.yml"].filter((file) =>
  fs.existsSync(path.join(process.cwd(), file)),
);
const COMPOSE_ARGS = COMPOSE_FILES.flatMap((file) => ["-f", file]);
fs.mkdirSync(outDir, { recursive: true });

function parseLevels(name, fallback) {
  const raw = process.env[name];
  if (!raw) return fallback;
  const levels = raw
    .split(",")
    .map((part) => Number.parseInt(part.trim(), 10))
    .filter((value) => Number.isFinite(value) && value > 0);
  return levels.length ? levels : fallback;
}

const READ_LEVELS = parseLevels("CEILING_READ_LEVELS", [100, 200, 400, 800, 1200, 1600]);
const LOGIN_LEVELS = parseLevels("CEILING_LOGIN_LEVELS", [50, 100, 200, 400, 800]);
const SEND_LEVELS = parseLevels("CEILING_SEND_LEVELS", [100, 200, 400, 800, 1200, 1600]);

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

function percentile(sorted, p) {
  if (!sorted.length) return 0;
  const idx = Math.min(sorted.length - 1, Math.ceil((p / 100) * sorted.length) - 1);
  return sorted[idx];
}

function round(n) {
  return Math.round(n * 100) / 100;
}

function summarize(name, results, extra = {}) {
  const ok = results.filter((r) => r.ok);
  const fail = results.length - ok.length;
  const durs = ok.map((r) => r.ms).sort((a, b) => a - b);
  const start = Math.min(...results.map((r) => r.start));
  const end = Math.max(...results.map((r) => r.end));
  const durationMs = Number.isFinite(start) && Number.isFinite(end) ? Math.max(1, end - start) : 0;
  const codes = {};
  const errors = {};

  for (const r of results) {
    if (r.status) codes[r.status] = (codes[r.status] || 0) + 1;
    if (!r.ok) {
      const key = r.error || `status:${r.status || "unknown"}`;
      errors[key] = (errors[key] || 0) + 1;
    }
  }

  return {
    name,
    requests: results.length,
    ok: ok.length,
    fail,
    durationMs: round(durationMs),
    rps: durationMs ? round((results.length * 1000) / durationMs) : 0,
    avgMs: durs.length ? round(durs.reduce((a, b) => a + b, 0) / durs.length) : 0,
    p50Ms: round(percentile(durs, 50)),
    p95Ms: round(percentile(durs, 95)),
    p99Ms: round(percentile(durs, 99)),
    maxMs: round(durs[durs.length - 1] || 0),
    statusCodes: codes,
    errors,
    ...extra,
  };
}

async function rpc(procPath, body, token, timeoutMs = REQUEST_TIMEOUT_MS) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(new Error("timeout")), timeoutMs);
  const start = performance.now();

  try {
    const res = await fetch(API + procPath, {
      method: "POST",
      headers: {
        "content-type": "application/json",
        ...(token ? { authorization: `Bearer ${token}` } : {}),
      },
      body: JSON.stringify(body || {}),
      signal: controller.signal,
    });
    const text = await res.text();
    let json = null;
    try {
      json = text ? JSON.parse(text) : null;
    } catch (_) {}
    const end = performance.now();

    if (!res.ok) {
      return {
        ok: false,
        status: res.status,
        body: text.slice(0, 300),
        error: (json && json.message) || text.slice(0, 80) || `HTTP ${res.status}`,
        ms: end - start,
        start,
        end,
      };
    }

    return { ok: true, status: res.status, data: json, ms: end - start, start, end };
  } catch (err) {
    const end = performance.now();
    return {
      ok: false,
      error: err && err.name === "AbortError" ? "timeout" : String((err && err.message) || err),
      ms: end - start,
      start,
      end,
    };
  } finally {
    clearTimeout(timer);
  }
}

async function pool(count, concurrency, fn) {
  const results = new Array(count);
  let next = 0;
  const workers = Array.from({ length: Math.min(concurrency, count) }, async () => {
    while (true) {
      const i = next++;
      if (i >= count) return;
      results[i] = await fn(i);
    }
  });
  await Promise.all(workers);
  return results;
}

function sh(cmd, args = []) {
  try {
    return execFileSync(cmd, args, {
      encoding: "utf8",
      stdio: ["ignore", "pipe", "pipe"],
      timeout: 5000,
    }).trim();
  } catch (err) {
    const stderr = err.stderr ? String(err.stderr).trim() : "";
    const stdout = err.stdout ? String(err.stdout).trim() : "";
    return `ERR ${err.status || ""} ${stderr || stdout || err.message}`.trim();
  }
}

function dockerCompose(args = []) {
  if (!COMPOSE_ARGS.length) return "ERR no compose files found";
  return sh("docker", ["compose", ...COMPOSE_ARGS, ...args]);
}

function dockerStatsSnapshot() {
  const raw = dockerCompose(["ps", "-q", "postgres", "redis"]);
  if (!raw || raw.startsWith("ERR")) return raw;

  const containerIds = raw.split(/\s+/).filter(Boolean);
  if (!containerIds.length) return "ERR no compose containers found for postgres redis";

  return sh("docker", ["stats", "--no-stream", ...containerIds]);
}

function dbStatsSnapshot() {
  const raw = sh("bash", [
    "-lc",
    "curl -sS --max-time 3 -w '\\nHTTP_STATUS:%{http_code}' http://127.0.0.1:8080/debug/dbstats 2>&1",
  ]);
  if (!raw || raw.startsWith("ERR")) return { ok: false, raw };

  const marker = "\nHTTP_STATUS:";
  const markerIndex = raw.lastIndexOf(marker);
  if (markerIndex === -1) return { ok: false, raw };

  const body = raw.slice(0, markerIndex);
  const status = Number.parseInt(raw.slice(markerIndex + marker.length), 10);
  if (!Number.isFinite(status)) return { ok: false, raw };
  if (status < 200 || status >= 300) {
    return { ok: false, status, raw: body.slice(0, 500) };
  }

  try {
    return { ok: true, status, data: JSON.parse(body) };
  } catch (err) {
    return { ok: false, status, raw: body.slice(0, 500), error: String((err && err.message) || err) };
  }
}

function snapshot(label) {
  const apiPid = sh("bash", ["-lc", "lsof -tiTCP:8080 -sTCP:LISTEN | head -1"]);
  const apiPs =
    apiPid && !apiPid.startsWith("ERR")
      ? sh("ps", ["-o", "pid,%cpu,%mem,rss,vsz,command", "-p", apiPid])
      : apiPid;
  const dockerStats = dockerStatsSnapshot();
  const pgActivity = dockerCompose([
    "exec",
    "-T",
    "postgres",
    "psql",
    "-U",
    "postgres",
    "-d",
    "panda_meet",
    "-Atc",
    "select count(*), count(*) filter (where state='active') from pg_stat_activity where datname='panda_meet';",
  ]);
  const health = sh("bash", [
    "-lc",
    "printf ready=; curl -fsS --max-time 3 http://127.0.0.1:8080/readyz; printf ' health='; curl -fsS --max-time 3 http://127.0.0.1:8080/healthz",
  ]);
  const dbStats = dbStatsSnapshot();
  return { label, at: new Date().toISOString(), apiPs, dockerStats, pgActivity, health, dbStats };
}

async function healthOk() {
  const [ready, health] = await Promise.all([
    fetch(API + "/readyz").then((r) => r.ok).catch(() => false),
    fetch(API + "/healthz").then((r) => r.ok).catch(() => false),
  ]);
  return ready && health;
}

async function login(email) {
  const res = await rpc("/panda.meet.v1.AuthService/Login", {
    workspaceId: WORKSPACE_ID,
    email,
    password: PASSWORD,
  });
  if (!res.ok || !res.data || !res.data.session || !res.data.session.accessToken) {
    throw new Error(`login failed ${email}: ${res.error || res.status}`);
  }
  return res.data.session;
}

async function openSocket(label, token, roomId) {
  return new Promise((resolve) => {
    const state = {
      label,
      opened: false,
      events: 0,
      messages: 0,
      targetRoomMessages: 0,
      errors: 0,
      closed: false,
    };
    const ws = new WebSocket(`${WS_BASE}/ws?token=${encodeURIComponent(token)}`);
    const timeout = setTimeout(() => resolve({ ws, state }), 3000);

    ws.addEventListener("open", () => {
      state.opened = true;
      clearTimeout(timeout);
      resolve({ ws, state });
    });
    ws.addEventListener("message", (event) => {
      state.events++;
      try {
        const evt = JSON.parse(String(event.data));
        if (evt.type === "message.created") {
          state.messages++;
          if (evt.message && evt.message.roomId === roomId) state.targetRoomMessages++;
        }
      } catch (_) {
        state.errors++;
      }
    });
    ws.addEventListener("error", () => {
      state.errors++;
    });
    ws.addEventListener("close", () => {
      state.closed = true;
    });
  });
}

async function runRamp(report, name, levels, makeCount, fn) {
  for (const concurrency of levels) {
    const count = makeCount(concurrency);
    report.snapshots.push(snapshot(`${name}:before:c${concurrency}`));
    const results = await pool(count, concurrency, fn);
    const phase = summarize(`${name}-c${concurrency}`, results, {
      concurrency,
      plannedRequests: count,
    });
    report.phases.push(phase);
    report.snapshots.push(snapshot(`${name}:after:c${concurrency}`));
    console.log(
      `${phase.name}: ok=${phase.ok}/${phase.requests} fail=${phase.fail} rps=${phase.rps} p95=${phase.p95Ms}ms p99=${phase.p99Ms}ms max=${phase.maxMs}ms`,
    );

    const healthy = await healthOk();
    phase.healthAfter = healthy;
    if (!healthy || phase.fail > 0 || phase.p99Ms >= STOP_P99_MS) {
      phase.stopReason = !healthy
        ? "health-failed"
        : phase.fail > 0
          ? "request-failures"
          : "p99-threshold";
      report.stop = { phase: phase.name, reason: phase.stopReason };
      return false;
    }
    await sleep(500);
  }
  return true;
}

async function main() {
  const report = {
    runId: RUN_ID,
    target: { api: API, wsBase: WS_BASE, workspaceId: WORKSPACE_ID },
    limits: { requestTimeoutMs: REQUEST_TIMEOUT_MS, stopP99Ms: STOP_P99_MS, mode: MODE },
    phases: [],
    snapshots: [],
    stop: null,
    errors: [],
    generatedAt: null,
  };

  report.snapshots.push(snapshot("start"));

  const sessions = {};
  for (const [label, email] of USERS) sessions[label] = await login(email);
  const labels = Object.keys(sessions);
  const tokens = labels.map((label) => sessions[label].accessToken);
  report.phases.push({ name: "base-logins", users: labels.length, ok: labels.length, fail: 0 });

  let cont = await runRamp(report, "read-rpc", READ_LEVELS, (c) => c * 8, (i) => {
    const token = tokens[i % tokens.length];
    const proc =
      i % 2 === 0
        ? "/panda.meet.v1.MemberService/ListMembers"
        : "/panda.meet.v1.RoomService/ListRooms";
    return rpc(proc, {}, token);
  });

  if (cont && MODE !== "read-only") {
    cont = await runRamp(report, "login", LOGIN_LEVELS, (c) => c * 5, (i) => {
      const [, email] = USERS[i % USERS.length];
      return rpc("/panda.meet.v1.AuthService/Login", {
        workspaceId: WORKSPACE_ID,
        email,
        password: PASSWORD,
      });
    });
  }

  let roomId = null;
  let sockets = [];
  if (cont && MODE !== "read-only" && MODE !== "read-login") {
    const memberIds = labels
      .filter((label) => label !== "alice")
      .map((label) => sessions[label].user.id);
    const create = await rpc(
      "/panda.meet.v1.RoomService/CreateGroupRoom",
      { name: `Ceiling ${RUN_ID}`, memberUserIds: memberIds },
      sessions.alice.accessToken,
    );
    if (!create.ok) throw new Error(`create room failed: ${create.error || create.status}`);
    roomId = create.data.room.id;
    sockets = await Promise.all(labels.map((label) => openSocket(label, sessions[label].accessToken, roomId)));
    await sleep(1000);
    report.phases.push({ name: "ws-open", roomId, sockets: sockets.map((s) => s.state) });

    cont = await runRamp(report, "send-message", SEND_LEVELS, (c) => c * 8, (i) => {
      const label = labels[i % labels.length];
      return rpc(
        "/panda.meet.v1.ChatService/SendMessage",
        { roomId, body: `${RUN_ID} msg ${i}` },
        sessions[label].accessToken,
      );
    });
  }

  if (sockets.length) {
    await sleep(8000);
    report.phases.push({
      name: "websocket-fanout-final",
      roomId,
      sockets: sockets.map((s) => s.state),
      expectedTargetMessagesIfAllSendPhasesPassed: report.phases
        .filter((p) => p.name.startsWith("send-message") && p.fail === 0)
        .reduce((sum, p) => sum + p.requests, 0),
    });
    for (const { ws } of sockets) {
      try {
        ws.close();
      } catch (_) {}
    }
  }

  report.snapshots.push(snapshot("final"));
  report.generatedAt = new Date().toISOString();
  report.status = report.stop ? "STOPPED_AT_CEILING" : "NO_CEILING_FOUND_WITHIN_LIMITS";
  const out = path.join(outDir, `${RUN_ID}-report.json`);
  fs.writeFileSync(out, JSON.stringify(report, null, 2));
  console.log(`REPORT ${out}`);
}

main().catch((err) => {
  const out = path.join(outDir, `${RUN_ID}-error.json`);
  fs.writeFileSync(
    out,
    JSON.stringify({ runId: RUN_ID, error: String((err && err.stack) || err), at: new Date().toISOString() }, null, 2),
  );
  console.error(`ERROR_REPORT ${out}`);
  console.error((err && err.stack) || err);
  process.exit(1);
});
