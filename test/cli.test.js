import { test } from 'node:test';
import assert from 'node:assert/strict';
import { mkdtempSync, writeFileSync, readFileSync, existsSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { spawnSync } from 'node:child_process';

const cli = resolve('bin/anv.js');
test('shares can be searched, expire, and be cleared', () => {
  const dir = mkdtempSync(join(tmpdir(), 'anv-test-'));
  const run = (...args) => spawnSync(process.execPath, [cli, ...args], { encoding: 'utf8', env: { ...process.env, ANV_HOME: dir } });
  try {
    writeFileSync(join(dir, 'share.json'), JSON.stringify([{ name: 'vps ssh', value: 'test-secret', expires: Date.now() + 10000 }, { name: 'expired', value: 'old-secret', expires: Date.now() - 1 }]));
    assert.match(run('latest').stdout, /vps ssh: test-secret/);
    assert.equal(JSON.parse(readFileSync(join(dir, 'share.json'))).length, 1);
    assert.match(run('search', 'vps', 'ssh').stdout, /test-secret/);
    assert.equal(run('search', 'missing').status, 1);
    assert.equal(run('clear').status, 0);
    assert.equal(existsSync(join(dir, 'share.json')), false);
    assert.equal(run('latest').status, 1);
  } finally { rmSync(dir, { recursive: true, force: true }); }
});
test('interactive input is never accepted from a pipe', () => {
  const result = spawnSync(process.execPath, [cli], { input: 'secret\n', encoding: 'utf8' });
  assert.equal(result.status, 1);
  assert.match(result.stderr, /requires a terminal/);
  assert.doesNotMatch(result.stdout + result.stderr, /secret\n/);
});
test('local vault can be listed and shared without a passphrase', () => {
  const dir = mkdtempSync(join(tmpdir(), 'anv-test-'));
  const run = (...args) => spawnSync(process.execPath, [cli, ...args], { encoding: 'utf8', env: { ...process.env, ANV_HOME: dir } });
  try {
    writeFileSync(join(dir, 'vault.json'), JSON.stringify({ version: 2, type: 'local', data: { 'vps ssh': 'example' } }));
    assert.match(run('saved').stdout, /vps ssh/);
    assert.equal(run('share', 'vps ssh').status, 0);
    assert.match(run('latest').stdout, /vps ssh: example/);
  } finally { rmSync(dir, { recursive: true, force: true }); }
});
