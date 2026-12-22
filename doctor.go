package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// minSlk is the oldest slk with status_command.
var minSlk = [3]int{0, 31, 0}

type level int

const (
	levelOK level = iota
	levelWarn
	levelFail
)

// finding is one doctor check: what was found and, when it is a problem,
// how to fix it.
type finding struct {
	level level
	msg   string
	fix   string
}

func ok(format string, args ...any) finding {
	return finding{level: levelOK, msg: fmt.Sprintf(format, args...)}
}

func problem(l level, fix, format string, args ...any) finding {
	return finding{level: l, msg: fmt.Sprintf(format, args...), fix: fix}
}

// cmdDoctor is the slk.doctor action. Inside a herdr client it opens the
// doctor popup, which runs the checks itself; otherwise, or when herdr
// cannot open the popup, it prints the report (which `herdr plugin log
// list` records) and shows a one-line summary as a toast. With --pause it
// is the popup: it prints the report and waits for Enter.
func cmdDoctor(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "--pause" {
		writeReport(stdout, doctorChecks())
		fmt.Fprint(stdout, "\nPress Enter to close. ")
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		return 0
	}
	if inHerdr() && os.Getenv("HERDR_PLUGIN_ID") != "" {
		if _, err := herdr("plugin", "pane", "open", "--plugin", os.Getenv("HERDR_PLUGIN_ID"),
			"--entrypoint", "doctor", "--focus"); err == nil {
			return 0
		}
	}
	findings := doctorChecks()
	writeReport(stdout, findings)
	if inHerdr() {
		showToast("slk doctor", toastSummary(findings), "")
	}
	return 0
}

// problems counts the findings that need fixing.
func problems(findings []finding) int {
	n := 0
	for _, f := range findings {
		if f.level != levelOK {
			n++
		}
	}
	return n
}

// summary is the report's last line: all good, or how many problems.
func summary(findings []finding) string {
	switch n := problems(findings); n {
	case 0:
		return "All good."
	case 1:
		return "1 problem."
	default:
		return fmt.Sprintf("%d problems.", n)
	}
}

// toastSummary is summary, pointing at the full report in the plugin log.
func toastSummary(findings []finding) string {
	if problems(findings) == 0 {
		return summary(findings)
	}
	return summary(findings) + " See `herdr plugin log list --plugin slk`."
}

func writeReport(w io.Writer, findings []finding) {
	fmt.Fprintln(w, "slk doctor")
	fmt.Fprintln(w)
	for _, f := range findings {
		tag := map[level]string{levelOK: "ok  ", levelWarn: "warn", levelFail: "FAIL"}[f.level]
		fmt.Fprintf(w, "  %s  %s\n", tag, f.msg)
		if f.fix != "" {
			fmt.Fprintf(w, "        -> %s\n", f.fix)
		}
	}
	fmt.Fprintf(w, "\n%s\n", summary(findings))
}

// doctorChecks runs every check, in the order a user would fix them.
func doctorChecks() []finding {
	var out []finding
	out = append(out, checkSlk()...)
	out = append(out, checkStableCopy())
	out = append(out, checkSlkConfig()...)
	out = append(out, checkHerdrConfig()...)
	if inHerdr() {
		if f, ok := checkSlkRestart(); ok {
			out = append(out, f)
		}
	}
	if f, ok := checkLog(time.Now()); ok {
		out = append(out, f)
	}
	return out
}

