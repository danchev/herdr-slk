package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// stableCopy is the copy slk's config points at. Plugin roots change on
// every update; the state dir does not.
func stableCopy() (string, error) {
	dir := os.Getenv("HERDR_PLUGIN_STATE_DIR")
	if dir == "" {
		return "", errors.New("HERDR_PLUGIN_STATE_DIR is not set; run this as a herdr plugin command")
	}
	return filepath.Join(dir, "slk-herdr"), nil
}

// installCopy copies this binary over dest. The rename keeps a concurrent
// run by slk from ever seeing a half-written file.
func installCopy(dest string) error {
	self, err := selfPath()
	if err != nil {
		return err
	}
	if same, _ := sameFile(self, dest); same {
		return nil
	}
	data, err := os.ReadFile(self)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), "slk-herdr.*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Chmod(0o755); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, dest); err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}

func sameFile(a, b string) (bool, error) {
	fa, err := os.Stat(a)
	if err != nil {
		return false, err
	}
	fb, err := os.Stat(b)
	if err != nil {
		return false, err
	}
	return os.SameFile(fa, fb), nil
}

func slkConfigPath() string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "slk", "config.toml")
}

var (
	tomlHeaderRe        = regexp.MustCompile(`^\s*\[\s*(.*?)\s*\].*$`)
	tomlNotificationsRe = regexp.MustCompile(`^\s*\[\s*notifications\s*\]\s*(#.*)?$`)
	tomlDottedRe        = regexp.MustCompile(`^\s*notifications\s*\.`)
)

// tomlNotificationsValue returns the raw value of notifications.<key> in
// the config lines. It sees both the [notifications] table and a dotted
// notifications.<key> in the root table.
func tomlNotificationsValue(lines []string, key string) (string, bool) {
	_, value, ok := tomlFindNotificationsKey(lines, key)
	return value, ok
}

// tomlFindNotificationsKey returns the line index and raw value of
// notifications.<key>, or ok=false when the key is not set.
func tomlFindNotificationsKey(lines []string, key string) (index int, value string, ok bool) {
	inTable := regexp.MustCompile(`^\s*` + regexp.QuoteMeta(key) + `\s*=`)
	dotted := regexp.MustCompile(`^\s*notifications\s*\.\s*` + regexp.QuoteMeta(key) + `\s*=`)
	section := ""
	for i, line := range lines {
		if m := tomlHeaderRe.FindStringSubmatch(line); m != nil {
			section = m[1]
			continue
		}
		var loc []int
		if section == "notifications" {
			loc = inTable.FindStringIndex(line)
		} else if section == "" {
			loc = dotted.FindStringIndex(line)
		}
		if loc != nil {
			return i, tomlStripComment(strings.TrimSpace(line[loc[1]:])), true
		}
	}
	return -1, "", false
}

// tomlStripComment drops a trailing "# ..." comment from a raw TOML value.
// A '#' inside a literal or basic string is part of the value.
func tomlStripComment(value string) string {
	end := -1
	switch {
	case strings.HasPrefix(value, "'"):
		if i := strings.Index(value[1:], "'"); i >= 0 {
			end = i + 2
		}
	case strings.HasPrefix(value, `"`):
		for i := 1; i < len(value); i++ {
			if value[i] == '\\' {
				i++
				continue
			}
			if value[i] == '"' {
				end = i + 1
				break
			}
		}
	default:
		if i := strings.Index(value, "#"); i >= 0 {
			return strings.TrimSpace(value[:i])
		}
		return value
	}
	if end < 0 {
		return value
	}
	return value[:end]
}

// tomlUsesDottedNotifications is true when the root table sets a dotted
// notifications.* key, in which case a [notifications] header would make
// the file invalid TOML.
func tomlUsesDottedNotifications(lines []string) bool {
	for _, line := range lines {
		if tomlHeaderRe.MatchString(line) {
			return false
		}
		if tomlDottedRe.MatchString(line) {
			return true
		}
	}
	return false
}

