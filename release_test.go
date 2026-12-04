package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// semver is a version of the form MAJOR.MINOR.PATCH.
type semver [3]int

func parseSemver(s string) (semver, bool) {
	s = strings.TrimPrefix(s, "v")
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return semver{}, false
	}
	var v semver
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || strconv.Itoa(n) != p {
			return semver{}, false
		}
		v[i] = n
	}
	return v, true
}

func (a semver) compare(b semver) int {
	for i := range a {
		switch {
		case a[i] < b[i]:
			return -1
		case a[i] > b[i]:
			return 1
		}
	}
	return 0
}

func TestSemver(t *testing.T) {
	for _, s := range []string{"", "1", "1.2", "1.2.3.4", "a.b.c", "1.02.3", "1.-2.3"} {
		if _, ok := parseSemver(s); ok {
			t.Errorf("%q should not parse", s)
		}
	}
	order := []string{"0.0.5", "0.1.0", "0.1.1", "0.2.0", "0.10.0", "1.0.0"} // ascending
	for i, a := range order {
		for j, b := range order {
			va, _ := parseSemver(a)
			vb, _ := parseSemver(b)
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			if got := va.compare(vb); got != want {
				t.Errorf("compare(%s, %s) = %d, want %d", a, b, got, want)
			}
		}
	}
	if v, ok := parseSemver("v0.1.0"); !ok || v != (semver{0, 1, 0}) {
		t.Errorf("tag form: %v %v", v, ok)
	}
}

type config struct {
	Name       string `json:"name"`
	Identifier string `json:"identifier"`
	Version    string `json:"version"`
	Updates    struct {
		PublicKey string `json:"publicKey"`
		GitHub    string `json:"github"`
	} `json:"updates"`
}

func loadConfig(t *testing.T) config {
	t.Helper()
	b, err := os.ReadFile("mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var c config
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// The updater compares the version in mygo.json with the one of the latest
// release, and verifies archives with the public key built into the app.
func TestUpdateConfig(t *testing.T) {
	c := loadConfig(t)
	if c.Name != appName || c.Identifier != "com.culuagrok.notepadgo" {
		t.Errorf("name %q, identifier %q", c.Name, c.Identifier)
	}
	if _, ok := parseSemver(c.Version); !ok {
		t.Errorf("version %q is not MAJOR.MINOR.PATCH", c.Version)
	}
	if c.Updates.GitHub != "culuagrok/mygo-notepad" {
		t.Errorf("updates.github = %q", c.Updates.GitHub)
	}
	key, err := base64.StdEncoding.DecodeString(c.Updates.PublicKey)
	if err != nil || len(key) != 32 {
		t.Errorf("updates.publicKey is not a base64 Ed25519 public key: %v, %d bytes", err, len(key))
	}
}

// The changelog is what the update window shows: it needs a section for the
// version being released, and its sections go from newest to oldest.
func TestChangelog(t *testing.T) {
	c := loadConfig(t)
	b, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	var versions []semver
	var first string
	for _, m := range regexp.MustCompile(`(?m)^## \[?([0-9][^\]\s]*)`).FindAllStringSubmatch(string(b), -1) {
		v, ok := parseSemver(m[1])
		if !ok {
			t.Fatalf("heading %q is not a version", m[1])
		}
		if first == "" {
			first = m[1]
		}
		versions = append(versions, v)
	}
	if first != c.Version {
		t.Errorf("the newest changelog section is %q, mygo.json says %q", first, c.Version)
	}
	for i := 1; i < len(versions); i++ {
		if versions[i-1].compare(versions[i]) <= 0 {
			t.Errorf("changelog sections are not newest first at %v, %v", versions[i-1], versions[i])
		}
	}
}

// The release workflow names the archives people download, and builds the
// files the updater reads (mygo build -upload) from the same tag.
func TestReleaseWorkflowAssets(t *testing.T) {
	b, err := os.ReadFile(".github/workflows/release.yml")
	if err != nil {
		t.Fatal(err)
	}
	w := string(b)
	for _, want := range []string{
		`NotepadGo-$V-windows-amd64-portable.zip`,
		`NotepadGo-$V-linux-$a-portable.zip`,
		`NotepadGo-$V-macos-universal-portable.zip`,
		`build/darwin-universal/NotepadGo.app`,
		`mygo build -platform "${{ matrix.platform }}" -skip-notarize -skip-dmg -upload`,
		`MYGO_UPDATER_PRIVATE_KEY: ${{ secrets.MYGO_UPDATER_PRIVATE_KEY }}`,
		`--draft=false`,
		`upx --best --lzma`,
	} {
		if !strings.Contains(w, want) {
			t.Errorf("release.yml lacks %q", want)
		}
	}
	if regexp.MustCompile(`\bNotepad-|Notepad\.app`).MatchString(w) {
		t.Error("release.yml still uses the old app name Notepad")
	}
}

// The icon is built into the executable (mygo.json icon), so it must stay
// out of resources/, whose files ship next to the executable.
func TestIconNotShipped(t *testing.T) {
	b, err := os.ReadFile("mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Icon string `json:"icon"`
	}
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	if c.Icon == "" || strings.HasPrefix(filepath.ToSlash(c.Icon), "resources/") {
		t.Errorf("mygo.json icon = %q, want a path outside resources/", c.Icon)
	}
	if _, err := os.Stat(c.Icon); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat("resources/icon.png"); err == nil {
		t.Error("resources/icon.png would ship next to the executable")
	}
}

func TestAboutMessage(t *testing.T) {
	title, msg, detail := aboutMessage("0.1.0")
	if title != "About NotepadGo" || msg != "NotepadGo 0.1.0" || !strings.Contains(detail, "culuagrok/mygo-notepad") {
		t.Errorf("%q, %q, %q", title, msg, detail)
	}
}
