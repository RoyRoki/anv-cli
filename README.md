# anv

Share a secret with a coding agent running on your computer. Paste it into a hidden terminal prompt, give it a searchable name, and choose whether to save a copy.

## Install

Download the archive for your system from [GitHub Releases](https://github.com/RoyRoki/anv-cli/releases), extract it, and put `anv` on your PATH. For example on Apple Silicon:

```sh
curl -L https://github.com/RoyRoki/anv-cli/releases/latest/download/anv-darwin-arm64.tar.gz | tar xz
sudo mv anv /usr/local/bin/anv
```

Alternatively, with Go installed:

```sh
go install github.com/RoyRoki/anv-cli@latest
```

This installs the binary as `anv-cli` in `$(go env GOPATH)/bin`; rename or symlink it to `anv` if you prefer. Ensure that directory is on your PATH. The Go CLI supports macOS and Linux, and reads existing local shares and vaults from the older JavaScript version.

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

The npm package contains the Go binaries for macOS and Linux on Intel and ARM. Node.js is only needed to run npm, npx, or pnpm.

1. Run `anv` in your own terminal and paste a single-line secret. Input is hidden.
2. Enter a name, such as `vps ssh password`, or leave it blank to use the current timestamp.
3. Use the left or right arrow key to choose whether to save it, then press Enter. A passphrase is optional: enter one to encrypt the vault, or leave it empty for a local vault without encryption.
4. Tell your agent to run `anv latest` or `anv search vps ssh`.

```sh
anv latest                  # print the newest active share
anv search vps ssh          # print active shares matching all words
anv clear                   # delete active shares now
anv saved                   # list saved names (unlocks an encrypted vault)
anv share "vps ssh password" # share a saved secret again
```

## Security and limitations

Active shares are stored **in plaintext** in `~/.anv/share.json`, restricted to the current OS user (directory mode 0700, file mode 0600). Commands refuse to return shares after 15 minutes and remove expired entries when the share file is next accessed; expiration is not a background deletion. Use `anv clear` to remove them immediately. Other processes running as your user, an administrator, backups, or a compromised machine can read active shares. Deletion does not guarantee secure erasure.

If you leave the vault passphrase empty, saved secrets and names are stored in plaintext in `~/.anv/vault.json`, accessible to your OS user and administrators. This local vault is available across projects on the same machine; it is not synced to other machines. File permissions are 0600. If you set a passphrase, saved secrets and names are encrypted using AES-256-GCM with a key derived using scrypt and a random salt. Choose a strong unique passphrase; there is no recovery if it is lost. Your agent should never need the vault passphrase. Do not put secrets or passphrases in command arguments, shell history, issues, or logs. An agent that reads a secret can expose it through its conversation, logs, tools, or a remote service; share only with agents you trust and revoke or rotate credentials when appropriate. This project has not had an independent security audit.

Set `ANV_HOME` to change the storage directory. The directory should be private and on a local filesystem. `anv` creates it if needed and applies mode 0700; do not point it at a shared directory. This CLI is intended for Unix-like systems; permission behavior depends on your operating system and filesystem.

## Development

```sh
go test ./...
go vet ./...
go build ./...
```

Report security issues privately as described in [SECURITY.md](SECURITY.md).
