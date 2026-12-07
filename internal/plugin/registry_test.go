package plugin

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const registryJSON = `{
	"schemaVersion":1,"releaseTag":"plugins-v1","updatedAt":"2026-12-07T16:19:14Z",
	"plugins":[{
		"id":"yoho-radio","name":"Radio","version":"1.2.3","description":"互联网电台","category":"podcast",
		"minAppVersion":"0.1.21","license":"MIT","downloadUrl":"https://example.com/radio.zip",
		"sha256":"52728512b04901f8e3e415a551dcf7a0d645372fe9fbddac3806dca30598371c",
		"size":48196,"permissions":{"network":["radio.example.com"]},"navigationCount":5
	}]
}`

// Parsing the published format keeps the install metadata and allows filtering by registry fields.
func TestRegistryIndex(t *testing.T) {
	index, err := parseRegistry([]byte(registryJSON))
	if err != nil {
		t.Fatal(err)
	}
	if index.ReleaseTag != "plugins-v1" || index.UpdatedAt.IsZero() || len(index.Plugins) != 1 {
		t.Fatalf("unexpected index: %+v", index)
	}
	e := index.Plugins[0]
	if e.Version != "1.2.3" || e.DownloadURL != "https://example.com/radio.zip" || e.MinAppVersion != "0.1.21" ||
		e.Size != 48196 || e.License != "MIT" || e.NavigationCount != 5 || len(e.Permissions.Network) != 1 {
		t.Fatalf("missing install metadata: %+v", e)
	}
	for _, term := range []string{"RADIO", "yoho-radio", "互联网", "podcast"} {
		if !e.Matches(term, Podcast) || e.Matches(term, Global) {
			t.Errorf("incorrectly filtered %q", term)
		}
	}
	if e.Matches("unknown", "") {
		t.Error("matched an absent keyword")
	}
	if _, err := parseRegistry([]byte(strings.Replace(registryJSON, "52728512", "zz728512", 1))); err == nil {
		t.Error("accepted an invalid checksum")
	}
	if _, err := parseRegistry([]byte(strings.Replace(registryJSON, `"schemaVersion":1`, `"schemaVersion":2`, 1))); err == nil {
		t.Error("accepted an unsupported schema")
	}
}

// An HTTP failure, malformed index, or empty CDN response falls back to GitHub Raw.
func TestRegistryFallsBack(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"offline", http.StatusServiceUnavailable, ""},
		{"bad index", http.StatusOK, "{}"},
		{"empty index", http.StatusOK, `{"schemaVersion":1,"plugins":[]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("/cdn", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			})
			mux.HandleFunc("/raw", func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprint(w, registryJSON)
			})
			server := httptest.NewServer(mux)
			defer server.Close()
			index, err := fetchRegistry(server.URL+"/cdn", server.URL+"/raw")
			if err != nil || len(index.Plugins) != 1 || index.Plugins[0].ID != "yoho-radio" {
				t.Fatalf("fallback returned %+v, %v", index, err)
			}
		})
	}
}

// Only the archive matching the registry's SHA-256 can reach validation and be installed.
func TestRegistryVerifiesArchive(t *testing.T) {
	archive := makeZip(t, zipped{"plugin.json", goodManifest, 0}, zipped{"index.js", "", 0})
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/tampered" {
			w.Write([]byte("tampered"))
			return
		}
		w.Write(archive)
	}))
	defer server.Close()
	was := installClient
	installClient = server.Client()
	t.Cleanup(func() { installClient = was })
	entry := RegistryEntry{ID: "good", Name: "Good", Version: "1.0.0", DownloadURL: server.URL + "/valid", SHA256: fmt.Sprintf("%x", sha256.Sum256(archive))}
	dir := t.TempDir()
	p, err := FetchRegistryPlugin(entry, dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Install(dir); err != nil {
		t.Fatal(err)
	}
	got, err := Load(filepath.Join(dir, "good"), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if o := got.Origin(); o == nil || o.Registry != OfficialRegistry || o.Repo != "" || o.Version != entry.Version {
		t.Fatalf("origin = %+v", o)
	}
	entry.ID = "wrong"
	if p, err := FetchRegistryPlugin(entry, dir); err == nil {
		p.Discard()
		t.Fatal("accepted a manifest for another plugin")
	}
	entry.ID, entry.DownloadURL = "good", server.URL+"/tampered"
	if _, err := FetchRegistryPlugin(entry, dir); !errors.Is(err, ErrRegistryChecksum) {
		t.Fatalf("tampered archive returned %v", err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 || files[0].Name() != "good" {
		t.Fatalf("plugin directory after refusal: %v, %v", files, err)
	}
}

// A verified update replaces a legacy folder for the same manifest ID and preserves its plugin data.
func TestRegistryUpdatesImportedPlugin(t *testing.T) {
	archive := makeZip(t, zipped{"plugin.json", strings.Replace(goodManifest, "1.0.0", "1.1.0", 1), 0}, zipped{"index.js", "", 0})
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write(archive)
	}))
	defer server.Close()
	was := installClient
	installClient = server.Client()
	t.Cleanup(func() { installClient = was })
	dir, data := t.TempDir(), t.TempDir()
	root := filepath.Join(dir, "renamed")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "plugin.json"), []byte(goodManifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "index.js"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	old, err := Load(root, data)
	if err != nil {
		t.Fatal(err)
	}
	if err := old.SetSetting("region", "cn"); err != nil {
		t.Fatal(err)
	}
	entry := RegistryEntry{ID: "good", Name: "Good", Version: "1.1.0", DownloadURL: server.URL, SHA256: fmt.Sprintf("%x", sha256.Sum256(archive))}
	p, err := FetchRegistryPlugin(entry, dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.InstallRegistryUpdate(dir, old); err != nil {
		t.Fatal(err)
	}
	got := Discover(dir, data)
	if len(got) != 1 || got[0].Info().Version != entry.Version || got[0].Setting("region") != "cn" {
		t.Fatalf("lost the imported plugin or its settings after update: %+v", got)
	}
	if o := got[0].Origin(); o == nil || o.Registry != OfficialRegistry || o.Version != entry.Version {
		t.Fatalf("updated origin = %+v", o)
	}
}
