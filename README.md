# anv

Share a secret with a coding agent running on your computer. Paste it into a hidden terminal prompt, give it a searchable name, and choose whether to save an encrypted copy.

Requires Node.js 20 or later. Install with npm or pnpm:

```sh
npm install -g @royroki/anv
# or: pnpm add -g @royroki/anv
anv
```

You can also run it without installing: `npx @royroki/anv` or `pnpm dlx @royroki/anv`. When using a temporary installation, the agent can use the same invocation followed by a command, for example `npx @royroki/anv latest`.

1. Run `anv` in your own terminal and paste a single-line secret. Input is hidden.
2. Enter a name, such as `vps ssh password`.
3. Use the left or right arrow key to choose whether to save it encrypted, then press Enter. If saving, enter your vault passphrase yourself.
4. Tell your agent to run `anv latest` or `anv search vps ssh`.

```sh
anv latest                  # print the newest active share
anv search vps ssh          # print active shares matching all words
anv clear                   # delete active shares now
anv saved                   # unlock and list saved names
anv share "vps ssh password" # unlock and share a saved secret again
```

## Security and limitations

Active shares are stored **in plaintext** in `~/.anv/share.json`, restricted to the current OS user (directory mode 0700, file mode 0600). Commands refuse to return shares after 15 minutes and remove expired entries when the share file is next accessed; expiration is not a background deletion. Use `anv clear` to remove them immediately. Other processes running as your user, an administrator, backups, or a compromised machine can read active shares. Deletion does not guarantee secure erasure.

Saved secrets are encrypted using AES-256-GCM with a key derived from your passphrase using scrypt and a random salt. Names are encrypted too. Choose a strong unique passphrase; there is no recovery if it is lost. Your agent should never need the vault passphrase. Do not put secrets or passphrases in command arguments, shell history, issues, or logs. An agent that reads a secret can expose it through its conversation, logs, tools, or a remote service; share only with agents you trust and revoke or rotate credentials when appropriate. This project has not had an independent security audit.

Set `ANV_HOME` to change the storage directory. The directory should be private and on a local filesystem. `anv` creates it if needed and applies mode 0700; do not point it at a shared directory. This CLI is intended for Unix-like systems; permission behavior depends on your operating system and filesystem.

## Development

```sh
npm test
npm pack --dry-run
```

Report security issues privately as described in [SECURITY.md](SECURITY.md).
