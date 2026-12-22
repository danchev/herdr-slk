package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestFormatUnread(t *testing.T) {
	cases := []struct{ unread, other, want string }{
		{"3", "1", "3 +1"},
		{"3", "0", "3"},
		{"0", "2", "+2"},
		{"0", "0", ""},
		{"abc", "2", "+2"},
		{"", "", ""},
		{"-1", "007", "+7"},
	}
	for _, c := range cases {
		if got := formatUnread(c.unread, c.other); got != c.want {
			t.Errorf("formatUnread(%q, %q) = %q, want %q", c.unread, c.other, got, c.want)
		}
	}
}

func TestSlkCommandDefaultsToSlk(t *testing.T) {
	t.Setenv("HERDR_PLUGIN_CONFIG_DIR", t.TempDir())
	if got := slkCommand(); got != "slk" {
		t.Errorf("slkCommand() = %q, want slk", got)
	}
}

func TestSlkCommandReadsTheFirstLineOfTheConfigFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HERDR_PLUGIN_CONFIG_DIR", dir)
	os.WriteFile(filepath.Join(dir, "slk-command"), []byte("  /opt/slk --demo \nignored\n"), 0o644)
	if got := slkCommand(); got != "/opt/slk --demo" {
		t.Errorf("slkCommand() = %q", got)
	}
}

func TestShellQuote(t *testing.T) {
	if got := shellQuote("/My Dir/it's"); got != `'/My Dir/it'\''s'` {
		t.Errorf("shellQuote = %s", got)
	}
}

func TestTomlNotificationsValue(t *testing.T) {
	lines := []string{
		`notifications.enabled = true`,
		`[other]`,
		`status_command = 'x'`,
		`[ notifications ] # hooks`,
		`  notify_command   =  'y'  `,
	}
	if v, ok := tomlNotificationsValue(lines, "notify_command"); !ok || v != "'y'" {
		t.Errorf("notify_command = %q, %v", v, ok)
	}
	if v, ok := tomlNotificationsValue(lines, "enabled"); !ok || v != "true" {
		t.Errorf("enabled = %q, %v", v, ok)
	}
	if _, ok := tomlNotificationsValue(lines, "status_command"); ok {
		t.Error("status_command of [other] was seen as notifications.status_command")
	}
}