// tomlAddNotificationsLines returns the config with "key = value" lines
// added to the notifications table: under an existing [notifications]
// header, as dotted keys at the top when the root table already uses
// dotted notifications.* keys, or in a new section at the end.
func tomlAddNotificationsLines(lines []string, add []string) []string {
	if len(lines) == 0 {
		return append([]string{"[notifications]"}, add...)
	}
	if tomlUsesDottedNotifications(lines) {
		out := make([]string, 0, len(lines)+len(add))
		for _, l := range add {
			out = append(out, "notifications."+l)
		}
		return append(out, lines...)
	}
	out := make([]string, 0, len(lines)+len(add)+2)
	done := false
	for _, line := range lines {
		out = append(out, line)
		if !done && tomlNotificationsRe.MatchString(line) {
			out = append(out, add...)
			done = true
		}
	}
	if !done {
		out = append(out, "", "[notifications]")
		out = append(out, add...)
	}
	return out
}

// readLines splits a file into lines; a missing file is no lines.
func readLines(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s := strings.TrimSuffix(string(data), "\n")
	if s == "" {
		return nil, nil
	}
	return strings.Split(s, "\n"), nil
}

// writeLines replaces path atomically with the given lines. A symlinked
// config (eg. from a dotfiles repo) is written through to its target, so
// the link survives.
func writeLines(path string, lines []string) error {
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "config.toml.*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	// CreateTemp makes the file 0600: right for a new config, but an
	// existing one keeps its mode.
	if info, serr := os.Stat(path); serr == nil {
		err = tmp.Chmod(info.Mode().Perm())
	}
	if err == nil {
		_, err = tmp.WriteString(strings.Join(lines, "\n") + "\n")
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmpName, path)
	}
	if err != nil {
		os.Remove(tmpName)
	}
	return err
}

func backupFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	// O_EXCL plus a counter keeps two changes within one second (setup then
	// unwire) from overwriting the first backup.
	base := path + ".bak." + time.Now().Format("20060102150405")
	for n := 0; n < 100; n++ {
		backup := base
		if n > 0 {
			backup = fmt.Sprintf("%s.%d", base, n)
		}
		f, err := os.OpenFile(backup, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		_, err = f.Write(data)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		return err
	}
	return fmt.Errorf("too many backups named %s.*", base)
}

// report shows a message as a herdr toast (when possible) and on stdout,
// which `herdr plugin log list` records.
func report(stdout io.Writer, msg string) {
	fmt.Fprintln(stdout, msg)
	if inHerdr() {
		showToast("herdr-slk", msg, "")
	}
}

// hookKeys are the slk [notifications] keys the plugin wires.
var hookKeys = []string{"status_command", "notify_command"}

// hookValue is the TOML value setup writes for a hook key: a literal
// string running the stable copy with the matching subcommand.
func hookValue(stable, key string) string {
	return fmt.Sprintf(`'"%s" %s'`, stable, strings.TrimSuffix(key, "_command"))
}

// recordHerdrBin saves herdr's absolute path next to the stable copy, for
// hooks run by an slk whose PATH lacks herdr, and the plugin config dir,
// which slk's hooks are not told. setup and startup both call it, so a
// moved herdr (eg. after an upgrade) is picked up at the next herdr server
// start. Best effort.
func recordHerdrBin(stable string, stderr io.Writer) {
	if bin, ok := liveHerdrBin(); ok && filepath.IsAbs(bin) {
		path := filepath.Join(filepath.Dir(stable), herdrBinFile)
		if err := os.WriteFile(path, []byte(bin+"\n"), 0o644); err != nil {
			warn(stderr, "could not record the herdr path: %v", err)
		}
	}
	if dir := os.Getenv("HERDR_PLUGIN_CONFIG_DIR"); filepath.IsAbs(dir) {
		path := filepath.Join(filepath.Dir(stable), configDirFile)
		if err := os.WriteFile(path, []byte(dir+"\n"), 0o644); err != nil {
			warn(stderr, "could not record the plugin config dir: %v", err)
		}
	}
}

