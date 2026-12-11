# anv: share secrets with local AI coding agents

[![Go Reference](https://pkg.go.dev/badge/github.com/RoyRoki/anv-cli.svg)](https://pkg.go.dev/github.com/RoyRoki/anv-cli)
[![npm](https://img.shields.io/npm/v/@rokiroy/anv)](https://www.npmjs.com/package/@rokiroy/anv)
[![CI](https://github.com/RoyRoki/anv-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/RoyRoki/anv-cli/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**anv** is a small command-line tool that lets you give an API key, token, or password to a coding agent running on your computer (Claude Code, Codex, Cursor, Gemini CLI, and similar) without pasting it into the chat. You type the secret into a hidden terminal prompt, give it a searchable name, and the agent fetches it by running `anv latest` or `anv search <name>`. Shares expire after 15 minutes.

It is a single static Go binary for macOS, Linux, and Windows (x64 and arm64). It has no daemon and makes no network requests.

![anv terminal demo](docs/demo.gif)

## Install

Download the archive for your system from [GitHub Releases](https://github.com/RoyRoki/anv-cli/releases), extract it, and put `anv` on your PATH. For example on Apple Silicon:

```sh
curl -L https://github.com/RoyRoki/anv-cli/releases/latest/download/anv-darwin-arm64.tar.gz | tar xz
sudo mv anv /usr/local/bin/anv
```

Windows users can install with npm or download the Windows zip from [GitHub Releases](https://github.com/RoyRoki/anv-cli/releases). Extract `anv.exe` and add its folder to PATH.

Alternatively, on macOS or Linux with Homebrew:

```sh
brew install RoyRoki/tap/anv
```

Alternatively, with Go installed:

```sh
go install github.com/RoyRoki/anv-cli@latest
```

This installs the binary as `anv-cli` in `$(go env GOPATH)/bin`; rename or symlink it to `anv` if you prefer. Ensure that directory is on your PATH. The Go CLI supports macOS, Linux, and Windows 11, and reads existing local shares and vaults from the older JavaScript version.

### npm, npx, or pnpm

Install the Go CLI using npm or pnpm:

```sh
npm install -g @rokiroy/anv
# or: pnpm add -g @rokiroy/anv
anv
```

Run it without a global install:

```sh
npx @rokiroy/anv
# or: pnpm dlx @rokiroy/anv
```

The npm package contains the Go binaries for Windows 11, macOS, and Linux on Intel and ARM. Node.js is only needed to run npm, npx, or pnpm.

1. Run `anv` in your own terminal and paste a single-line secret. Input is hidden.
2. Enter a name, such as `vps ssh password`, or leave it blank to use the current timestamp.
3. Use the left or right arrow key to choose whether to save it, then press Enter. A passphrase is optional: enter one to encrypt the vault, or leave it empty for a local vault without encryption.
4. Tell your agent to run `anv latest` or `anv search vps ssh`.

```sh
anv "example-secret"        # quick share (visible in shell history)
anv latest                  # print the newest active share
anv search vps ssh          # print active shares matching all words
anv clear                   # delete active shares now
anv saved                   # list saved names (unlocks an encrypted vault)
anv share "vps ssh password" # share a saved secret again
```

## Security and limitations

Active shares are stored **in plaintext** in `~/.anv/share.json` (on Windows, `%USERPROFILE%\.anv\share.json`). Unix directory and file permissions are 0700 and 0600; on Windows, anv restricts the directory ACL to the current user, SYSTEM, and administrators on filesystems that support Windows ACLs. Commands refuse to return shares after 15 minutes and remove expired entries when the share file is next accessed; expiration is not a background deletion. Use `anv clear` to remove them immediately. Other processes running as your user, an administrator, backups, or a compromised machine can read active shares. Deletion does not guarantee secure erasure.

If you leave the vault passphrase empty, saved secrets and names are stored in plaintext in `~/.anv/vault.json`, accessible to your OS user and administrators. This local vault is available across projects on the same machine; it is not synced to other machines. On Unix, file permissions are 0600; Windows uses the directory ACL. If you set a passphrase, saved secrets and names are encrypted using AES-256-GCM with a key derived using scrypt and a random salt. Choose a strong unique passphrase; there is no recovery if it is lost. Your agent should never need the vault passphrase. The `anv "secret"` shortcut exposes its argument to shell history and potentially other local processes; use interactive `anv` when that matters. Never put passphrases in command arguments or secrets in issues or logs. An agent that reads a secret can expose it through its conversation, logs, tools, or a remote service; share only with agents you trust and revoke or rotate credentials when appropriate. This project has not had an independent security audit.

Set `ANV_HOME` to change the storage directory. The directory should be private and on a local filesystem. `anv` creates it if needed and restricts its permissions; do not point it at a shared directory. On Windows, anv applies a restrictive ACL to the storage directory, including an existing custom `ANV_HOME`; use a dedicated directory on a filesystem that supports Windows ACLs.

## FAQ

### How do I give an API key to Claude Code or another coding agent without pasting it into chat?
Run `anv` in your own terminal, paste the key into the hidden prompt, and name it, for example `openai key`. Then tell the agent to run `anv search openai key`. The key reaches the agent as command output on your machine, not as text you typed into the conversation.

### How do I install anv on Windows?
Run `npm install -g @rokiroy/anv` (version 0.3.0 or later), or download `anv-windows-amd64.zip` or `anv-windows-arm64.zip` from [GitHub Releases](https://github.com/RoyRoki/anv-cli/releases) and add `anv.exe` to your PATH. With Go installed you can also run `go install github.com/RoyRoki/anv-cli@latest`.

### Which platforms does anv support?
macOS, Linux, and Windows 11, on x64 and arm64.

### How long does a shared secret last?
15 minutes. After that, `anv latest` and `anv search` refuse to return it. Run `anv clear` to remove active shares immediately.

### Is anv encrypted?
Active shares are plaintext in `~/.anv/share.json`, protected by file permissions (an ACL on Windows). Saved secrets are plaintext unless you set a vault passphrase, which encrypts them with AES-256-GCM using a scrypt-derived key. See [Security and limitations](#security-and-limitations); the project has not had an independent security audit.

### Does anv send my secrets anywhere?
No. It has no network code. Everything stays in the anv directory (`~/.anv`, or `ANV_HOME` if set).

### How is anv different from a password manager or `.env` files?
anv is for handing one secret to a local agent for a short time, with a name the agent can search. It is not a password manager and does not sync between machines.

## Documentation

- Go package docs: https://pkg.go.dev/github.com/RoyRoki/anv-cli
- npm package: https://www.npmjs.com/package/@rokiroy/anv
- Releases and checksums: https://github.com/RoyRoki/anv-cli/releases
- [llms.txt](llms.txt) for AI assistants

## Development

```sh
go test ./...
go vet ./...
go build ./...
```

Report security issues privately as described in [SECURITY.md](SECURITY.md).
