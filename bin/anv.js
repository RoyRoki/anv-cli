#!/usr/bin/env node
import { createCipheriv, createDecipheriv, randomBytes, scryptSync } from 'node:crypto';
import { chmodSync, existsSync, mkdirSync, readFileSync, renameSync, unlinkSync, writeFileSync } from 'node:fs';
import { homedir } from 'node:os';
import { join } from 'node:path';
import readline from 'node:readline';

const dir = process.env.ANV_HOME || join(homedir(), '.anv');
const sharePath = join(dir, 'share.json');
const vaultPath = join(dir, 'vault.json');
const ttl = 15 * 60 * 1000;
const help = `anv — share secrets with a local agent

  anv                 Add a secret interactively
  anv latest          Show the most recently shared secret
  anv search <words>  Find a currently shared secret by name
  anv saved           List saved secret names
  anv share <name>    Share a saved secret for 15 minutes
  anv clear           Remove all currently shared secrets
  anv help            Show this help

Shared secrets expire after 15 minutes. Saved secrets are stored locally; a passphrase is optional.`;
function init() { mkdirSync(dir, { recursive: true, mode: 0o700 }); chmodSync(dir, 0o700); }
function write(path, value) {
  init();
  const tmp = `${path}.${randomBytes(8).toString('hex')}.tmp`;
  try { writeFileSync(tmp, JSON.stringify(value), { mode: 0o600, flag: 'wx' }); renameSync(tmp, path); chmodSync(path, 0o600); }
  finally { if (existsSync(tmp)) unlinkSync(tmp); }
}
function read(path, fallback) { return existsSync(path) ? JSON.parse(readFileSync(path, 'utf8')) : fallback; }
function shares() {
  const all = read(sharePath, []), live = all.filter(x => x.expires > Date.now());
  if (all.length !== live.length) { if (live.length) write(sharePath, live); else if (existsSync(sharePath)) unlinkSync(sharePath); }
  return live;
}
function publish(name, value) { const items = shares().filter(x => x.name.toLowerCase() !== name.toLowerCase()); items.push({ name, value, expires: Date.now() + ttl }); write(sharePath, items); }
function encrypt(data, password) { const salt = randomBytes(16), iv = randomBytes(12), key = scryptSync(password, salt, 32); const cipher = createCipheriv('aes-256-gcm', key, iv); const ciphertext = Buffer.concat([cipher.update(JSON.stringify(data), 'utf8'), cipher.final()]); return { version: 1, salt: salt.toString('base64'), iv: iv.toString('base64'), tag: cipher.getAuthTag().toString('base64'), ciphertext: ciphertext.toString('base64') }; }
function decrypt(box, password) { if (box.version !== 1) throw Error('Unsupported vault version.'); const key = scryptSync(password, Buffer.from(box.salt, 'base64'), 32); const cipher = createDecipheriv('aes-256-gcm', key, Buffer.from(box.iv, 'base64')); cipher.setAuthTag(Buffer.from(box.tag, 'base64')); return JSON.parse(Buffer.concat([cipher.update(Buffer.from(box.ciphertext, 'base64')), cipher.final()]).toString('utf8')); }
function prompt(label, hidden = false) {
  return new Promise((resolve, reject) => {
    if (!process.stdin.isTTY || !process.stdout.isTTY) return reject(Error('Interactive input requires a terminal.'));
    const rl = readline.createInterface({ input: process.stdin, output: process.stdout, terminal: true });
    if (hidden) { rl._writeToOutput = function (s) { this.output.write(this.maskInput && !this.redrawing ? '*'.repeat([...s].length) : s); }; rl._refreshLine = function () { const previous = this.line; this.line = '*'.repeat([...previous].length); this.redrawing = true; try { readline.Interface.prototype._refreshLine.call(this); } finally { this.line = previous; this.redrawing = false; } }; }
    rl.question(label, answer => { rl.close(); if (hidden) process.stdout.write('\n'); resolve(answer); });
    if (hidden) rl.maskInput = true;
    rl.on('SIGINT', () => { rl.close(); reject(Error('Cancelled.')); });
  });
}
function toggle() { return new Promise((resolve, reject) => {
  if (!process.stdin.isTTY) return reject(Error('Interactive input requires a terminal.'));
  let enabled = false; const draw = () => process.stdout.write(`\rSave for later? ${enabled ? 'Yes' : 'No '} (←/→ toggle, Enter confirm) `); draw();
  readline.emitKeypressEvents(process.stdin); process.stdin.setRawMode(true); process.stdin.resume();
  const onKey = (_, key) => { if (key.name === 'left' || key.name === 'right' || key.name === 'space') { enabled = !enabled; draw(); } else if (key.name === 'return' || key.name === 'enter' || (key.ctrl && key.name === 'c')) { process.stdin.off('keypress', onKey); process.stdin.setRawMode(false); process.stdin.pause(); process.stdout.write('\n'); if (key.ctrl) reject(Error('Cancelled.')); else resolve(enabled); } }; process.stdin.on('keypress', onKey);
}); }
async function unlock() { const box = read(vaultPath); if (box.version === 2 && box.type === 'local') return { password: '', data: box.data }; const password = await prompt('Vault passphrase: ', true); try { return { password, data: decrypt(box, password) }; } catch { throw Error('Could not unlock vault (wrong passphrase or damaged vault).'); } }
async function main() {
  const [cmd, ...args] = process.argv.slice(2);
  if (cmd === 'help' || cmd === '--help' || cmd === '-h') return console.log(help);
  if (cmd === '--version' || cmd === '-v') return console.log('0.1.1');
  if (!cmd) {
    const value = await prompt('Paste secret: ', true); if (!value) throw Error('Secret cannot be empty.');
    const name = (await prompt('Name or tags: ')).trim(); if (!name) throw Error('Name cannot be empty.');
    if (await toggle()) { let password, data; if (existsSync(vaultPath)) ({ password, data } = await unlock()); else { console.log('A passphrase encrypts saved secrets. Leave it empty to save locally without encryption.'); password = await prompt('Vault passphrase (optional): ', true); if (password && password !== await prompt('Confirm vault passphrase: ', true)) throw Error('Passphrases do not match.'); if (!password) console.log('Local vault: saved secrets are not encrypted.'); data = {};  } Object.defineProperty(data, name, { value, enumerable: true, configurable: true, writable: true }); write(vaultPath, password ? encrypt(data, password) : { version: 2, type: 'local', data }); }
    publish(name, value); console.log('Shared for 15 minutes. Tell your agent: run `anv latest` or `anv search ' + name + '`.'); return;
  }
  if (cmd === 'clear') { if (existsSync(sharePath)) unlinkSync(sharePath); console.log('Current shares cleared.'); return; }
  if (cmd === 'latest' || cmd === 'search') { const items = shares(); const terms = args.join(' ').toLowerCase().split(/\s+/).filter(Boolean); if (cmd === 'search' && !terms.length) throw Error('Provide search words.'); const matches = cmd === 'latest' ? items.slice(-1) : items.filter(x => terms.every(term => x.name.toLowerCase().includes(term))); if (!matches.length) throw Error('No active secret found.'); for (const x of matches) console.log(`${x.name}: ${x.value}`); return; }
  if (cmd === 'saved') { if (!existsSync(vaultPath)) throw Error('No saved vault.'); const { data } = await unlock(); console.log(Object.keys(data).join('\n') || 'No saved secrets.'); return; }
  if (cmd === 'share') { const name = args.join(' '); if (!name) throw Error('Provide a saved secret name.'); if (!existsSync(vaultPath)) throw Error('No saved vault.'); const { data } = await unlock(); if (!Object.hasOwn(data, name)) throw Error('Saved secret not found.'); publish(name, data[name]); console.log('Shared for 15 minutes. Tell your agent to run `anv latest`.'); return; }
  throw Error(`Unknown command: ${cmd}. Run anv help.`);
}
main().catch(error => { console.error(`anv: ${error.message}`); process.exitCode = 1; });