// cmdSetup installs the stable copy and points slk's status_command and
// notify_command at it. It backs the config up first, never changes a key
// set to something else, and reports conflicts instead.
func cmdSetup(stdout, stderr io.Writer) int {
	stable, err := stableCopy()
	if err != nil {
		warn(stderr, "%v", err)
		return 1
	}
	if strings.Contains(stable, "'") {
		warn(stderr, "setup: %s contains a single quote, which a TOML literal string cannot hold", stable)
		return 1
	}
	if err := installCopy(stable); err != nil {
		warn(stderr, "setup: could not install %s: %v", stable, err)
		return 1
	}

	config := slkConfigPath()
	lines, err := readLines(config)
	if err != nil {
		warn(stderr, "setup: could not read %s: %v", config, err)
		return 1
	}
	recordHerdrBin(stable, stderr)
	var add, conflicts []string
	for _, key := range hookKeys {
		want := hookValue(stable, key)
		if current, ok := tomlNotificationsValue(lines, key); ok {
			if current != want {
				conflicts = append(conflicts, key)
			}
		} else {
			add = append(add, key+" = "+want)
		}
	}

	if len(add) > 0 {
		if err := os.MkdirAll(filepath.Dir(config), 0o755); err != nil {
			warn(stderr, "setup: %v", err)
			return 1
		}
		if _, err := os.Stat(config); err == nil {
			if err := backupFile(config); err != nil {
				warn(stderr, "setup: could not back up %s: %v", config, err)
				return 1
			}
		}
		if err := writeLines(config, tomlAddNotificationsLines(lines, add)); err != nil {
			warn(stderr, "setup: could not update %s: %v", config, err)
			return 1
		}
		recordHooksChanged()
		report(stdout, fmt.Sprintf("Wired slk to herdr in %s. Restart slk to apply.", config))
	} else if len(conflicts) == 0 {
		report(stdout, "slk is already wired to herdr.")
	}
	for _, key := range conflicts {
		report(stdout, fmt.Sprintf("Setup conflict: %s already sets %s; left it unchanged.", config, key))
	}
	return 0
}

// cmdStartup refreshes the stable copy after a plugin update and restores
// the badge. It does not create the copy: wiring stays opt-in via setup.
func cmdStartup(stderr io.Writer) int {
	stable, err := stableCopy()
	if err != nil {
		warn(stderr, "%v", err)
		return 1
	}
	if _, err := os.Stat(stable); err == nil {
		if err := installCopy(stable); err != nil {
			warn(stderr, "startup: could not refresh %s: %v", stable, err)
		}
		recordHerdrBin(stable, stderr)
	}
	if inHerdr() {
		restoreBadge()
	}
	return 0
}

// cmdUnwire removes the hook keys setup added, so slk falls back to its own
// notifications. Run it before uninstalling the plugin: slk's config would
// otherwise point at a deleted binary, and with notify_command set slk
// shows no notifications of its own. Keys set to anything else are left.
func cmdUnwire(stdout, stderr io.Writer) int {
	stable, err := stableCopy()
	if err != nil {
		warn(stderr, "%v", err)
		return 1
	}
	config := slkConfigPath()
	lines, err := readLines(config)
	if err != nil {
		warn(stderr, "unwire: could not read %s: %v", config, err)
		return 1
	}
	var removed, foreign []string
	for _, key := range hookKeys {
		i, value, ok := tomlFindNotificationsKey(lines, key)
		if !ok {
			continue
		}
		if value != hookValue(stable, key) {
			foreign = append(foreign, key)
			continue
		}
		lines = append(lines[:i], lines[i+1:]...)
		removed = append(removed, key)
	}
	if len(removed) > 0 {
		if err := backupFile(config); err != nil {
			warn(stderr, "unwire: could not back up %s: %v", config, err)
			return 1
		}
		if err := writeLines(config, lines); err != nil {
			warn(stderr, "unwire: could not update %s: %v", config, err)
			return 1
		}
		recordHooksChanged()
		report(stdout, fmt.Sprintf("Unwired slk from herdr in %s. Restart slk to apply.", config))
	} else if len(foreign) == 0 {
		report(stdout, "slk is not wired to herdr.")
	}
	for _, key := range foreign {
		report(stdout, fmt.Sprintf("Left %s in %s unchanged: it does not run this plugin.", key, config))
	}
	return 0
}
