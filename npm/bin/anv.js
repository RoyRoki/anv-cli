#!/usr/bin/env node
'use strict';
const { spawnSync } = require('node:child_process');
const path = require('node:path');
const os = { darwin: 'darwin', linux: 'linux', win32: 'windows' }[process.platform];
const arch = { x64: 'amd64', arm64: 'arm64' }[process.arch];
if (!os || !arch) {
  console.error(`anv: unsupported platform ${process.platform}/${process.arch}`);
  process.exit(1);
}
const binary = path.join(__dirname, '..', 'dist', `${os}-${arch}`, os === 'windows' ? 'anv.exe' : 'anv');
const result = spawnSync(binary, process.argv.slice(2), { stdio: 'inherit' });
if (result.error) { console.error(`anv: ${result.error.message}`); process.exit(1); }
if (result.signal) { try { process.kill(process.pid, result.signal); } catch { process.exit(1); } }
process.exit(result.status ?? 1);
