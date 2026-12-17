// Windows terminal benchmark. Requires Node.js 22+ and ttyd on PATH.
const { spawn, execFile } = require('node:child_process');
const fs = require('node:fs');
const net = require('node:net');
const path = require('node:path');
const { performance } = require('node:perf_hooks');
const { promisify } = require('node:util');

const exec = promisify(execFile);
const sleep = ms => new Promise(resolve => setTimeout(resolve, ms));
const markerFile = '.lazyopenspec-benchmark';
const interval = 400;
const startupMarker = 'Polling benchmark startup.';
const encoder = new TextEncoder();
const controlNames = ['quiet-a.md', 'quiet-b.md'];

const artifactPath = (root, change, file) => path.join(root, 'openspec', 'changes', change, file);

function createFixture(root) {
  const source = path.join(__dirname, '..', 'testdata', 'fixture', 'openspec');
  const read = rel => fs.readFileSync(path.join(source, rel));
  const write = (rel, content) => {
    const file = path.join(root, 'openspec', rel);
    fs.mkdirSync(path.dirname(file), { recursive: true });
    fs.writeFileSync(file, content);
  };
  fs.mkdirSync(root);
  const main = read('specs/user-auth/spec.md');
  const delta = read('changes/harden-session-security/specs/user-auth/spec.md');
  const proposal = read('changes/harden-session-security/proposal.md');
  const tasks = read('changes/harden-session-security/tasks.md');
  const pad = (n, width) => String(n).padStart(width, '0');
  for (let i = 0; i < 60; i++) write('specs/s-' + pad(i, 3) + '/spec.md', main);
  for (let i = 0; i < 650; i++) {
    const parent = i < 150 ? 'changes/' : 'changes/archive/2026-11-17-';
    const dir = parent + 'change-' + pad(i, 4);
    write(dir + '/proposal.md', proposal);
    write(dir + '/tasks.md', tasks);
    write(dir + '/.openspec.yaml', 'schema: spec-driven');
    write(dir + '/specs/s-' + pad(i % 60, 3) + '/spec.md', delta);
  }
  const old = new Date('2000-01-01T00:00:00Z');
  for (const name of controlNames) {
    write('changes/change-0001/' + name, '## Polling benchmark control\n');
    const file = artifactPath(root, 'change-0001', name);
    fs.utimesSync(file, old, old); // keep the control out of the first visible Activity rows
  }
  fs.writeFileSync(path.join(root, markerFile), '650 changes, 60 specs\n', { flag: 'wx' });
}

async function freePort() {
  return new Promise((resolve, reject) => {
    const server = net.createServer();
    server.on('error', reject);
    server.listen(0, '127.0.0.1', () => {
      const { port } = server.address();
      server.close(() => resolve(port));
    });
  });
}

async function processorTime(exe) {
  const shell = path.join(process.env.SystemRoot, 'System32', 'WindowsPowerShell', 'v1.0', 'powershell.exe');
  const capture = '$p = @(Get-Process -Name $env:BENCH_PROCESS -ErrorAction Stop); ' +
    'if ($p.Count -ne 1) { exit 2 }; [int64] $p[0].TotalProcessorTime.TotalMilliseconds';
  const { stdout } = await exec(shell, ['-NoProfile', '-NonInteractive', '-Command', capture], {
    windowsHide: true,
    env: { ...process.env, BENCH_PROCESS: path.basename(exe, '.exe') },
  });
  const cpu = Number(stdout.trim());
  if (!stdout.trim() || !Number.isFinite(cpu)) throw new Error('Unusable CPU sample');
  return { cpu, at: performance.now() };
}

async function withTimeout(promise, ms, message) {
  let timer;
  try {
    return await Promise.race([
      promise,
      new Promise((_, reject) => { timer = setTimeout(() => reject(new Error(message)), ms); }),
    ]);
  } finally {
    clearTimeout(timer);
  }
}

