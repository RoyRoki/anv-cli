package main

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/scrypt"
	"golang.org/x/term"
)

const version = "0.3.1"
const help = `anv — share secrets with a local agent

  anv                 Add a secret interactively
  anv "secret"        Quickly share a secret (visible in shell history)
  anv latest          Show the most recently shared secret
  anv search <words>  Find a currently shared secret by name
  anv saved           List saved secret names
  anv share <name>    Share a saved secret for 15 minutes
  anv clear           Remove all currently shared secrets
  anv help            Show this help

Shared secrets expire after 15 minutes. Saved secrets are stored locally; a passphrase is optional.`

type share struct {
	Name    string `json:"name"`
	Value   string `json:"value"`
	Expires int64  `json:"expires"`
}
type vault struct {
	Version    int               `json:"version"`
	Type       string            `json:"type,omitempty"`
	Data       map[string]string `json:"data,omitempty"`
	Salt       string            `json:"salt,omitempty"`
	IV         string            `json:"iv,omitempty"`
	Tag        string            `json:"tag,omitempty"`
	Ciphertext string            `json:"ciphertext,omitempty"`
}

var home string

func init() {
	home = os.Getenv("ANV_HOME")
	if home == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, "anv:", err)
			os.Exit(1)
		}
		home = filepath.Join(h, ".anv")
	}
}
func path(name string) string { return filepath.Join(home, name) }
func exists(p string) bool    { _, err := os.Stat(p); return err == nil }
func readJSON(p string, value any) error {
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, value)
}
func writeJSON(p string, value any) error {
	if err := os.MkdirAll(home, 0700); err != nil {
		return err
	}
	if err := secureDirectory(home); err != nil {
		return err
	}
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(home, ".anv-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(0600); err == nil {
		_, err = f.Write(b)
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), p)
}
func shares() ([]share, error) {
	var items []share
	if !exists(path("share.json")) {
		return items, nil
	}
	if err := readJSON(path("share.json"), &items); err != nil {
		return nil, err
	}
	live := make([]share, 0, len(items))
	now := time.Now().UnixMilli()
	for _, s := range items {
		if s.Expires > now {
			live = append(live, s)
		}
	}
	if len(live) != len(items) {
		if len(live) == 0 {
			if err := os.Remove(path("share.json")); err != nil {
				return nil, err
			}
		} else if err := writeJSON(path("share.json"), live); err != nil {
			return nil, err
		}
	}
	return live, nil
}
func publish(name, value string) error {
	items, err := shares()
	if err != nil {
		return err
	}
	out := make([]share, 0, len(items)+1)
	for _, s := range items {
		if !strings.EqualFold(s.Name, name) {
			out = append(out, s)
		}
	}
	out = append(out, share{name, value, time.Now().Add(15 * time.Minute).UnixMilli()})
	return writeJSON(path("share.json"), out)
}
func encode(b []byte) string          { return base64.StdEncoding.EncodeToString(b) }
func decode(s string) ([]byte, error) { return base64.StdEncoding.DecodeString(s) }
func encrypt(data map[string]string, password string) (vault, error) {
	salt := make([]byte, 16)
	iv := make([]byte, 12)
	if _, err := rand.Read(salt); err != nil {
		return vault{}, err
	}
	if _, err := rand.Read(iv); err != nil {
		return vault{}, err
	}
	key, err := scrypt.Key([]byte(password), salt, 16384, 8, 1, 32)
	if err != nil {
		return vault{}, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return vault{}, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return vault{}, err
	}
	plain, err := json.Marshal(data)
	if err != nil {
		return vault{}, err
	}
	sealed := gcm.Seal(nil, iv, plain, nil)
	n := len(sealed) - gcm.Overhead()
	return vault{Version: 1, Salt: encode(salt), IV: encode(iv), Tag: encode(sealed[n:]), Ciphertext: encode(sealed[:n])}, nil
}
func decrypt(v vault, password string) (map[string]string, error) {
	if v.Version != 1 {
		return nil, errors.New("unsupported vault version")
	}
	salt, err := decode(v.Salt)
	if err != nil {
		return nil, err
	}
	iv, err := decode(v.IV)
	if err != nil {
		return nil, err
	}
	tag, err := decode(v.Tag)
	if err != nil {
		return nil, err
	}
	ciphertext, err := decode(v.Ciphertext)
	if err != nil {
		return nil, err
	}
	key, err := scrypt.Key([]byte(password), salt, 16384, 8, 1, 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(iv) != gcm.NonceSize() {
		return nil, errors.New("invalid nonce")
	}
	plain, err := gcm.Open(nil, iv, append(ciphertext, tag...), nil)
	if err != nil {
		return nil, err
	}
	data := map[string]string{}
	err = json.Unmarshal(plain, &data)
	return data, err
}

// Input is read only from a terminal so secrets do not accidentally enter shell pipelines.
func prompt(label string, hidden bool) (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return "", errors.New("interactive input requires a terminal")
	}
	fmt.Print(label)
	state, err := term.MakeRaw(fd)
	if err != nil {
		return "", err
	}
	defer term.Restore(fd, state)
	var b []byte
	one := make([]byte, 1)
	for {
		if _, err := os.Stdin.Read(one); err != nil {
			return "", err
		}
		c := one[0]
		switch c {
		case 3:
			fmt.Print("\r\n")
			return "", errors.New("cancelled")
		case '\r', '\n':
			fmt.Print("\r\n")
			return string(b), nil
		case 127, 8:
			if len(b) > 0 {
				_, n := utf8.DecodeLastRune(b)
				b = b[:len(b)-n]
				fmt.Print("\b \b")
			}
		default:
			if c >= 32 {
				b = append(b, c)
				if hidden {
					if c&0xc0 != 0x80 {
						fmt.Print("*")
					}
				} else {
					fmt.Print(string([]byte{c}))
				}
			}
		}
	}
}
func toggle() (bool, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return false, errors.New("interactive input requires a terminal")
	}
	state, err := term.MakeRaw(fd)
	if err != nil {
		return false, err
	}
	defer term.Restore(fd, state)
	reader := bufio.NewReader(os.Stdin)
	enabled := false
	draw := func() {
		choice := "No "
		if enabled {
			choice = "Yes"
		}
		fmt.Printf("\rSave for later? %s (←/→ toggle, Enter confirm) ", choice)
	}
	draw()
	for {
		c, err := reader.ReadByte()
		if err != nil {
			return false, err
		}
		switch c {
		case 3:
			fmt.Print("\r\n")
			return false, errors.New("cancelled")
		case '\r', '\n':
			fmt.Print("\r\n")
			return enabled, nil
		case ' ':
			enabled = !enabled
			draw()
		case 27:
			a, err := reader.ReadByte()
			if err != nil {
				return false, err
			}
			if a == '[' {
				k, err := reader.ReadByte()
				if err != nil {
					return false, err
				}
				if k == 'C' || k == 'D' {
					enabled = !enabled
					draw()
				}
			}
		}
	}
}
func unlock() (map[string]string, string, error) {
	var v vault
	if err := readJSON(path("vault.json"), &v); err != nil {
		return nil, "", err
	}
	if v.Version == 2 && v.Type == "local" && v.Data != nil {
		return v.Data, "", nil
	}
	password, err := prompt("Vault passphrase: ", true)
	if err != nil {
		return nil, "", err
	}
	data, err := decrypt(v, password)
	if err != nil {
		return nil, "", errors.New("could not unlock vault (wrong passphrase or damaged vault)")
	}
	return data, password, nil
}
func run(args []string) error {
	cmd := ""
	if len(args) > 0 {
		cmd = args[0]
		args = args[1:]
	}
	switch cmd {
	case "help", "--help", "-h":
		fmt.Println(help)
	case "--version", "-v":
		fmt.Println(version)
	case "":
		value, err := prompt("Paste secret: ", true)
		if err != nil {
			return err
		}
		if value == "" {
			return errors.New("secret cannot be empty")
		}
		name, err := prompt("Name or tags (optional): ", false)
		if err != nil {
			return err
		}
		name = strings.TrimSpace(name)
		if name == "" {
			name = time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
		}
		save, err := toggle()
		if err != nil {
			return err
		}
		if save {
			var data map[string]string
			var password string
			if exists(path("vault.json")) {
				data, password, err = unlock()
				if err != nil {
					return err
				}
			} else {
				fmt.Println("A passphrase encrypts saved secrets. Leave it empty to save locally without encryption.")
				password, err = prompt("Vault passphrase (optional): ", true)
				if err != nil {
					return err
				}
				if password != "" {
					confirm, e := prompt("Confirm vault passphrase: ", true)
					if e != nil {
						return e
					}
					if password != confirm {
						return errors.New("passphrases do not match")
					}
				} else {
					fmt.Println("Local vault: saved secrets are not encrypted.")
				}
				data = map[string]string{}
			}
			data[name] = value
			v := vault{Version: 2, Type: "local", Data: data}
			if password != "" {
				v, err = encrypt(data, password)
				if err != nil {
					return err
				}
			}
			if err = writeJSON(path("vault.json"), v); err != nil {
				return err
			}
		}
		if err = publish(name, value); err != nil {
			return err
		}
		fmt.Printf("Shared for 15 minutes. Tell your agent: run `anv latest` or `anv search %s`.\n", name)
	case "clear":
		if err := os.Remove(path("share.json")); err != nil && !os.IsNotExist(err) {
			return err
		}
		fmt.Println("Current shares cleared.")
	case "latest", "search":
		items, err := shares()
		if err != nil {
			return err
		}
		terms := strings.Fields(strings.ToLower(strings.Join(args, " ")))
		if cmd == "search" && len(terms) == 0 {
			return errors.New("provide search words")
		}
		found := false
		if cmd == "latest" && len(items) > 0 {
			items = items[len(items)-1:]
		}
		for _, s := range items {
			match := true
			if cmd == "search" {
				for _, t := range terms {
					if !strings.Contains(strings.ToLower(s.Name), t) {
						match = false
						break
					}
				}
			}
			if match {
				fmt.Printf("%s: %s\n", s.Name, s.Value)
				found = true
			}
		}
		if !found {
			return errors.New("no active secret found")
		}
	case "list":
		jsonOut := len(args) > 0 && args[0] == "--json"
		items, err := shares()
		if err != nil {
			return err
		}
		if jsonOut {
			type activeItem struct {
				Name    string `json:"name"`
				Expires int64  `json:"expires"`
			}
			out := make([]activeItem, 0, len(items))
			for _, s := range items {
				out = append(out, activeItem{Name: s.Name, Expires: s.Expires})
			}
			b, err := json.Marshal(out)
			if err != nil {
				return err
			}
			fmt.Println(string(b))
			break
		}
		if len(items) == 0 {
			fmt.Println("No active shares.")
		} else {
			for _, s := range items {
				fmt.Printf("%s (expires %s)\n", s.Name, time.UnixMilli(s.Expires).Format(time.RFC3339))
			}
		}
	case "saved":
		jsonOut := len(args) > 0 && args[0] == "--json"
		data, _, err := unlock()
		if err != nil {
			return err
		}
		names := make([]string, 0, len(data))
		for name := range data {
			names = append(names, name)
		}
		sort.Strings(names)
		if jsonOut {
			b, err := json.Marshal(names)
			if err != nil {
				return err
			}
			fmt.Println(string(b))
			break
		}
		if len(names) == 0 {
			fmt.Println("No saved secrets.")
		} else {
			fmt.Println(strings.Join(names, "\n"))
		}
	case "share":
		name := strings.Join(args, " ")
		if name == "" {
			return errors.New("provide a saved secret name")
		}
		data, _, err := unlock()
		if err != nil {
			return err
		}
		value, ok := data[name]
		if !ok {
			return errors.New("saved secret not found")
		}
		if err = publish(name, value); err != nil {
			return err
		}
		fmt.Println("Shared for 15 minutes. Tell your agent to run `anv latest`.")
	default:
		// The one-argument shortcut shares immediately without persisting to the vault.
		value := cmd
		if cmd == "--" && len(args) == 1 {
			value = args[0]
		} else if len(args) != 0 || strings.HasPrefix(cmd, "-") {
			return errors.New("unknown command or option; run anv help")
		}
		if value == "" {
			return errors.New("secret cannot be empty")
		}
		name := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
		if err := publish(name, value); err != nil {
			return err
		}
		fmt.Println("Shared for 15 minutes. Tell your agent to run `anv latest`.")
	}
	return nil
}
func main() {
	if err := run(os.Args[1:]); err != nil && !errors.Is(err, io.EOF) {
		fmt.Fprintln(os.Stderr, "anv:", err)
		os.Exit(1)
	}
}