func TestTomlAddNotificationsLines(t *testing.T) {
	add := []string{"a = 1", "b = 2"}
	cases := []struct {
		name  string
		lines []string
		want  []string
	}{
		{"empty file", nil, []string{"[notifications]", "a = 1", "b = 2"}},
		{"under the header", []string{"[notifications]", "enabled = true", "[x]"},
			[]string{"[notifications]", "a = 1", "b = 2", "enabled = true", "[x]"}},
		{"appended section", []string{"[x]", "y = 1"},
			[]string{"[x]", "y = 1", "", "[notifications]", "a = 1", "b = 2"}},
		{"dotted root keys", []string{"notifications.c = 3", "[x]"},
			[]string{"notifications.a = 1", "notifications.b = 2", "notifications.c = 3", "[x]"}},
	}
	for _, c := range cases {
		if got := tomlAddNotificationsLines(c.lines, add); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestTomlStripComment(t *testing.T) {
	cases := map[string]string{
		`'"/a/slk-herdr" status' # herdr`: `'"/a/slk-herdr" status'`,
		`'a # not a comment'`:             `'a # not a comment'`,
		`"x \" # y" # z`:                  `"x \" # y"`,
		`true # on`:                       `true`,
		`'unterminated`:                   `'unterminated`,
	}
	for in, want := range cases {
		if got := tomlStripComment(in); got != want {
			t.Errorf("tomlStripComment(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestToastSound(t *testing.T) {
	cases := []struct{ setting, title, want string }{
		{"auto", "Acme: Alice", "request"},
		{"auto", "Acme: #general", "done"},
		{"auto", "Acme: Alice, Bob", "request"},
		{"auto", "slk", "request"},
		{"", "Acme: #ops", "done"},
		{"bogus", "Acme: #ops", "done"},
		{"none", "Acme: Alice", "none"},
		{"done", "Acme: Alice", "done"},
		{"request", "Acme: #general", "request"},
	}
	for _, c := range cases {
		if got := toastSound(c.setting, c.title); got != c.want {
			t.Errorf("toastSound(%q, %q) = %q, want %q", c.setting, c.title, got, c.want)
		}
	}
}

func TestConfigSettingSkipsBlankLinesAndFallsBack(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HERDR_PLUGIN_CONFIG_DIR", dir)
	os.WriteFile(filepath.Join(dir, "toast-sound"), []byte("\n  none \n"), 0o644)
	if got := configSetting("toast-sound", "auto"); got != "none" {
		t.Errorf("configSetting = %q, want none", got)
	}
	if got := configSetting("missing", "auto"); got != "auto" {
		t.Errorf("configSetting(missing) = %q, want auto", got)
	}
}

func TestPluginConfigDirFromTheRecordedFile(t *testing.T) {
	state, config := t.TempDir(), t.TempDir()
	t.Setenv("HERDR_PLUGIN_CONFIG_DIR", "")
	t.Setenv("HERDR_PLUGIN_STATE_DIR", state)
	os.WriteFile(filepath.Join(state, configDirFile), []byte(config+"\n"), 0o644)
	if got := pluginConfigDir(); got != config {
		t.Errorf("pluginConfigDir() = %q, want %q", got, config)
	}
}

func TestParseSlkVersion(t *testing.T) {
	v, ok := parseSlkVersion("slk 0.35.0 (commit c86c4234, built 2026-11-13T13:18:38Z)\nUnofficial Slack client.")
	if !ok || v != [3]int{0, 35, 0} {
		t.Errorf("parseSlkVersion = %v, %v", v, ok)
	}
	if v, ok := parseSlkVersion("slk v1.2.3"); !ok || v != [3]int{1, 2, 3} {
		t.Errorf("parseSlkVersion(v-prefixed) = %v, %v", v, ok)
	}
	if _, ok := parseSlkVersion("dev build"); ok {
		t.Error("parseSlkVersion accepted a string without a version")
	}
}

func TestVersionAtLeast(t *testing.T) {
	cases := []struct {
		v    [3]int
		want bool
	}{
		{[3]int{0, 31, 0}, true},
		{[3]int{0, 35, 2}, true},
		{[3]int{1, 0, 0}, true},
		{[3]int{0, 30, 9}, false},
		{[3]int{0, 9, 99}, false},
	}
	for _, c := range cases {
		if got := versionAtLeast(c.v, minSlk); got != c.want {
			t.Errorf("versionAtLeast(%v) = %v, want %v", c.v, got, c.want)
		}
	}
}

func TestParseEtime(t *testing.T) {
	cases := map[string]time.Duration{
		"05:07":       5*time.Minute + 7*time.Second,
		" 01:02:03\n": time.Hour + 2*time.Minute + 3*time.Second,
		"02-23:21:26": 2*24*time.Hour + 23*time.Hour + 21*time.Minute + 26*time.Second,
		"10-00:00:00": 10 * 24 * time.Hour,
	}
	for in, want := range cases {
		if got, err := parseEtime(in); err != nil || got != want {
			t.Errorf("parseEtime(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "12", "a:b", "x-01:02"} {
		if _, err := parseEtime(bad); err == nil {
			t.Errorf("parseEtime(%q) accepted bad input", bad)
		}
	}
}

func TestCheckLogCountsTheLastDay(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HERDR_PLUGIN_STATE_DIR", dir)
	now := time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC)
	log := now.Add(-48*time.Hour).Format(time.RFC3339) + " old\n" +
		now.Add(-2*time.Hour).Format(time.RFC3339) + " status: first\n" +
		now.Add(-time.Hour).Format(time.RFC3339) + " notify: second\n"
	os.WriteFile(filepath.Join(dir, logFile), []byte(log), 0o644)
	f, ok := checkLog(now)
	if !ok || f.level != levelWarn || f.msg != "2 warnings logged in the last day; the last: notify: second" {
		t.Errorf("checkLog = %+v, %v", f, ok)
	}
	os.WriteFile(filepath.Join(dir, logFile), []byte(now.Add(-48*time.Hour).Format(time.RFC3339)+" old\n"), 0o644)
	if f, ok := checkLog(now); !ok || f.level != levelOK {
		t.Errorf("checkLog with only old lines = %+v, %v", f, ok)
	}
}

func TestHooksChangedAtFallsBackToTheNewestBackup(t *testing.T) {
	state, xdg := t.TempDir(), t.TempDir()
	t.Setenv("HERDR_PLUGIN_STATE_DIR", state)
	t.Setenv("XDG_CONFIG_HOME", xdg)
	os.MkdirAll(filepath.Join(xdg, "slk"), 0o755)
	for _, name := range []string{"config.toml.bak.20261102190426", "config.toml.bak.20261105080000.1", "config.toml.bak.junk"} {
		os.WriteFile(filepath.Join(xdg, "slk", name), nil, 0o644)
	}
	got, ok := hooksChangedAt()
	want := time.Date(2026, 11, 5, 8, 0, 0, 0, time.Local)
	if !ok || !got.Equal(want) {
		t.Errorf("hooksChangedAt = %v, %v; want %v", got, ok, want)
	}
	recordHooksChanged()
	if got, ok := hooksChangedAt(); !ok || time.Since(got) > time.Minute {
		t.Errorf("hooksChangedAt after recordHooksChanged = %v, %v", got, ok)
	}
}

func TestWriteLinesKeepsTheFileMode(t *testing.T) {
	for _, mode := range []os.FileMode{0o644, 0o600, 0o640} {
		path := filepath.Join(t.TempDir(), "config.toml")
		if err := os.WriteFile(path, []byte("a = 1\n"), mode); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
		if err := writeLines(path, []string{"a = 2"}); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != mode {
			t.Errorf("mode %o became %o", mode, got)
		}
	}
}