// checkSlk finds the slk the toggle starts and checks its version.
func checkSlk() []finding {
	const fix = "Install slk 0.31.0 or newer, or put its full path in " +
		"\"$(herdr plugin config-dir slk)/slk-command\"."
	fields := strings.Fields(slkCommand())
	if len(fields) == 0 {
		fields = []string{"slk"}
	}
	path, found := findSlkBinary(fields[0])
	if !found {
		return []finding{problem(levelFail, fix, "slk not found as %q", fields[0])}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, _ := exec.CommandContext(ctx, path, "--version").Output()
	version, okVersion := parseSlkVersion(string(out))
	if !okVersion {
		return []finding{problem(levelWarn, fix, "%s: cannot tell its version", path)}
	}
	if !versionAtLeast(version, minSlk) {
		return []finding{problem(levelFail, fix, "%s is slk %d.%d.%d; status_command needs 0.31.0 or newer",
			path, version[0], version[1], version[2])}
	}
	return []finding{ok("slk %d.%d.%d at %s", version[0], version[1], version[2], path)}
}

// findSlkBinary resolves the command the toggle starts slk with. The
// toggle runs it in your shell, whose PATH can hold more than the herdr
// server's (eg. a server started by launchd lacks Homebrew's), so a name
// herdr's PATH lacks is looked up again through your login shell.
func findSlkBinary(name string) (string, bool) {
	if path, err := exec.LookPath(name); err == nil {
		return path, true
	}
	shell := os.Getenv("SHELL")
	if shell == "" || strings.Contains(name, "/") {
		return "", false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// shellQuote suits sh, zsh, bash and fish alike; "$1" would not.
	out, err := exec.CommandContext(ctx, shell, "-lc", "command -v "+shellQuote(name)).Output()
	if err != nil {
		return "", false
	}
	path := strings.TrimSpace(string(out))
	if !filepath.IsAbs(path) {
		return "", false
	}
	return path, true
}

var slkVersionRe = regexp.MustCompile(`\bslk v?(\d+)\.(\d+)\.(\d+)`)

// parseSlkVersion reads `slk --version`, eg. "slk 0.35.0 (commit ...)".
func parseSlkVersion(s string) ([3]int, bool) {
	m := slkVersionRe.FindStringSubmatch(s)
	if m == nil {
		return [3]int{}, false
	}
	var v [3]int
	for i := range v {
		v[i], _ = strconv.Atoi(m[i+1])
	}
	return v, true
}

func versionAtLeast(v, min [3]int) bool {
	for i := range v {
		if v[i] != min[i] {
			return v[i] > min[i]
		}
	}
	return true
}

// checkStableCopy checks the copy slk's hooks run exists and is this build.
func checkStableCopy() finding {
	const fix = "Run `herdr plugin action invoke slk.setup`."
	stable, err := stableCopy()
	if err != nil {
		return problem(levelFail, fix, "%v", err)
	}
	theirs, err := os.ReadFile(stable)
	if err != nil {
		return problem(levelFail, fix, "the copy slk's hooks run is missing: %s", stable)
	}
	self, err := selfPath()
	if err != nil {
		return ok("the copy slk's hooks run is installed")
	}
	if same, _ := sameFile(self, stable); same {
		return ok("the copy slk's hooks run is installed")
	}
	mine, err := os.ReadFile(self)
	if err == nil && !bytes.Equal(mine, theirs) {
		return problem(levelWarn, fix, "the copy slk's hooks run is older than the installed plugin")
	}
	return ok("the copy slk's hooks run is up to date")
}

// checkSlkConfig checks slk's config runs this plugin's hooks and has
// notifications on.
func checkSlkConfig() []finding {
	const setupFix = "Run `herdr plugin action invoke slk.setup`, then restart slk."
	config := slkConfigPath()
	lines, err := readLines(config)
	if err != nil {
		return []finding{problem(levelFail, "", "cannot read %s: %v", config, err)}
	}
	stable, err := stableCopy()
	if err != nil {
		return nil
	}
	var out []finding
	for _, key := range hookKeys {
		value, set := tomlNotificationsValue(lines, key)
		switch {
		case !set:
			out = append(out, problem(levelFail, setupFix, "%s is not set in %s", key, config))
		case value != hookValue(stable, key):
			out = append(out, problem(levelWarn,
				"Remove it and run `herdr plugin action invoke slk.setup`, or keep your own command.",
				"%s in %s runs something else: %s", key, config, value))
		default:
			out = append(out, ok("%s runs the plugin", key))
		}
	}
	if value, _ := tomlNotificationsValue(lines, "enabled"); value != "true" {
		out = append(out, problem(levelWarn,
			"Set `enabled = true` under [notifications] in "+config+", then restart slk.",
			"slk's notifications are off, so there are no toasts (the badge still works)"))
	} else {
		out = append(out, ok("slk's notifications are on"))
	}
	return out
}

// herdrConfigPath is herdr's config.toml, where herdr itself looks for it.
func herdrConfigPath() string {
	if p := os.Getenv("HERDR_CONFIG_PATH"); p != "" {
		return p
	}
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "herdr", "config.toml")
}

// checkHerdrConfig looks for the toggle key and the sidebar badge in
// herdr's config. It reads the text, not the TOML, so it only spots their
// absence.
func checkHerdrConfig() []finding {
	config := herdrConfigPath()
	lines, err := readLines(config)
	if err != nil {
		return []finding{problem(levelWarn, "", "cannot read %s: %v", config, err)}
	}
	has := func(s string) bool {
		for _, l := range lines {
			if code, _, _ := strings.Cut(l, "#"); strings.Contains(code, s) {
				return true
			}
		}
		return false
	}
	// A '#' in the token's colour would cut the line above, so look for the
	// badge in the whole line once it is not a comment.
	hasBadge := false
	for _, l := range lines {
		if t := strings.TrimSpace(l); !strings.HasPrefix(t, "#") && strings.Contains(t, "$slk_unread") {
			hasBadge = true
			break
		}
	}
	var out []finding
	if has(`"slk.toggle"`) {
		out = append(out, ok("a key runs slk.toggle"))
	} else {
		out = append(out, problem(levelWarn,
			"Add a [[keys.command]] with command = \"slk.toggle\" to "+config+" (see the README).",
			"no key runs slk.toggle"))
	}
	if hasBadge {
		out = append(out, ok("the Space sidebar shows $slk_unread"))
	} else {
		out = append(out, problem(levelWarn,
			"Add { token = \"$slk_unread\" } to [ui.sidebar.spaces] rows in "+config+" (see the README).",
			"the Space sidebar does not show $slk_unread, so the badge is invisible"))
	}
	return out
}

// checkSlkRestart warns when a running slk started before setup or unwire
// last changed its hooks: slk reads them only at startup. ok is false when
// slk is not running or either time is unknown.
func checkSlkRestart() (finding, bool) {
	pane, found, err := findSlkPane()
	if err != nil || !found {
		return finding{}, false
	}
	changed, known := hooksChangedAt()
	if !known {
		return finding{}, false
	}
	started, err := slkStartTime(pane.PaneID)
	if err != nil {
		return finding{}, false
	}
	if changed.After(started) {
		return problem(levelWarn, "Quit slk and start it again.",
			"slk in pane %s started before its hooks were last changed, so it runs the old ones", pane.PaneID), true
	}
	return ok("slk in pane %s started after its hooks were last changed", pane.PaneID), true
}

// hooksChangedFile records when setup or unwire last changed slk's hooks.
// The config's own mtime will not do: slk rewrites its config itself, eg.
// when it saves the theme.
const hooksChangedFile = "hooks-changed"

// hooksChangedAt is when setup or unwire last changed slk's hooks: the
// time they recorded, or for a 0.0.1 setup, the newest backup they made.
func hooksChangedAt() (time.Time, bool) {
	if dir, err := stateDir(); err == nil {
		if data, err := os.ReadFile(filepath.Join(dir, hooksChangedFile)); err == nil {
			if t, err := time.Parse(time.RFC3339, strings.TrimSpace(string(data))); err == nil {
				return t, true
			}
		}
	}
	backups, _ := filepath.Glob(slkConfigPath() + ".bak.*")
	var newest time.Time
	for _, b := range backups {
		stamp := strings.TrimPrefix(b, slkConfigPath()+".bak.")
		stamp, _, _ = strings.Cut(stamp, ".")
		if t, err := time.ParseInLocation("20060102150405", stamp, time.Local); err == nil && t.After(newest) {
			newest = t
		}
	}
	return newest, !newest.IsZero()
}

// recordHooksChanged notes that slk's hooks just changed. Best effort.
func recordHooksChanged() {
	if dir, err := stateDir(); err == nil {
		_ = os.WriteFile(filepath.Join(dir, hooksChangedFile), []byte(time.Now().Format(time.RFC3339)+"\n"), 0o644)
	}
}

// slkStartTime is when the slk in a pane started, from ps.
func slkStartTime(paneID string) (time.Time, error) {
	procs, _, err := paneForeground(paneID)
	if err != nil {
		return time.Time{}, err
	}
	for _, p := range procs {
		if p.Name != "slk" || p.PID <= 0 {
			continue
		}
		out, err := exec.Command("ps", "-o", "etime=", "-p", strconv.Itoa(p.PID)).Output()
		if err != nil {
			return time.Time{}, err
		}
		elapsed, err := parseEtime(string(out))
		if err != nil {
			return time.Time{}, err
		}
		return time.Now().Add(-elapsed), nil
	}
	return time.Time{}, errors.New("no slk process")
}

// parseEtime reads ps's elapsed time, "[[dd-]hh:]mm:ss", on macOS and Linux.
func parseEtime(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	days := 0
	if d, rest, found := strings.Cut(s, "-"); found {
		n, err := strconv.Atoi(d)
		if err != nil {
			return 0, fmt.Errorf("bad etime %q", s)
		}
		days, s = n, rest
	}
	parts := strings.Split(s, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, fmt.Errorf("bad etime %q", s)
	}
	secs := 0
	for _, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return 0, fmt.Errorf("bad etime %q", s)
		}
		secs = secs*60 + n
	}
	return time.Duration(days)*24*time.Hour + time.Duration(secs)*time.Second, nil
}

// checkLog reports warnings the hooks logged in the last day: slk discards
// their output, so the log is where their failures show up. ok is false
// when there is no log.
func checkLog(now time.Time) (finding, bool) {
	dir, found := logDir()
	if !found {
		return finding{}, false
	}
	path := filepath.Join(dir, logFile)
	lines, err := readLines(path)
	if err != nil || len(lines) == 0 {
		return finding{}, false
	}
	recent, last := 0, ""
	for _, l := range lines {
		stamp, msg, _ := strings.Cut(l, " ")
		t, err := time.Parse(time.RFC3339, stamp)
		if err != nil || now.Sub(t) > 24*time.Hour {
			continue
		}
		recent++
		last = msg
	}
	if recent == 0 {
		return ok("no warnings logged in the last day"), true
	}
	return problem(levelWarn, "See "+path+".",
		"%d warnings logged in the last day; the last: %s", recent, last), true
}
