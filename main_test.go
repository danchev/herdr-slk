package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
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
