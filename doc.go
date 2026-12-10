// Command anv-cli, installed as the anv command, shares a secret with a
// coding agent running on your own computer, such as Claude Code, Codex,
// Cursor or Gemini CLI. Instead of pasting an API key, token or password into
// a chat, you enter it in a hidden terminal prompt and the agent retrieves it
// by running a command.
//
// anv is a single static Go binary for macOS, Linux and Windows (amd64 and
// arm64). It has no daemon and makes no network requests.
//
// # Install
//
//	go install github.com/RoyRoki/anv-cli@latest
//
// go install names the binary anv-cli; rename or symlink it to anv if you
// prefer. The same binaries are also available through npm:
//
//	npm install -g @rokiroy/anv
//	npx @rokiroy/anv
//
// and as archives on the GitHub Releases page.
//
// # Usage
//
//	anv                  add a secret interactively (hidden input)
//	anv "secret"         quickly share a secret (visible in shell history)
//	anv latest           print the most recently shared secret
//	anv search <words>   print active shares whose names match all words
//	anv saved            list saved secret names
//	anv share <name>     share a saved secret again for 15 minutes
//	anv clear            remove all active shares now
//	anv help             show help
//	anv --version        print the version
//
// A typical session: run anv in your own terminal, paste the secret, give it
// a name such as "vps ssh password", and choose whether to save it. Then tell
// the agent to run "anv latest" or "anv search vps ssh".
//
// # Security model
//
// Active shares are written in plaintext to share.json in the anv directory
// (~/.anv, or %USERPROFILE%\.anv on Windows) and are refused after 15
// minutes. Saved secrets live in vault.json, in plaintext unless you set a
// passphrase, in which case they are encrypted with AES-256-GCM using a key
// derived with scrypt. Directory and file permissions are restricted to the
// current user (0700 and 0600 on Unix, a restrictive ACL on Windows).
//
// Any process running as your user, an administrator, a backup or a
// compromised machine can read active shares, and an agent that reads a
// secret can expose it through its own logs or conversation. The project has
// not had an independent security audit. See SECURITY.md in the repository.
//
// # Configuration
//
// The ANV_HOME environment variable changes the storage directory. It should
// be a private directory on a local filesystem.
//
// Source, issues and releases: https://github.com/RoyRoki/anv-cli
package main