async function measureTerminal(addr, exe, root, round, idleMs) {
  const proposal = artifactPath(root, 'change-0000', 'proposal.md');
  fs.writeFileSync(proposal, '## Why\n\n' + startupMarker + '\n');
  const ws = new WebSocket(addr, 'tty');
  ws.binaryType = 'arraybuffer';
  const decoder = new TextDecoder();
  let start, out = '', pending;
  const startup = new Promise((resolve, reject) => {
    ws.onerror = () => reject(new Error('ttyd WebSocket error'));
    ws.onclose = () => reject(new Error('terminal closed during startup'));
    ws.onopen = () => {
      start = performance.now();
      ws.send(encoder.encode(JSON.stringify({ AuthToken: '', columns: 140, rows: 40 })));
    };
    ws.onmessage = event => {
      const frame = new Uint8Array(event.data);
      if (frame[0] !== 48) return;
      const at = performance.now();
      out = (out + decoder.decode(frame.subarray(1), { stream: true })).slice(-24000);
      const plain = out.replace(/\x1b\][^\x07]*(?:\x07|\x1b\\)/g, '').replace(/\x1b\[[0-?]*[ -/]*[@-~]/g, '');
      if (plain.includes(startupMarker)) resolve();
      if (pending && plain.includes(pending.marker)) {
        pending.resolve(Math.round(at - pending.at));
        pending = undefined;
      }
    };
  });
  try {
    await withTimeout(startup, 12000, 'Timed out waiting for the initial proposal');
    await sleep(1200);
    const idleStart = await processorTime(exe);
    await sleep(idleMs);
    const idleEnd = await processorTime(exe);
    const open = [], elsewhere = [];
    for (let trial = 0; trial < 4; trial++) {
      const focused = trial % 2 === 0;
      const minimum = performance.now() + (trial === 0 ? 50 : 1550);
      const phase = ((2 * round + Math.floor(trial / 2)) * 65 + 13 + (focused ? 0 : 20)) % interval;
      const at = start + Math.ceil((minimum - start - phase) / interval) * interval + phase;
      await sleep(Math.max(0, at - performance.now()));
      const marker = focused ? String.fromCharCode(75 + trial).repeat(22) : controlNames[Math.floor(trial / 2)];
      const seen = new Promise(resolve => { pending = { marker, at: performance.now(), resolve }; });
      if (focused) {
        fs.writeFileSync(proposal, '## Why\n\n' + marker + '\n');
      } else {
        fs.appendFileSync(artifactPath(root, 'change-0001', marker), '\nEdited during the benchmark.\n');
      }
      const latency = await withTimeout(seen, 4000, 'Timed out waiting for saved marker ' + marker);
      (focused ? open : elsewhere).push(latency);
    }
    return { cpuMs: idleEnd.cpu - idleStart.cpu, wallMs: idleEnd.at - idleStart.at, open, elsewhere };
  } finally {
    if (ws.readyState === WebSocket.OPEN) {
      ws.send(encoder.encode('0q'));
      await sleep(100);
    }
    ws.close();
  }
}

async function sample(exe, root, round, idleMs) {
  const port = await freePort();
  const address = '127.0.0.1:' + port;
  const files = [artifactPath(root, 'change-0000', 'proposal.md'),
    ...controlNames.map(name => artifactPath(root, 'change-0001', name))];
  const originals = files.map(file => ({ file, data: fs.readFileSync(file), stat: fs.statSync(file) }));
  const server = spawn('ttyd', ['-i', '127.0.0.1', '-p', String(port), '-W', '-w', root, exe], {
    windowsHide: true,
    env: { ...process.env, COLORTERM: 'truecolor' },
  });
  let failure;
  server.on('error', err => { failure = err; });
  server.stderr.resume();
  server.stdout.resume();
  try {
    for (let attempt = 0; attempt < 100; attempt++) {
      if (failure) throw failure;
      if (server.exitCode !== null) throw new Error('ttyd exited early');
      try {
        await fetch('http://' + address);
      } catch {
        await sleep(20);
        continue;
      }
      return await measureTerminal('ws://' + address + '/ws', exe, root, round, idleMs);
    }
    throw new Error('ttyd did not start');
  } finally {
    server.kill();
    for (const { file, data, stat } of originals) {
      fs.writeFileSync(file, data);
      fs.utimesSync(file, stat.atime, stat.mtime);
    }
  }
}

async function main() {
  const [command, fixture, before, after, roundsArg = '3', idleArg = '12000'] = process.argv.slice(2);
  if (command === 'fixture' && fixture && !before) {
    createFixture(path.resolve(fixture));
    return;
  }
  const rounds = Number(roundsArg), idleMs = Number(idleArg);
  if (command !== 'compare' || !fixture || !before || !after || process.platform !== 'win32' ||
      !Number.isInteger(rounds) || rounds < 1 || !Number.isInteger(idleMs) || idleMs < 1000) {
    throw new Error('Usage: benchmark-polling.cjs fixture <new directory> | compare <fixture> <before.exe> <after.exe> [rounds] [idle-ms]');
  }
  const root = path.resolve(fixture);
  if (!fs.existsSync(path.join(root, markerFile))) throw new Error('Generate the fixture with the fixture command first');
  const builds = { before: path.resolve(before), after: path.resolve(after) };
  for (const exe of Object.values(builds)) await exec(exe, ['--version'], { windowsHide: true });
  for (let round = 0; round < rounds; round++) {
    const order = round % 2 === 0 ? ['before', 'after'] : ['after', 'before'];
    for (const build of order) {
      const result = await sample(builds[build], root, round, idleMs);
      console.log(JSON.stringify({ build, round, ...result }));
    }
  }
}

main().catch(error => {
  console.error(error.message);
  process.exitCode = 1;
});
