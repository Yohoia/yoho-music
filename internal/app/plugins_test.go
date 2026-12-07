package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/ui"

	"yoho-music/internal/music"
	"yoho-music/internal/plugin"
)

func fakeCommunity(t *testing.T, answer func() (*plugin.Registry, error)) *atomic.Int32 {
	t.Helper()
	asked := new(atomic.Int32)
	was := fetchCommunity
	t.Cleanup(func() { fetchCommunity = was })
	fetchCommunity = func() (*plugin.Registry, error) {
		asked.Add(1)
		return answer()
	}
	return asked
}

func listings(list ...plugin.RegistryEntry) func() (*plugin.Registry, error) {
	return func() (*plugin.Registry, error) { return &plugin.Registry{Plugins: list}, nil }
}

// openCommunity clicks Plugins in the sidebar and then the Community tab.
func openCommunity(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for _, label := range []string{"Plugins", "Community"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
}

// A community card installs and hot-registers its connector, and Remove takes it out immediately.
func TestCommunityInstallsAndRemoves(t *testing.T) {
	entry := plugin.RegistryEntry{ID: "market-radio", Name: "Market Radio", Version: "1.0.0"}
	asked := fakeCommunity(t, listings(entry))
	from := t.TempDir()
	if err := os.WriteFile(filepath.Join(from, "plugin.json"), []byte(`{"id":"market-radio","name":"Market Radio","version":"1.0.0"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(from, "index.js"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(filepath.Join(pluginsDir(), entry.ID)) })
	wasFetch, wasTrash := fetchRegistryPlugin, trashItem
	t.Cleanup(func() { fetchRegistryPlugin, trashItem = wasFetch, wasTrash })
	requested := make(chan string, 1)
	fetchRegistryPlugin = func(got plugin.RegistryEntry, dir string) (*plugin.Pending, error) {
		requested <- got.ID
		return plugin.Open(from, dir)
	}
	trashed := make(chan string, 1)
	trashItem = func(path string) error {
		trashed <- path
		return os.RemoveAll(path)
	}
	a := newTestApp()
	ch := posts(a)
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	openCommunity(t, tt)
	runPost(t, ch)
	settled(tt)
	if err := tt.Click("Install Market Radio"); err != nil {
		t.Fatal(err)
	}
	if got := wait(t, requested, "connector download"); got != entry.ID {
		t.Fatalf("downloaded %q", got)
	}
	runPost(t, ch)
	settled(tt)
	lib, state := a.registryPlugin(entry)
	if state != registryInstalled || lib == nil || !slices.Contains(a.libs, lib) || a.installer.open.Peek() {
		t.Fatal("connector did not register after one click")
	}
	if err := tt.Click("Remove Market Radio"); err != nil {
		t.Fatal(err)
	}
	if a.libOfAll(entry.ID) != nil {
		t.Fatal("connector remains registered after clicking Remove")
	}
	if got := wait(t, trashed, "connector folder"); got != filepath.Join(pluginsDir(), entry.ID) {
		t.Fatalf("trashed %q", got)
	}
	runPost(t, ch)
	if _, err := os.Stat(filepath.Join(pluginsDir(), entry.ID)); !os.IsNotExist(err) {
		t.Fatalf("plugin folder remains: %v", err)
	}
	a.open(route{page: pageHome})
	tt.Frame()
	a.back()
	settled(tt)
	if a.route.Peek().id != communityTab || asked.Load() != 1 || a.community.loading {
		t.Fatal("returning to the community did not reuse its successful index")
	}
}

// Retry reloads both an unavailable registry and an empty one, and Refresh fetches a new index.
func TestCommunityRetriesAndRefreshes(t *testing.T) {
	n := 0
	asked := fakeCommunity(t, func() (*plugin.Registry, error) {
		n++
		switch n {
		case 1:
			return nil, errors.New("registry unavailable")
		case 2:
			return &plugin.Registry{}, nil
		default:
			return &plugin.Registry{Plugins: []plugin.RegistryEntry{{ID: "radio", Name: "Radio"}}}, nil
		}
	})
	a := newTestApp()
	ch := posts(a)
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	openCommunity(t, tt)
	for _, label := range []string{"Retry", "Retry", "Refresh Registry"} {
		runPost(t, ch)
		settled(tt)
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	runPost(t, ch)
	if asked.Load() != 4 || len(a.community.index.Plugins) != 1 {
		t.Fatal("community did not load the index")
	}
}

// Confirming a manual install shows its card on the Installed tab.
func TestInstallShowsThePlugin(t *testing.T) {
	fakeCommunity(t, listings(plugin.RegistryEntry{ID: "radio", Name: "Radio"}))
	src := t.TempDir()
	os.WriteFile(filepath.Join(src, "plugin.json"), []byte(`{"id":"shown","name":"Shown"}`), 0o644)
	os.WriteFile(filepath.Join(src, "index.js"), []byte(""), 0o644)
	was := fetchPlugin
	defer func() { fetchPlugin = was }()
	fetchPlugin = func(_, dir string) (*plugin.Pending, error) { return plugin.Open(src, dir) }
	a := newTestApp()
	ch := posts(a)
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	openCommunity(t, tt)
	runPost(t, ch)
	tt.Frame()
	a.installRepo("x/radio")
	runPost(t, ch)
	settled(tt)
	if err := tt.Click("Install Shown"); err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	until(t, ch, func() bool { return a.installer.marked == "shown" })
	tt.Frame()
	if a.route.Peek() != (route{page: pagePlugins, src: "fake"}) {
		t.Errorf("shows %+v, not the Installed tab", a.route.Peek())
	}
	if _, ok := tt.Find("Enable Shown"); !ok {
		t.Errorf("the plugin isn't on the tab: %q", tt.Texts())
	}

	if err := tt.Click("Community"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.installer.marked != "" {
		t.Error("still marked after leaving the tab")
	}
	settled(tt)
}

// A plugin installed below the fold scrolls into view, clear of the player bar.
// Scrolled as little as showed it, it ended at the window's foot, under the bar.
func TestInstalledScrollsIntoView(t *testing.T) {
	a := newTestApp()
	for i := range 10 {
		s := newFakeSource(fmt.Sprintf("p%d", i))
		s.info.Name = fmt.Sprintf("P%d", i)
		s.info.Settings = []music.Setting{{Key: "k", Label: "Key"}, {Key: "r", Label: "Region", Help: fmt.Sprintf("Help %d", i)}}
		addFake(a, s)
	}
	a.enabledChanged()
	last := a.allLibs[len(a.allLibs)-1]
	a.route.Set(route{page: pagePlugins, src: "fake", id: communityTab})
	const h = 800
	tt := ui.NewTester(a.view, 1200, h)
	settled(tt)
	a.showInstalled(last.id)
	settled(tt)
	head, ok1 := tt.Find("View details for " + last.name())
	foot, ok2 := tt.Find("Configure " + last.name())
	if !ok1 || !ok2 {
		t.Fatalf("the card isn't there: %q", tt.Texts())
	}
	top := float32(detailHeaderHeight)
	if head.Y < top || foot.Y+foot.H > h-playerBarHeight {
		t.Errorf("the card runs from %v to %v, outside %v to %v", head.Y, foot.Y+foot.H, top, h-playerBarHeight)
	}
}

// Typing and clicking a category filter the local catalog without making another request.
func TestCommunitySearch(t *testing.T) {
	asked := fakeCommunity(t, listings(
		plugin.RegistryEntry{ID: "alpha", Name: "Alpha", Description: "国内音乐", Category: plugin.Domestic},
		plugin.RegistryEntry{ID: "radio", Name: "Radio", Description: "国内电台", Category: plugin.Podcast},
	))
	a := newTestApp()
	ch := posts(a)
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	openCommunity(t, tt)
	runPost(t, ch)
	settled(tt)
	if err := tt.Click("Search Plugins"); err != nil {
		t.Fatal(err)
	}
	tt.Type("RADIO")
	settled(tt)
	if _, ok := tt.Find("Install Radio"); !ok {
		t.Fatal("matching action is hidden")
	}
	if _, ok := tt.Find("Install Alpha"); ok {
		t.Fatal("nonmatching action remains")
	}
	if err := tt.Click("Domestic"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if _, ok := tt.Find("Install Radio"); ok {
		t.Fatal("podcast action remains under Domestic")
	}
	if err := tt.Click("Clear Search"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if _, ok := tt.Find("Install Alpha"); !ok || asked.Load() != 1 || a.community.loading {
		t.Fatal("clear did not reuse the filtered local index")
	}
}

// Registry state follows the plugin ID and manifest version even for a manual GitHub install.
func TestRegistryMatchesInstalledID(t *testing.T) {
	a := newTestApp()
	p := githubPlugin(t)
	lib := addFake(a, p)
	id := lib.id
	for _, tc := range []struct {
		id, version string
		want        registryStatus
	}{
		{"different-id", "2", registryAvailable},
		{id, p.Info().Version, registryInstalled},
		{id, "9.0.0", registryUpdate},
	} {
		gotLib, got := a.registryPlugin(plugin.RegistryEntry{ID: tc.id, Version: tc.version})
		if got != tc.want || (tc.want != registryAvailable && gotLib != lib) {
			t.Errorf("%s %s: got %v, want %v", tc.id, tc.version, got, tc.want)
		}
	}
}

// Clicking a plugin card opens its 2-column detail dialog with capabilities,
// settings, and actions, and Close dismisses it.
func TestPluginDetailDialogConfig(t *testing.T) {
	a := newTestApp()
	ch := posts(a)
	src := newFakeSource("radio-plus")
	src.info.Name = "Radio Plus"
	src.info.Version = "2.1.0"
	src.info.Settings = []music.Setting{{Key: "region", Label: "Region"}}
	kept := make(chan string, 1)
	src.setSetting = func(key, value string) error {
		kept <- key + "=" + value
		return nil
	}
	addFake(a, src)
	tt := pluginsView(a, 900)
	settled(tt)
	if err := tt.Click("View details for Radio Plus"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if !a.pluginDetail.open.Peek() {
		t.Fatal("detail dialog did not open")
	}
	r, ok := tt.Find("Region")
	if !ok {
		t.Fatalf("plugin setting missing in detail dialog: %q", tt.Texts())
	}
	tt.ClickAt(ui.Point{X: r.X + 20, Y: r.Y + r.H + 18})
	tt.Type("Tokyo")
	tt.Key(0, ui.KeyEnter)
	if got := wait(t, kept, "saved setting"); got != "region=Tokyo" {
		t.Fatalf("saved %q", got)
	}
	runPost(t, ch)
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if a.pluginDetail.open.Peek() {
		t.Fatal("detail dialog stayed open after Close")
	}
}

// Typing in the Installed tab's capsule search filters cards immediately, and
// Clear Search restores them.
func TestPluginInstalledSearchFilter(t *testing.T) {
	a := newTestApp()
	s1 := newFakeSource("alpha")
	s1.info.Name = "Alpha Wave"
	addFake(a, s1)
	s2 := newFakeSource("beta")
	s2.info.Name = "Beta Beats"
	addFake(a, s2)
	tt := pluginsView(a, 900)
	settled(tt)
	if err := tt.Click("Search Plugins"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Beta")
	settled(tt)
	if _, ok := tt.Find("View details for Beta Beats"); !ok {
		t.Fatalf("matching plugin hidden: %q", tt.Texts())
	}
	if _, ok := tt.Find("View details for Alpha Wave"); ok {
		t.Error("non-matching plugin still shown")
	}
	if err := tt.Click("Clear Search"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if _, ok := tt.Find("View details for Alpha Wave"); !ok {
		t.Error("plugin did not return after clearing search")
	}
}

// Updating from a community detail dialog stages the registry entry for that installed ID.
func TestCommunityDetailDialogUpdates(t *testing.T) {
	a := newTestApp()
	lib := addFake(a, githubPlugin(t))
	entry := plugin.RegistryEntry{ID: lib.id, Name: "Registry Radio", Version: "9.0.0"}
	fakeCommunity(t, listings(entry))
	fetched := make(chan plugin.RegistryEntry, 1)
	was := fetchRegistryPlugin
	defer func() { fetchRegistryPlugin = was }()
	fetchRegistryPlugin = func(entry plugin.RegistryEntry, dir string) (*plugin.Pending, error) {
		fetched <- entry
		return nil, plugin.ErrRegistryChecksum
	}
	ch := posts(a)
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	openCommunity(t, tt)
	runPost(t, ch)
	settled(tt)
	if err := tt.Click("View details for Registry Radio"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if !a.pluginDetail.open.Peek() {
		t.Fatal("community detail dialog did not open")
	}
	if err := tt.Click("Update Registry Radio"); err != nil {
		t.Fatal(err)
	}
	if got := wait(t, fetched, "registry update"); got.ID != entry.ID || got.Version != entry.Version {
		t.Fatalf("downloaded %s %s", got.ID, got.Version)
	}
	runPost(t, ch)
	if a.libOfAll(lib.id) != lib || a.installer.updateErr[lib.id] == "" {
		t.Fatal("a failed update did not preserve the installed library and report its error")
	}
}

// Hovering an installed plugin card reveals its soft-red remove button, which
// asks for confirmation and removes the plugin when confirmed.
func TestPluginHoverRemoveButton(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "disk")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "plugin.json"), []byte(`{"id":"disk","name":"Disk"}`), 0o644)
	os.WriteFile(filepath.Join(dir, "index.js"), []byte(""), 0o644)
	p, err := plugin.Load(dir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	trashed := make(chan string, 1)
	wasConfirm, wasTrash := confirmRemovePlugin, trashItem
	defer func() { confirmRemovePlugin, trashItem = wasConfirm, wasTrash }()
	confirmRemovePlugin = func(a *app, name string, yes func()) { yes() }
	trashItem = func(path string) error { trashed <- path; return nil }

	a := newTestApp()
	lib := addFake(a, p)
	a.plugins = append(a.plugins, p)
	tt := pluginsView(a, 900)
	settled(tt)
	card, ok := tt.Find("View details for Disk")
	if !ok {
		t.Fatalf("missing Disk card: %q", tt.Texts())
	}
	tt.MoveTo(ui.Point{X: card.X + 10, Y: card.Y + 10})
	settled(tt)
	if err := tt.Click("Remove Disk"); err != nil {
		t.Fatalf("hover remove button failed: %v", err)
	}
	if slices.Contains(a.allLibs, lib) {
		t.Error("plugin still installed after clicking hover remove button")
	}
	if got := wait(t, trashed, "trashed plugin folder"); got != dir {
		t.Errorf("trashed %q, want %q", got, dir)
	}
}

// Capsule segmented controls in the independent Settings window switch Now
// Playing Style and Quality immediately, and About's Open Plugins navigates
// to the Plugins page.
func TestSettingsCapsuleControls(t *testing.T) {
	a := newTestApp()
	tt := ui.NewTester(a.settingsView, 780, 700)
	settled(tt)
	if err := tt.Click("Vinyl"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.settings.PlayerStyle != "vinyl" {
		t.Fatalf("player style = %q, want vinyl", a.settings.PlayerStyle)
	}
	if err := tt.Click("Playback"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if err := tt.Click("Lossless"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.settings.Quality != "lossless" {
		t.Fatalf("quality = %q, want lossless", a.settings.Quality)
	}
	if err := tt.Click("About"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if err := tt.Click("Open Plugins"); err != nil {
		t.Fatal(err)
	}
	if a.route.Peek().page != pagePlugins {
		t.Fatalf("route = %+v, want pagePlugins", a.route.Peek())
	}
}

// With MM_FRAMES set, saves the Plugins page (Community tab), light and dark.
func TestCommunityFrame(t *testing.T) {
	dir := framesDir(t)
	for _, dark := range []bool{false, true} {
		a := newTestApp()
		a.community.index = &plugin.Registry{Plugins: []plugin.RegistryEntry{
			{ID: "music", Name: "网易云音乐", Version: "0.1.14", Category: plugin.Domestic, Description: "网易云音乐音源连接器"},
			{ID: "youtube", Name: "YouTube Music", Version: "0.1.1", Category: plugin.Global, Description: "YouTube Music 音源连接器"},
			{ID: "podcasts", Name: "小宇宙", Version: "0.1.1", Category: plugin.Podcast, Description: "小宇宙播客连接器"},
		}}
		a.route.Set(route{page: pagePlugins, src: "fake", id: communityTab})
		tt := ui.NewTester(a.view, 1180, 780)
		tt.SetDark(dark)
		settled(tt)
		name := "community.png"
		if dark {
			name = "community-dark.png"
		}
		saveFrame(t, dir, name, tt.Image())
	}
}
