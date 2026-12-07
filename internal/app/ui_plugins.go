package app

import (
	"hash/fnv"
	"log"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/local"
	"yoho-music/internal/plugin"
)

// The Plugins page sits inside the centered 78% paper column under the detail
// return top bar: a 2-column refined card grid with capsule tab filters,
// capsule search, and a 2-column detail & configuration dialog (left 224pt
// info/action rail + right capabilities, permissions, folders and settings).

// communityTab is the id of the Plugins page's route on its Community tab; on
// Installed, it has none. In the route, back goes to the tab it was on.
const communityTab = "community"

// fetchCommunity lists a page of the plugins on GitHub; tests replace it.
var fetchCommunity = plugin.Community

// communityFresh is how long a list stays good. GitHub's search allows few
// requests a minute without the listener's token.
const communityFresh = time.Hour

// communityState is what the Plugins page has of the plugins on GitHub: those a
// search found, or all of them, a page at a time.
type communityState struct {
	query    *ui.Signal[string] // what's written in the search field
	searched string             // what the list is of: "" for all
	at       time.Time          // when its first page came, zero until it has
	list     []plugin.Listing
	pages    int // how many pages of it came
	paged    paged
	gen      int // counts the lists asked for, for an answer about one before to be dropped
	rev      *ui.Signal[int]
}

func (d *communityState) init() {
	if d.query == nil {
		d.query = ui.NewSignal("")
	}
	if d.rev == nil {
		d.rev = ui.NewSignal(0)
	}
}

// pluginDetailState holds the currently inspected plugin (installed or community)
// for the 2-column detail & configuration dialog.
type pluginDetailState struct {
	open    *ui.Signal[bool]
	rev     *ui.Signal[int]
	libID   string
	listing *plugin.Listing
}

func (d *pluginDetailState) init() {
	if d.open == nil {
		d.open = ui.NewSignal(false)
	}
	if d.rev == nil {
		d.rev = ui.NewSignal(0)
	}
}

func (a *app) ensurePluginQuery() *ui.Signal[string] {
	if a.pluginQuery == nil {
		a.pluginQuery = ui.NewSignal("")
	}
	return a.pluginQuery
}

func (a *app) openPluginDetail(lib *library) {
	if lib == nil {
		return
	}
	d := &a.pluginDetail
	d.init()
	d.libID = lib.id
	d.listing = nil
	d.open.Set(true)
	bump(d.rev)
}

func (a *app) openListingDetail(l plugin.Listing) {
	d := &a.pluginDetail
	d.init()
	lc := l
	d.libID = ""
	d.listing = &lc
	d.open.Set(true)
	bump(d.rev)
}

func (a *app) closePluginDetail() {
	d := &a.pluginDetail
	d.init()
	d.open.Set(false)
}

func (a *app) libOfAll(id string) *library {
	for _, lib := range a.allLibs {
		if lib.id == id {
			return lib
		}
	}
	return nil
}

// loadCommunity shows the list of the Community tab, asking GitHub for it anew
// unless it did a while ago.
func (a *app) loadCommunity() {
	d := &a.community
	d.init()
	if d.paged.loading || !d.at.IsZero() && time.Since(d.at) < communityFresh {
		return
	}
	a.searchCommunity(d.searched)
}

// searchCommunity lists the plugins query finds, all of them for "", from their
// first page.
func (a *app) searchCommunity(query string) {
	d := &a.community
	d.init()
	d.searched, d.list, d.pages, d.paged, d.at = strings.TrimSpace(query), nil, 0, paged{}, time.Time{}
	d.gen++
	bump(d.rev)
	a.moreCommunity()
}

// moreCommunity asks GitHub for the next page of the list.
func (a *app) moreCommunity() {
	d := &a.community
	d.init()
	if d.paged.loading {
		return
	}
	d.paged.loading, d.paged.err = true, ""
	bump(d.rev)
	query, gen := d.searched, d.gen
	page := d.pages + 1
	fetch := fetchCommunity // here, for a test may change it as one before it waits
	go func() {
		got, err := fetch(query, page)
		a.post(func() {
			if d.gen != gen {
				return // the list asked for since takes its place
			}
			d.paged.loading = false
			if err != nil {
				log.Printf("listing plugins: %v", err)
				d.paged.err = T("Couldn't load the plugins")
				bump(d.rev)
				return
			}
			if page == 1 {
				d.at = time.Now()
			}
			// The stars, which order the list, may have moved one already listed
			// onto this page.
			for _, l := range got.Listings {
				if !slices.ContainsFunc(d.list, func(m plugin.Listing) bool { return strings.EqualFold(m.Repo, l.Repo) }) {
					d.list = append(d.list, l)
				}
			}
			d.pages = page
			d.paged.loaded, d.paged.more = true, got.More && len(got.Listings) > 0
			bump(d.rev)
		})
	}()
}

// installedRepos are the repositories the plugins installed came from, in lower
// case, as GitHub takes owner/repo in any.
func (a *app) installedRepos() map[string]bool {
	repos := map[string]bool{}
	for _, lib := range a.allLibs {
		if p := pluginOf(lib); p != nil {
			if o := p.Origin(); o != nil {
				repos[strings.ToLower(o.Repo)] = true
			}
		}
	}
	return repos
}

// pluginsPage is the plugins installed, or those on GitHub, centered in the 78%
// paper column with capsule filters, capsule search, and a 2-column card grid.
func (a *app) pluginsPage() {
	p := a.pal
	a.community.init()
	a.ensurePluginQuery()
	top, bottom := a.insets()
	isCommunity := ui.NewMemo(func() bool {
		return a.route.Get().id == communityTab
	})

	ui.ScrollView().Key("plugins").TrackScroll(a.pageScroll).Style(
		style.Grow(1),
		style.Padding(top+pageGap, 0, bottom+48, 0),
	).ScrollbarInsets(style.Pad(top, 0, bottom, 0)).Children(func() {
		paperWrap(func() {
			ui.Text(T("Plugins")).Style(
				style.FontSize(22), style.FontWeight(600), style.TextColor(p.text),
				style.SingleLine(true), style.Margin(0, 0, 14, 0),
			)

			// Toolbar: capsule filter tabs on the left, capsule search + primary install button on the right.
			ui.Row().Style(style.Align(style.Center), style.Gap(12), style.Margin(0, 0, 10, 0)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(6), style.NoShrink(true)).Children(func() {
					a.marketFilterPill(p, T("Installed"), func() string {
						a.libsRev.Get()
						n := 0
						for _, lib := range a.allLibs {
							if lib.id != local.ID || a.local != nil {
								n++
							}
						}
						return strconv.Itoa(n)
					}, func() bool { return !isCommunity.Get() }, func() {
						a.choosePluginsTab(false)
					})
					a.marketFilterPill(p, T("Community"), func() string {
						a.community.rev.Get()
						if !a.community.paged.loaded {
							return ""
						}
						return strconv.Itoa(len(a.community.list))
					}, isCommunity.Get, func() {
						a.choosePluginsTab(true)
					})
				})

				ui.Spacer()

				ui.Row().Style(style.Align(style.Center), style.Gap(8), style.NoShrink(true)).Children(func() {
					ui.DynamicOn(isCommunity.Get, func(comm bool) {
						if comm {
							a.communitySearch(p)
						} else {
							a.installedSearch(p)
						}
					})
					a.installMenu(p)
				})
			})

			dashedDivider(p.line).Style(style.Margin(6, 0, 18, 0))

			ui.DynamicOn(isCommunity.Get, func(comm bool) {
				if comm {
					a.communityPlugins(p)
				} else {
					a.installedPlugins(p)
				}
			})
		})
	})
}

func (a *app) marketFilterPill(p palette, label string, countFn func() string, selected func() bool, onClick func()) {
	b := ui.ButtonBase().Key("tab-" + label).Style(
		style.Height(30), style.Padding(0, 14), style.Radius(15), style.Gap(6),
		style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true),
		style.Dynamic(func() style.Attr {
			if selected() {
				return style.Of(
					style.Background(p.button),
					style.Hover(style.Background(pillButtonHover)),
				)
			}
			return style.Of(
				style.Background(p.sidebar),
				style.Hover(style.Background(p.hover)),
			)
		}),
		style.Pressed(style.Scale(0.96)),
		headerBtnTransition,
	).FocusRing(false).Label(label)
	b.Children(func() {
		ui.Text(label).Style(
			style.FontSize(12), style.FontWeight(500), style.SingleLine(true),
			style.TextColor(func() style.Color {
				if selected() {
					return p.onButton
				}
				return p.muted
			}),
		)
		ui.Show(func() bool { return countFn() != "" }, func() {
			ui.Text(countFn).Style(
				style.FontSize(11.5), style.FontWeight(500), style.FontFeatures("tnum"), style.SingleLine(true),
				style.TextColor(func() style.Color {
					if selected() {
						return p.onButton
					}
					return p.faint
				}),
			)
		})
	})
	b.OnClick(onClick)
}

// choosePluginsTab shows the Plugins page's Community tab, or else Installed, in
// place of the one showing: back goes to the page before, not the other tab.
func (a *app) choosePluginsTab(community bool) {
	r := a.route.Peek()
	r.id = ""
	if community {
		r.id = communityTab
	}
	a.route.Set(r)
	a.installer.marked = ""
	bump(a.installer.rev)
	a.load(r)
}

// marketSearchField builds a capsule search input shared by the Installed and Community tabs.
func (a *app) marketSearchField(p palette, key string, query *ui.Signal[string], onSubmit func()) {
	focused := ui.NewSignal(false)
	clearable := ui.NewMemo(func() bool { return query.Get() != "" })

	field := ui.Row().Key(key).Style(
		style.Width(224), style.Height(32), style.Radius(16), style.Align(style.Stretch), style.NoShrink(true),
		style.BorderWidth(1),
		style.Dynamic(func() style.Attr {
			if focused.Get() {
				return style.Of(
					style.Background(p.bg),
					style.BorderColor(p.accent),
				)
			}
			return style.Of(style.Background(p.sidebar), style.BorderColor(p.line))
		}),
	)
	field.Children(func() {
		in := ui.TextInputBase(query).Placeholder(T("Search Plugins"))
		if onSubmit != nil {
			in.OnSubmit(onSubmit)
		}
		in.Key("input").
			Label(T("Search Plugins")).
			Style(
				style.Grow(1), style.MinWidth(0), style.PaddingStart(30), style.FontSize(12),
				style.PaddingEnd(func() float32 {
					if clearable.Get() {
						return 28
					}
					return 12
				}),
			).
			OnFocus(func(f bool) { focused.Set(f) })
		ui.Icon(iconSearch).Style(style.Width(13), style.Height(13), style.TextColor(p.muted), style.Position(style.Absolute), style.Left(11), style.Top(9.5)).IgnoreInput(true)
		ui.Show(clearable.Get, func() {
			x := ui.ButtonBase().Key("clear").Style(
				style.Width(22), style.Height(22),
				style.Align(style.Center), style.Justify(style.Center),
				style.Position(style.Absolute), style.Right(5), style.Top(5),
			).KeepFocus().FocusRing(false).Label(T("Clear Search"))
			hovered := ui.NewSignal(false)
			x.OnHover(func(in bool) { hovered.Set(in) })
			x.Children(func() {
				ui.Box().Style(
					style.Width(14), style.Height(14), style.Radius(7),
					style.Align(style.Center), style.Justify(style.Center),
					style.Background(func() style.Color {
						if hovered.Get() {
							return p.muted
						}
						return p.faint
					}),
				).Children(func() {
					ui.Icon(iconX).Style(style.Width(8), style.Height(8), style.TextColor(p.bg))
				})
			})
			x.OnClick(func() {
				query.Set("")
			})
		})
	})
}

func (a *app) installedSearch(p palette) {
	a.marketSearchField(p, "installed-search", a.ensurePluginQuery(), nil)
}

// communitySearch is the field that searches the plugins on GitHub, as Enter
// is pressed, its few searches a minute not going on each letter. Emptied, by
// its button or by hand, the list is of them all again.
func (a *app) communitySearch(p palette) {
	d := &a.community
	d.init()
	ui.Watch(d.query.Get, func(raw, _ string) {
		if strings.TrimSpace(raw) == "" && d.searched != "" {
			a.searchCommunity("")
		}
	})
	a.marketSearchField(p, "community-search", d.query, func() {
		if q := strings.TrimSpace(d.query.Peek()); q != d.searched {
			a.searchCommunity(q)
		}
	})
}

// communityPlugins is the plugins on GitHub, or those a search found, in a
// 2-column refined card grid, more loading as the page nears its end.
func (a *app) communityPlugins(p palette) {
	d := &a.community
	d.init()
	ui.Text(T("Plugins made by others bring music from more places. Install only those you trust.")).
		Style(style.FontSize(12.5), style.TextColor(p.muted), style.LineHeight(1.45), style.Margin(0, 0, 14, 0))

	type viewState struct {
		mode     int
		gen      int
		searched string
	}
	stateMemo := ui.NewMemo(func() viewState {
		d.rev.Get()
		switch {
		case !d.paged.loaded && d.paged.loading:
			return viewState{mode: 0, gen: d.gen}
		case !d.paged.loaded && d.paged.err != "":
			return viewState{mode: 1, gen: d.gen}
		case !d.paged.loaded:
			return viewState{mode: 2, gen: d.gen}
		case len(d.list) == 0 && d.searched != "":
			return viewState{mode: 3, gen: d.gen, searched: d.searched}
		case len(d.list) == 0:
			return viewState{mode: 4, gen: d.gen}
		default:
			return viewState{mode: 5, gen: d.gen}
		}
	})

	ui.DynamicOn(stateMemo.Get, func(st viewState) {
		switch st.mode {
		case 0:
			a.pluginMarketSkeleton(a.pageShimmer(), 6)
		case 1:
			ui.Column().Style(style.Padding(40, 0), style.Gap(12), style.Align(style.Center)).Children(func() {
				ui.Text(func() string { d.rev.Get(); return d.paged.err }).Style(style.FontSize(13), style.TextColor(p.muted))
				pillButton(nil, T("Retry"), p.subtle, p.text).Key("retry").OnClick(func() {
					a.moreCommunity()
				})
			})
		case 2:
		case 3:
			a.empty(Tf("No plugins found for “%s”", st.searched))
		case 4:
			a.empty(T("No plugins yet"))
		case 5:
			installedMemo := ui.NewMemoFunc(func() map[string]bool {
				a.libsRev.Get()
				return a.installedRepos()
			}, func(x, y map[string]bool) bool {
				if len(x) != len(y) {
					return false
				}
				for k, v := range x {
					if y[k] != v {
						return false
					}
				}
				return true
			})
			reposMemo := ui.NewMemoFunc(func() []string {
				d.rev.Get()
				out := make([]string, len(d.list))
				for i := range d.list {
					out[i] = d.list[i].Repo
				}
				return out
			}, slices.Equal)
			ui.Box().Key(st.gen).Style(
				style.Columns(style.Repeat(2, style.Fr(1))),
				style.GapX(16), style.GapY(16),
			).Children(func() {
				ui.For(reposMemo, func(repo string) string { return repo }, func(repo string) {
					idx := slices.IndexFunc(d.list, func(m plugin.Listing) bool { return m.Repo == repo })
					if idx < 0 {
						return
					}
					l := d.list[idx]
					a.listingCard(&l, func() bool { return installedMemo.Get()[strings.ToLower(l.Repo)] })
				})
			})
			a.pageFoot(func() paged {
				d.rev.Get()
				return d.paged
			}, a.moreCommunity)
		}
	})
}

// installedPlugins renders the installed sources in a 2-column refined card grid,
// filtered live by the toolbar search query.
func (a *app) installedPlugins(p palette) {
	q := a.ensurePluginQuery()
	libs := ui.NewMemoFunc(func() []*library {
		a.libsRev.Get()
		term := strings.ToLower(strings.TrimSpace(q.Get()))
		var out []*library
		for _, lib := range a.allLibs {
			if lib.id == local.ID && a.local == nil {
				continue
			}
			if term != "" {
				from, _ := pluginFrom(lib)
				hay := strings.ToLower(strings.Join([]string{lib.name(), lib.id, from, T("Local Files"), T("Built-in")}, " "))
				if !strings.Contains(hay, term) {
					continue
				}
			}
			out = append(out, lib)
		}
		return out
	}, slices.Equal)

	emptyMemo := ui.NewMemo(func() bool { return len(libs.Get()) == 0 })
	ui.DynamicOn(emptyMemo.Get, func(empty bool) {
		if empty {
			ui.Column().Style(style.Padding(48, 16), style.Gap(10), style.Align(style.Center)).Children(func() {
				ui.Box().Style(
					style.Width(48), style.Height(48), style.Radius(12),
					style.Background(p.sidebar), style.Align(style.Center), style.Justify(style.Center),
				).Children(func() {
					ui.Icon(iconSearch).Style(style.Width(22), style.Height(22), style.TextColor(p.muted))
				})
				ui.Text(func() string {
					if term := strings.TrimSpace(q.Get()); term != "" {
						return Tf("No plugins found for “%s”", term)
					}
					return T("No plugins yet")
				}).Style(style.FontSize(16), style.FontWeight(600), style.TextColor(p.text))
				ui.Show(func() bool { return strings.TrimSpace(q.Get()) != "" }, func() {
					pillButton(nil, T("Clear Search"), p.subtle, p.text).Key("empty-clear").OnClick(func() {
						q.Set("")
					})
				})
			})
			return
		}
		ui.Box().Key("installed").Style(
			style.Columns(style.Repeat(2, style.Fr(1))),
			style.GapX(16), style.GapY(16),
		).Children(func() {
			ui.For(libs, func(lib *library) *library { return lib }, func(lib *library) {
				if lib.id == local.ID {
					a.localCard(lib, p)
					return
				}
				a.pluginCard(lib, p)
			})
		})
	})
}

// pluginTileSize is the size of the 46pt icon tray at the start of a plugin card.
const pluginTileSize = 46

// pluginCard is a refined 2-column market card for an installed plugin. Clicking
// the card opens the 2-column detail & configuration dialog with full capabilities,
// permissions, and plugin settings.
func (a *app) pluginCard(lib *library, p palette) {
	info := lib.src.Info()
	enabled := ui.NewMemo(func() bool {
		a.libsRev.Get()
		return a.pluginEnabled(lib)
	})
	g, guards := lib.src.(guarded)
	asks := guards && (len(g.Permissions().Network) > 0 || len(g.Permissions().Process) > 0)

	// A source not yet used hasn't said who's signed in: asked now, its
	// badge and detail dialog reflect the signed-in account.
	ui.Watch(func() bool {
		lib.accountRev.Get()
		return enabled.Get() && lib.account == nil && lib.accountUnknown()
	}, func(want, _ bool) {
		if want {
			a.loadAccount(lib)
		}
	})

	from, repoURL := pluginFrom(lib)
	originLabel := T("From this computer")
	if repoURL != "" {
		originLabel = T("GitHub")
	}

	a.marketCardFrame(p, lib, enabled.Get, func(cardHovered *ui.Signal[bool]) {
		// Header: 46pt icon tray + title/verified badge + top-right status/update & switch.
		ui.Row().Style(style.Gap(12), style.Align(style.Center)).Children(func() {
			headBtn := ui.ButtonBase().Key("open-head").Style(
				style.Grow(1), style.Shrink(1), style.MinWidth(0),
				style.Gap(12), style.Align(style.Center), style.Justify(style.Start),
			).FocusRing(false).Label(Tf("View details for %s", lib.name()))
			headBtn.Children(func() {
				a.pluginIconTray(lib, pluginTileSize, 12)
				ui.Column().Style(
					style.Height(pluginTileSize), style.Grow(1), style.Shrink(1), style.MinWidth(0),
					style.Padding(2, 0), style.Justify(style.SpaceBetween),
				).Children(func() {
					ui.Text(lib.name()).Style(style.FontSize(16), style.FontWeight(700), style.TextColor(p.text), style.SingleLine(true))
					ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
						ui.Icon(iconCheck).Style(style.Width(13), style.Height(13), style.TextColor(marketSuccessColor), style.NoShrink(true))
						ui.Text(originLabel).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(marketSuccessColor), style.SingleLine(true))
					})
				})
			})
			headBtn.OnClick(func() { a.openPluginDetail(lib) })

			ui.Row().Style(style.Gap(8), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				hasUpdate := ui.NewMemo(func() bool {
					a.settingsRev.Get()
					a.installer.init()
					a.installer.rev.Get()
					plug := pluginOf(lib)
					if plug == nil || plug.Origin() == nil {
						return false
					}
					v, ok := a.settings.PluginUpdates[lib.id]
					return ok && plugin.IsNewer(v, plug.Origin().Version)
				})
				ui.Show(hasUpdate.Get, func() {
					a.pluginUpdateButton(lib)
				}, func() {
					a.pluginStatusBadge(lib, enabled, p)
				})
				a.pluginSwitch(lib)
			})
		})

		// Description / notices area (opens detail dialog on click).
		descBtn := ui.ButtonBase().Key("open-desc").Style(
			style.Direction(style.Vertical), style.Align(style.Stretch), style.Justify(style.Start),
			style.Gap(6), style.Grow(1), style.MinHeight(38),
		).FocusRing(false).Label(Tf("Configure %s", lib.name()))
		descBtn.Children(func() {
			summary := T("Music source plugin")
			if from != "" && repoURL == "" {
				summary = from
			}
			ui.Text(summary).Style(style.FontSize(13), style.TextColor(marketDescColor), style.LineHeight(1.45), style.MaxLines(2))
			ui.Show(func() bool {
				a.libsRev.Get()
				lib.accountRev.Get()
				return enabled.Get() && lib.needsSetup
			}, func() {
				notice(p, func() string {
					a.libsRev.Get()
					lib.accountRev.Get()
					return setupNotice(lib, lib.src.Info())
				})
			})
			a.pluginUpdateError(lib, p)
		})
		descBtn.OnClick(func() { a.openPluginDetail(lib) })

		// Footer: kind tag, GitHub repo link, account name, version, settings hint + menu & hover soft-red trash.
		ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(10), style.Grow(1), style.Shrink(1), style.MinWidth(0)).Children(func() {
				ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
					ui.Icon(iconPlug).Style(style.Width(12.5), style.Height(12.5), style.TextColor(marketKindColor), style.NoShrink(true))
					ui.Text(T("Sources")).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(marketKindColor), style.SingleLine(true))
				})
				if repoURL != "" {
					ui.Link(from, repoURL).Style(style.FontSize(12), style.TextColor(p.muted), style.SingleLine(true)).Tooltip(T("Open on GitHub"))
				}
				ui.Show(func() bool {
					lib.accountRev.Get()
					return enabled.Get() && lib.account != nil
				}, func() {
					ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
						ui.Icon(iconUser).Style(style.Width(12), style.Height(12), style.TextColor(p.muted), style.NoShrink(true))
						ui.Text(func() string {
							lib.accountRev.Get()
							if lib.account != nil && lib.account.Name != "" {
								return lib.account.Name
							}
							return T("Signed In")
						}).Style(style.FontSize(12), style.TextColor(p.muted), style.SingleLine(true))
					})
				})
				if info.Version != "" {
					ver := info.Version
					if !strings.HasPrefix(ver, "v") {
						ver = "v" + ver
					}
					ui.Text(ver).Style(style.Font("SF Mono"), style.FontSize(11.5), style.FontFeatures("tnum"), style.TextColor(p.muted), style.SingleLine(true))
				}
				if asks || len(info.Settings) > 0 {
					ui.Icon(iconSettings).Style(style.Width(12.5), style.Height(12.5), style.TextColor(p.faint), style.NoShrink(true))
				}
			})

			ui.Row().Style(style.Gap(4), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				a.pluginMenu(lib, p)
				if pluginOf(lib) != nil {
					a.pluginHoverRemoveButton(lib, cardHovered)
				}
			})
		})
	})
}

func (a *app) pluginStatusBadge(lib *library, enabled *ui.Memo[bool], p palette) {
	statusMode := ui.NewMemo(func() int {
		lib.accountRev.Get()
		if !enabled.Get() {
			return 0 // off
		}
		if lib.account != nil {
			return 1 // signed in
		}
		if lib.can("signIn") && !lib.accountUnknown() {
			return 2 // signed out
		}
		return 3 // installed
	})
	ui.DynamicOn(statusMode.Get, func(m int) {
		switch m {
		case 0:
			ui.Text(T("Off")).Style(style.FontSize(12), style.TextColor(p.faint), style.SingleLine(true))
		case 1:
			ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
				ui.Icon(iconCheck).Style(style.Width(13), style.Height(13), style.TextColor(marketSuccessColor), style.NoShrink(true))
				ui.Text(T("Signed In")).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(marketSuccessColor), style.SingleLine(true))
			})
		case 2:
			ui.Text(T("Signed Out")).Style(style.FontSize(12), style.TextColor(p.muted), style.SingleLine(true))
		default:
			ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
				ui.Icon(iconCheck).Style(style.Width(12.5), style.Height(12.5), style.TextColor(p.muted), style.NoShrink(true))
				ui.Text(T("Installed")).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(p.muted), style.SingleLine(true))
			})
		}
	})
}

// pluginHoverRemoveButton is the soft-red circular trash button revealed when
// hovering an installed plugin card.
func (a *app) pluginHoverRemoveButton(lib *library, cardHovered *ui.Signal[bool]) {
	in := &a.installer
	in.init()
	disabled := ui.NewMemo(func() bool {
		a.libsRev.Get()
		in.rev.Get()
		last := len(a.libs) == 1 && a.libs[0] == lib
		return last || in.updating[lib.id]
	})
	b := ui.ButtonBase().Key("hover-remove").Style(
		style.Width(30), style.Height(30), style.Radius(15), style.NoShrink(true),
		style.Align(style.Center), style.Justify(style.Center),
		style.Background(style.Transparent),
		style.Hover(style.Background(marketSoftRedHover)),
		style.Pressed(style.Scale(0.92)),
		ui.LiveOpacity(func() float32 {
			if !cardHovered.Get() || disabled.Get() {
				return 0
			}
			return 1
		}),
		hoverColor120,
	).FocusRing(false).Disabled(func() bool {
		return !cardHovered.Get() || disabled.Get()
	}).Label(Tf("Remove %s", lib.name())).Tooltip(T("Remove Plugin"))
	b.Children(func() {
		ui.Icon(iconTrash).Style(style.Width(15), style.Height(15), style.TextColor(marketSoftRed))
	})
	b.OnClick(func() {
		confirmRemovePlugin(a, lib.name(), func() { a.removePlugin(lib) })
	})
}

// localCard is the built-in local music source card in the 2-column market grid.
func (a *app) localCard(lib *library, p palette) {
	enabled := ui.NewMemo(func() bool {
		a.libsRev.Get()
		return a.pluginEnabled(lib)
	})
	folders := ui.NewMemoFunc(func() []string {
		a.localRev.Get()
		return a.local.Folders()
	}, slices.Equal)

	a.marketCardFrame(p, lib, enabled.Get, func(_ *ui.Signal[bool]) {
		ui.Row().Style(style.Gap(12), style.Align(style.Center)).Children(func() {
			headBtn := ui.ButtonBase().Key("open-head").Style(
				style.Grow(1), style.Shrink(1), style.MinWidth(0),
				style.Gap(12), style.Align(style.Center), style.Justify(style.Start),
			).FocusRing(false).Label(Tf("View details for %s", T("Local Files")))
			headBtn.Children(func() {
				ui.Box().Style(
					style.Width(pluginTileSize), style.Height(pluginTileSize), style.Radius(12), style.NoShrink(true),
					style.Background(marketTrayBg), style.Align(style.Center), style.Justify(style.Center),
				).Children(func() {
					ui.Icon(iconNote).Style(style.Width(22), style.Height(22), style.TextColor(p.text))
				})
				ui.Column().Style(
					style.Height(pluginTileSize), style.Grow(1), style.Shrink(1), style.MinWidth(0),
					style.Padding(2, 0), style.Justify(style.SpaceBetween),
				).Children(func() {
					ui.Text(T("Local Files")).Style(style.FontSize(16), style.FontWeight(700), style.TextColor(p.text), style.SingleLine(true))
					ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
						ui.Icon(iconCheck).Style(style.Width(13), style.Height(13), style.TextColor(marketSuccessColor), style.NoShrink(true))
						ui.Text(T("Built-in")).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(marketSuccessColor), style.SingleLine(true))
					})
				})
			})
			headBtn.OnClick(func() { a.openPluginDetail(lib) })

			ui.Row().Style(style.Gap(8), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
					ui.Icon(iconCheck).Style(style.Width(12.5), style.Height(12.5), style.TextColor(p.muted), style.NoShrink(true))
					ui.Text(T("Installed")).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(p.muted), style.SingleLine(true))
				})
				a.pluginSwitch(lib)
			})
		})

		descBtn := ui.ButtonBase().Key("open-desc").Style(
			style.Direction(style.Vertical), style.Align(style.Stretch), style.Justify(style.Start),
			style.Grow(1), style.MinHeight(38),
		).FocusRing(false).Label(Tf("Configure %s", T("Local Files")))
		descBtn.Children(func() {
			ui.Text(func() string {
				a.localRev.Get()
				f := folders.Get()
				if a.local.Scanning() {
					return T("Looking for music…")
				}
				if len(f) > 0 {
					return Tf("%d songs found", a.local.TrackCount())
				}
				return T("Add the folders where your music lives")
			}).Style(style.FontSize(13), style.TextColor(marketDescColor), style.LineHeight(1.45), style.MaxLines(2))
		})
		descBtn.OnClick(func() { a.openPluginDetail(lib) })

		ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Row().Style(style.Gap(10), style.Align(style.Center), style.Grow(1), style.MinWidth(0)).Children(func() {
				ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
					ui.Icon(iconPlug).Style(style.Width(12.5), style.Height(12.5), style.TextColor(marketKindColor), style.NoShrink(true))
					ui.Text(T("Sources")).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(marketKindColor), style.SingleLine(true))
				})
				ui.Show(func() bool { return len(folders.Get()) > 0 }, func() {
					ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
						ui.Icon(iconFolder).Style(style.Width(12), style.Height(12), style.TextColor(p.muted), style.NoShrink(true))
						ui.Text(func() string { return strconv.Itoa(len(folders.Get())) }).Style(style.FontSize(12), style.FontFeatures("tnum"), style.TextColor(p.muted))
					})
				})
			})
			ui.Show(enabled.Get, func() {
				addBtn := ui.ButtonBase().Key("add-folder").Style(
					style.Height(26), style.Padding(0, 10), style.Radius(13),
					style.Align(style.Center), style.Justify(style.Center),
					style.Background(p.sidebar), style.BorderWidth(1), style.BorderColor(p.line),
					style.Hover(style.Background(p.hover)),
					style.Pressed(style.Scale(0.96)),
				).FocusRing(false).Label(T("Add Folder…"))
				addBtn.Children(func() {
					ui.Text(T("Add Folder…")).Style(style.FontSize(11.5), style.FontWeight(500), style.TextColor(p.text), style.SingleLine(true))
				})
				addBtn.OnClick(func() { a.addMusicFolder() })
			})
		})
	})
}

// marketCardFrame is the r=16pt refined market card shell shared by installed
// cards, with hover border lift, disabled dimming, and just-installed highlight
// + scroll-into-view.
func (a *app) marketCardFrame(p palette, lib *library, enabledFn func() bool, content func(cardHovered *ui.Signal[bool])) {
	in := &a.installer
	in.init()
	hovered := ui.NewSignal(false)
	marked := ui.AnimateTo(func() float32 {
		in.rev.Get()
		return boolTo(in.marked == lib.id)
	}, ui.Animation{Duration: 240 * time.Millisecond})

	card := ui.Column().Key(lib.id).Style(
		style.Radius(16),
		style.Padding(18),
		style.Gap(14),
		style.Background(marketCardBg),
		style.BorderWidth(1),
		style.BorderColor(func() style.Color {
			m := marked.Get()
			if m > 0.001 {
				return p.line.Mix(p.accent, m)
			}
			if hovered.Get() {
				return marketCardBorderHover
			}
			return p.line
		}),
		style.Dynamic(func() style.Attr {
			m := marked.Get()
			if m <= 0.001 {
				return style.Of()
			}
			return style.Shadow(style.BoxShadow{Spread: 3 * m, Color: p.accent.Alpha(0.16 * m)})
		}),
		ui.LiveOpacity(func() float32 {
			if !enabledFn() {
				return 0.62
			}
			return 1
		}),
	)
	card.OnHover(func(over bool) { hovered.Set(over) })

	ui.Watch(func() bool {
		in.rev.Get()
		return in.marked == lib.id && in.reveal
	}, func(reveal, _ bool) {
		if reveal {
			in.reveal = false
			card.ScrollIntoView(ui.ScrollIntoViewOptions{Align: style.Center, Animation: &ui.Smooth})
		}
	})

	card.Children(func() {
		content(hovered)
	})
}

// listingCard is a Community GitHub plugin in the 2-column refined card grid.
func (a *app) listingCard(l *plugin.Listing, installedFn func() bool) {
	p := a.pal
	in := &a.installer
	in.init()
	listing := *l
	repo := listing.Repo
	name := listing.Name
	hovered := ui.NewSignal(false)

	card := ui.Column().Key(repo).Style(
		style.Padding(18), style.Gap(14), style.Radius(16),
		style.Background(marketCardBg),
		style.BorderWidth(1),
		style.BorderColor(func() style.Color {
			if hovered.Get() {
				return marketCardBorderHover
			}
			return p.line
		}),
	)
	card.OnHover(func(over bool) { hovered.Set(over) })
	card.Children(func() {
		// Header row: 46pt icon tray + title/owner + Installed badge or Install pill.
		ui.Row().Style(style.Gap(12), style.Align(style.Center)).Children(func() {
			headBtn := ui.ButtonBase().Key("open-head").Style(
				style.Grow(1), style.Shrink(1), style.MinWidth(0),
				style.Gap(12), style.Align(style.Center), style.Justify(style.Start),
			).FocusRing(false).Label(Tf("View details for %s", name))
			headBtn.Children(func() {
				a.listingIconTray(listing, pluginTileSize, 12)
				ui.Column().Style(
					style.Height(pluginTileSize), style.Grow(1), style.Shrink(1), style.MinWidth(0),
					style.Padding(2, 0), style.Justify(style.SpaceBetween),
				).Children(func() {
					ui.Text(name).Style(style.FontSize(16), style.FontWeight(700), style.TextColor(p.text), style.SingleLine(true))
					ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
						ui.Icon(iconGlobe).Style(style.Width(12.5), style.Height(12.5), style.TextColor(marketSuccessColor), style.NoShrink(true))
						ui.Text(listing.Owner).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(marketSuccessColor), style.SingleLine(true))
					})
				})
			})
			headBtn.OnClick(func() { a.openListingDetail(listing) })

			ui.Show(installedFn, func() {
				ui.Row().Style(style.Gap(4), style.Align(style.Center), style.Height(28), style.NoShrink(true)).Children(func() {
					ui.Icon(iconCheck).Style(style.Width(13), style.Height(13), style.TextColor(marketSuccessColor))
					ui.Text(T("Installed")).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(marketSuccessColor))
				})
			}, func() {
				busy := ui.NewMemo(func() bool {
					in.rev.Get()
					return in.busy && strings.EqualFold(in.repo.Get(), repo)
				})
				btn := ui.ButtonBase().Key("install").Style(
					style.Height(28), style.Padding(0, 14), style.Radius(14),
					style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true),
					style.Background(p.button), style.TextColor(p.onButton),
					style.Hover(style.Background(pillButtonHover)),
					style.Pressed(style.Scale(0.96)),
					style.Opacity(func() float32 {
						if busy.Get() {
							return 0.55
						}
						return 1
					}),
					pillBtnTransition,
				).FocusRing(false).Label(Tf("Install %s", name)).Disabled(busy.Get)
				btn.Children(func() {
					ui.Text(func() string {
						if busy.Get() {
							return T("Downloading…")
						}
						return T("Install")
					}).Style(style.FontSize(12), style.FontWeight(600), style.SingleLine(true))
				})
				btn.OnClick(func() {
					if !busy.Peek() {
						a.installRepo(repo)
					}
				})
			})
		})

		// Description (opens detail dialog on click).
		desc := listing.Description
		if desc == "" {
			desc = listing.Repo
		}
		descBtn := ui.ButtonBase().Key("open-desc").Style(
			style.Direction(style.Vertical), style.Align(style.Stretch), style.Justify(style.Start),
			style.Grow(1), style.MinHeight(38),
		).FocusRing(false).Label(name)
		descBtn.Children(func() {
			ui.Text(desc).Style(style.FontSize(13), style.TextColor(marketDescColor), style.LineHeight(1.45), style.MaxLines(2))
		})
		descBtn.OnClick(func() { a.openListingDetail(listing) })

		// Footer metadata: Sources kind + Stars + GitHub repo link.
		ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
			ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
				ui.Icon(iconPlug).Style(style.Width(12.5), style.Height(12.5), style.TextColor(marketKindColor), style.NoShrink(true))
				ui.Text(T("Sources")).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(marketKindColor), style.SingleLine(true))
			})
			ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
				ui.Icon(iconStar).Style(style.Width(12.5), style.Height(12.5), style.TextColor(p.faint), style.NoShrink(true))
				ui.Text(count(listing.Stars)).Style(style.FontSize(12), style.FontFeatures("tnum"), style.TextColor(p.muted), style.SingleLine(true))
			})
			ui.Spacer()
			ui.Link(listing.Repo, listing.URL).Style(
				style.Font("SF Mono"), style.FontSize(11.5), style.TextColor(p.muted), style.SingleLine(true), style.Shrink(1), style.MinWidth(0),
			).Tooltip(T("Open on GitHub"))
		})
	})
}

// pluginDetailDialog is the 2-column detail & configuration modal: a blurred
// backdrop (glass.Blur{Radius: 8}), left 224pt identity/facts/action rail, and
// right scrollable capabilities, permissions, folders, and plugin settings pane.
func (a *app) pluginDetailDialog(p palette) {
	d := &a.pluginDetail
	d.init()

	type detailKey struct {
		libID string
		repo  string
	}
	keyMemo := ui.NewMemo(func() detailKey {
		d.rev.Get()
		a.libsRev.Get()
		if d.libID != "" {
			if a.libOfAll(d.libID) != nil {
				return detailKey{libID: d.libID}
			}
			return detailKey{}
		}
		if d.listing != nil {
			return detailKey{repo: d.listing.Repo}
		}
		return detailKey{}
	})

	ui.DialogBase(d.open, func(backdrop, panel ui.Element) {
		backdrop.Style(style.Background(dialogBackdropTint)).Material(glass.Blur{Radius: 8})
		panel.Key("plugin-detail").Style(
			style.Width(style.Percent(92)),
			style.MaxWidth(680),
			style.MaxHeight(style.Percent(88)),
			style.MinHeight(400),
			style.Background(p.bg),
			style.BorderWidth(1),
			style.BorderColor(p.line),
			style.Radius(20),
			style.Overflow(style.Clip),
			style.Shadow(style.BoxShadow{Y: 14, Blur: 28, Color: dialogLightShadow}),
			dialogAnim,
			style.Enter(style.Opacity(0), style.Scale(0.94)),
			style.Exit(style.Opacity(0), style.Scale(0.96)),
		)

		ui.DynamicOn(keyMemo.Get, func(k detailKey) {
			if k.libID != "" {
				if lib := a.libOfAll(k.libID); lib != nil {
					a.installedDetailContent(lib, p)
				}
				return
			}
			if k.repo != "" && d.listing != nil {
				a.communityDetailContent(*d.listing, p)
			}
		})
	})
}

// installedDetailContent builds the 2-column detail & configuration body for an
// installed source (built-in Local Files or a plugin).
func (a *app) installedDetailContent(lib *library, p palette) {
	info := lib.src.Info()
	isLocal := lib.id == local.ID && a.local != nil
	plug := pluginOf(lib)
	from, repoURL := pluginFrom(lib)
	originLabel := T("From this computer")
	if isLocal {
		originLabel = T("Built-in")
	} else if repoURL != "" {
		originLabel = T("GitHub")
	}

	enabled := ui.NewMemo(func() bool {
		a.libsRev.Get()
		return a.pluginEnabled(lib)
	})
	g, guards := lib.src.(guarded)
	asks := guards && (len(g.Permissions().Network) > 0 || len(g.Permissions().Process) > 0)

	ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch), style.MinHeight(0)).Children(func() {
		// Left Identity, Facts & Actions Rail (224pt).
		ui.Column().Style(
			style.Width(224), style.NoShrink(true),
			style.Background(p.sidebar),
			style.Padding(22), style.Gap(20),
		).Children(func() {
			ui.Column().Style(style.Gap(10)).Children(func() {
				if isLocal {
					ui.Box().Style(
						style.Width(56), style.Height(56), style.Radius(14), style.NoShrink(true),
						style.Background(marketTrayBg), style.Align(style.Center), style.Justify(style.Center),
					).Children(func() {
						ui.Icon(iconNote).Style(style.Width(26), style.Height(26), style.TextColor(p.text))
					})
				} else {
					a.pluginIconTray(lib, 56, 14)
				}
				ui.Column().Style(style.Gap(4)).Children(func() {
					name := lib.name()
					if isLocal {
						name = T("Local Files")
					}
					ui.Text(name).Style(style.FontSize(17), style.FontWeight(700), style.TextColor(p.text), style.MaxLines(2))
					ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
						ui.Icon(iconCheck).Style(style.Width(12.5), style.Height(12.5), style.TextColor(marketSuccessColor), style.NoShrink(true))
						ui.Text(originLabel).Style(style.FontSize(11.5), style.FontWeight(500), style.TextColor(marketSuccessColor), style.SingleLine(true))
					})
				})

				// Key-value facts.
				ui.Column().Style(style.Gap(8), style.Padding(8, 0, 0, 0)).Children(func() {
					if info.Version != "" {
						ver := info.Version
						if !strings.HasPrefix(ver, "v") {
							ver = "v" + ver
						}
						detailFactRow(p, T("Version"), func() {
							ui.Text(ver).Style(style.Font("SF Mono"), style.FontSize(12), style.FontFeatures("tnum"), style.TextColor(p.text))
						})
					} else if isLocal {
						detailFactRow(p, T("Version"), func() {
							ui.Text(T("Built-in")).Style(style.FontSize(12), style.TextColor(p.text))
						})
					}
					detailFactRow(p, T("Status"), func() {
						ui.Text(func() string {
							a.libsRev.Get()
							active := a.libSig.Get()
							switch {
							case !enabled.Get():
								return T("Disabled")
							case active == lib:
								return T("In Use")
							default:
								return T("Installed")
							}
						}).Style(
							style.FontSize(12), style.FontWeight(500),
							style.TextColor(func() style.Color {
								a.libsRev.Get()
								if enabled.Get() && a.libSig.Get() == lib {
									return marketSuccessColor
								}
								return p.muted
							}),
						)
					})
					if !isLocal && (lib.can("account") || lib.can("signIn")) {
						detailFactRow(p, T("Account"), func() {
							ui.Text(func() string {
								lib.accountRev.Get()
								if lib.account != nil {
									if lib.account.Name != "" {
										return lib.account.Name
									}
									return T("Signed In")
								}
								return T("Signed Out")
							}).Style(
								style.FontSize(12), style.FontWeight(500), style.SingleLine(true), style.Shrink(1), style.MinWidth(0),
								style.TextColor(func() style.Color {
									lib.accountRev.Get()
									if lib.account != nil {
										return p.text
									}
									return p.muted
								}),
							)
						})
					}
				})
			})

			ui.Spacer()

			// Left rail actions stack.
			ui.Column().Style(style.Gap(8)).Children(func() {
				// Primary capsule: Use Source / Open Source / Enable.
				primary := ui.ButtonBase().Key("detail-primary").Style(
					style.Width(style.Fill), style.Height(36), style.Radius(18),
					style.Align(style.Center), style.Justify(style.Center),
					style.Background(p.button), style.TextColor(p.onButton),
					style.Hover(style.Background(pillButtonHover)),
					style.Pressed(style.Scale(0.97)),
					pillBtnTransition,
				).FocusRing(false).Label(func() string {
					a.libsRev.Get()
					if !enabled.Get() {
						return T("Enable")
					}
					if a.libSig.Get() == lib {
						return T("Open Source")
					}
					return T("Use Source")
				})
				primary.Children(func() {
					ui.Text(func() string {
						a.libsRev.Get()
						if !enabled.Get() {
							return T("Enable")
						}
						if a.libSig.Get() == lib {
							return T("Open Source")
						}
						return T("Use Source")
					}).Style(style.FontSize(12.5), style.FontWeight(600), style.SingleLine(true))
				})
				primary.OnClick(func() {
					if !a.pluginEnabled(lib) {
						a.setPluginEnabled(lib, true)
						return
					}
					a.closePluginDetail()
					a.switchSource(lib.id)
					a.open(route{page: pageHome, src: lib.id})
				})

				// Account Sign In / Sign Out outline button.
				if !isLocal {
					authMode := ui.NewMemo(func() int {
						lib.accountRev.Get()
						if !enabled.Get() {
							return 0
						}
						if lib.account == nil && lib.accountUnknown() {
							return 0
						}
						if lib.account != nil && lib.can("signOut") {
							return 1
						}
						if lib.account == nil && lib.can("signIn") {
							return 2
						}
						return 0
					})
					ui.DynamicOn(authMode.Get, func(m int) {
						switch m {
						case 1:
							detailOutlineButton(p, "detail-sign-out", T("Sign Out"), func() {
								a.signOut(lib)
							})
						case 2:
							detailOutlineButton(p, "detail-sign-in", T("Sign In"), func() {
								a.closePluginDetail()
								a.promptSignIn(lib)
							})
						}
					})
				}

				if isLocal {
					detailOutlineButton(p, "detail-add-folder", T("Add Folder…"), func() {
						a.addMusicFolder()
					})
					ui.Show(func() bool {
						a.localRev.Get()
						return len(a.local.Folders()) > 0
					}, func() {
						detailOutlineButton(p, "detail-rescan", T("Rescan"), func() {
							a.local.Rescan()
						})
					})
				}

				if plug != nil {
					if plug.Origin() != nil {
						detailOutlineButton(p, "detail-check-update", T("Check for Updates"), func() {
							a.checkPluginUpdate(lib)
						})
					}
					detailOutlineButton(p, "detail-show-folder", T("Show Folder"), func() {
						revealFolder(plug.Dir())
					})
					// Soft-red ghost Remove Plugin button.
					in := &a.installer
					in.init()
					rmDisabled := func() bool {
						a.libsRev.Get()
						in.rev.Get()
						last := len(a.libs) == 1 && a.libs[0] == lib
						return last || in.updating[lib.id]
					}
					rm := ui.ButtonBase().Key("detail-remove").Style(
						style.Width(style.Fill), style.Height(34), style.Radius(17), style.Gap(6),
						style.Align(style.Center), style.Justify(style.Center),
						style.Background(style.Transparent),
						style.Hover(style.Background(marketSoftRedHover)),
						style.Pressed(style.Scale(0.97)),
						style.Opacity(func() float32 {
							if rmDisabled() {
								return 0.4
							}
							return 1
						}),
					).FocusRing(false).Disabled(rmDisabled).Label(T("Remove Plugin"))
					rm.Children(func() {
						ui.Icon(iconTrash).Style(style.Width(13.5), style.Height(13.5), style.TextColor(marketSoftRed))
						ui.Text(T("Remove Plugin")).Style(style.FontSize(12.5), style.FontWeight(500), style.TextColor(marketSoftRed), style.SingleLine(true))
					})
					rm.OnClick(func() {
						confirmRemovePlugin(a, lib.name(), func() { a.removePlugin(lib) })
					})
				}
			})
		})

		ui.Box().Style(style.Width(1), style.NoShrink(true), style.Background(p.line))

		// Right Detail, Capabilities, Permissions & Configuration Pane.
		ui.ScrollView().Key("detail-scroll-" + lib.id).Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.MinHeight(0)).Children(func() {
			ui.Column().Style(style.Padding(22), style.Gap(16)).Children(func() {
				// Top header + Close button.
				detailCloseHeader(p, a.closePluginDetail)

				if isLocal {
					ui.Text(T("Choose where your music lives, and it will all be here: MP3, FLAC, Ogg, WAV and M4A files, with their tags, covers and lyrics.")).
						Style(style.FontSize(13.5), style.TextColor(p.text), style.LineHeight(1.5))
				} else {
					ui.Show(func() bool {
						a.libsRev.Get()
						lib.accountRev.Get()
						return enabled.Get() && lib.needsSetup
					}, func() {
						notice(p, func() string {
							a.libsRev.Get()
							lib.accountRev.Get()
							return setupNotice(lib, lib.src.Info())
						})
					})
					a.pluginUpdateError(lib, p)
				}

				dashedDivider(p.line).Style(style.Margin(0, 0))

				// Plugin ID / Repository block.
				ui.Column().Style(style.Gap(6)).Children(func() {
					ui.Text(T("Plugin ID")).Style(style.FontSize(11.5), style.FontWeight(500), style.TextColor(p.muted))
					ui.Row().Style(
						style.Background(p.sidebar), style.Padding(8, 12), style.Radius(10),
						style.Align(style.Center), style.Gap(8),
					).Children(func() {
						ui.Text(lib.id).Style(style.Font("SF Mono"), style.FontSize(12), style.TextColor(p.text), style.Grow(1), style.SingleLine(true))
						if repoURL != "" {
							ui.Link(from, repoURL).Style(style.FontSize(12), style.TextColor(p.muted), style.SingleLine(true)).Tooltip(T("Open on GitHub"))
						}
					})
				})

				// Capabilities / Features 2-column grid.
				a.pluginFeaturesGrid(lib, p)

				// Permissions (network + process grant/revoke).
				if asks {
					dashedDivider(p.line).Style(style.Margin(0, 0))
					ui.Column().Style(style.Gap(10)).Children(func() {
						ui.Text(T("Permissions")).Style(style.FontSize(11.5), style.FontWeight(500), style.TextColor(p.muted))
						a.pluginPermissions(lib, g, p)
					})
				}

				// Local Music Folders management.
				if isLocal {
					folders := ui.NewMemoFunc(func() []string {
						a.localRev.Get()
						return a.local.Folders()
					}, slices.Equal)
					ui.Show(func() bool { return len(folders.Get()) > 0 }, func() {
						dashedDivider(p.line).Style(style.Margin(0, 0))
						ui.Column().Style(style.Gap(8)).Children(func() {
							ui.Text(T("Music Folders")).Style(style.FontSize(11.5), style.FontWeight(500), style.TextColor(p.muted))
							ui.Column().Style(style.Gap(6)).Children(func() {
								ui.For(folders, func(dir string) string { return dir }, func(dir string) {
									ui.Row().Key(dir).Style(
										style.Height(36), style.Padding(0, 10), style.Gap(10), style.Radius(10),
										style.Background(p.sidebar), style.Align(style.Center),
									).Children(func() {
										ui.Icon(iconFolder).Style(style.Width(14), style.Height(14), style.TextColor(p.muted), style.NoShrink(true))
										ui.Text(dir).Style(style.Font("SF Mono"), style.FontSize(11.5), style.SingleLine(true), style.Grow(1), style.Shrink(1), style.MinWidth(0))
										iconButton(iconX, 13, p.muted, Tf("Remove %s", dir)).Key("remove").Tooltip(T("Remove")).OnClick(func() {
											a.local.RemoveFolder(dir)
										})
									})
								})
							})
						})
					})
				}

				// Plugin-level settings.
				if len(info.Settings) > 0 {
					dashedDivider(p.line).Style(style.Margin(0, 0))
					ui.Column().Style(style.Gap(14)).Children(func() {
						ui.Text(T("Settings")).Style(style.FontSize(11.5), style.FontWeight(500), style.TextColor(p.muted))
						for _, st := range info.Settings {
							a.sourceSetting(lib, st, p)
						}
					})
				}
			})
		})
	})
}

// communityDetailContent builds the 2-column detail modal for a Community GitHub listing.
func (a *app) communityDetailContent(listing plugin.Listing, p palette) {
	in := &a.installer
	in.init()
	installedMemo := ui.NewMemo(func() bool {
		a.libsRev.Get()
		return a.installedRepos()[strings.ToLower(listing.Repo)]
	})
	busyMemo := ui.NewMemo(func() bool {
		in.rev.Get()
		return in.busy && strings.EqualFold(in.repo.Get(), listing.Repo)
	})

	ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch), style.MinHeight(0)).Children(func() {
		// Left Identity, Facts & Actions Rail (224pt).
		ui.Column().Style(
			style.Width(224), style.NoShrink(true),
			style.Background(p.sidebar),
			style.Padding(22), style.Gap(20),
		).Children(func() {
			ui.Column().Style(style.Gap(10)).Children(func() {
				a.listingIconTray(listing, 56, 14)
				ui.Column().Style(style.Gap(4)).Children(func() {
					ui.Text(listing.Name).Style(style.FontSize(17), style.FontWeight(700), style.TextColor(p.text), style.MaxLines(2))
					ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
						ui.Icon(iconGlobe).Style(style.Width(12.5), style.Height(12.5), style.TextColor(marketSuccessColor), style.NoShrink(true))
						ui.Text(listing.Owner).Style(style.FontSize(11.5), style.FontWeight(500), style.TextColor(marketSuccessColor), style.SingleLine(true))
					})
				})
				ui.Column().Style(style.Gap(8), style.Padding(8, 0, 0, 0)).Children(func() {
					detailFactRow(p, T("Status"), func() {
						ui.Text(func() string {
							if installedMemo.Get() {
								return T("Installed")
							}
							return T("Not Installed")
						}).Style(
							style.FontSize(12), style.FontWeight(500),
							style.TextColor(func() style.Color {
								if installedMemo.Get() {
									return marketSuccessColor
								}
								return p.muted
							}),
						)
					})
					detailFactRow(p, "GitHub", func() {
						ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
							ui.Icon(iconStar).Style(style.Width(12), style.Height(12), style.TextColor(p.muted))
							ui.Text(count(listing.Stars)).Style(style.FontSize(12), style.FontFeatures("tnum"), style.TextColor(p.text))
						})
					})
				})
			})

			ui.Spacer()

			ui.Column().Style(style.Gap(8)).Children(func() {
				ui.Show(installedMemo.Get, func() {
					ui.Row().Style(
						style.Width(style.Fill), style.Height(36), style.Radius(18),
						style.Background(p.bg), style.BorderWidth(1), style.BorderColor(p.line),
						style.Align(style.Center), style.Justify(style.Center), style.Gap(6),
					).Children(func() {
						ui.Icon(iconCheck).Style(style.Width(13), style.Height(13), style.TextColor(marketSuccessColor))
						ui.Text(T("Installed")).Style(style.FontSize(12.5), style.FontWeight(600), style.TextColor(marketSuccessColor))
					})
				}, func() {
					btn := ui.ButtonBase().Key("detail-install").Style(
						style.Width(style.Fill), style.Height(36), style.Radius(18),
						style.Align(style.Center), style.Justify(style.Center),
						style.Background(p.button), style.TextColor(p.onButton),
						style.Hover(style.Background(pillButtonHover)),
						style.Pressed(style.Scale(0.97)),
						style.Opacity(func() float32 {
							if busyMemo.Get() {
								return 0.55
							}
							return 1
						}),
						pillBtnTransition,
					).FocusRing(false).Disabled(busyMemo.Get).Label(Tf("Install %s", listing.Name))
					btn.Children(func() {
						ui.Text(func() string {
							if busyMemo.Get() {
								return T("Downloading…")
							}
							return T("Install")
						}).Style(style.FontSize(12.5), style.FontWeight(600), style.SingleLine(true))
					})
					btn.OnClick(func() {
						if !busyMemo.Peek() {
							a.closePluginDetail()
							a.installRepo(listing.Repo)
						}
					})
				})
				if listing.URL != "" {
					detailOutlineButton(p, "detail-github", T("Open on GitHub"), func() {
						mygo.Shell.OpenExternal(listing.URL)
					})
				}
			})
		})

		ui.Box().Style(style.Width(1), style.NoShrink(true), style.Background(p.line))

		// Right About Pane.
		ui.ScrollView().Key("detail-comm-" + listing.Repo).Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.MinHeight(0)).Children(func() {
			ui.Column().Style(style.Padding(22), style.Gap(16)).Children(func() {
				detailCloseHeader(p, a.closePluginDetail)
				desc := listing.Description
				if desc == "" {
					desc = T("Plugins made by others bring music from more places. Install only those you trust.")
				}
				ui.Text(desc).Style(style.FontSize(13.5), style.TextColor(p.text), style.LineHeight(1.5))
				dashedDivider(p.line).Style(style.Margin(0, 0))
				ui.Column().Style(style.Gap(6)).Children(func() {
					ui.Text(T("Repository")).Style(style.FontSize(11.5), style.FontWeight(500), style.TextColor(p.muted))
					ui.Row().Style(style.Background(p.sidebar), style.Padding(8, 12), style.Radius(10), style.Align(style.Center)).Children(func() {
						ui.Link(listing.Repo, listing.URL).Style(style.Font("SF Mono"), style.FontSize(12), style.TextColor(p.text), style.SingleLine(true))
					})
				})
			})
		})
	})
}

func detailFactRow(p palette, label string, value func()) {
	ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
		ui.Text(label).Style(style.FontSize(12), style.TextColor(p.muted), style.NoShrink(true))
		ui.Spacer()
		value()
	})
}

func detailOutlineButton(p palette, key, label string, onClick func()) {
	b := ui.ButtonBase().Key(key).Style(
		style.Width(style.Fill), style.Height(34), style.Radius(17),
		style.Align(style.Center), style.Justify(style.Center),
		style.Background(p.bg), style.BorderWidth(1), style.BorderColor(p.line),
		style.Hover(style.Background(p.hover)),
		style.Pressed(style.Scale(0.97)),
		headerBtnTransition,
	).FocusRing(false).Label(label)
	b.Children(func() {
		ui.Text(label).Style(style.FontSize(12.5), style.FontWeight(500), style.TextColor(p.text), style.SingleLine(true))
	})
	b.OnClick(onClick)
}

func detailCloseHeader(p palette, onClose func()) {
	ui.Row().Style(style.Align(style.Center)).Children(func() {
		ui.Text(T("About")).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(p.muted))
		ui.Spacer()
		closeBtn := ui.ButtonBase().Key("detail-close").Style(
			style.Width(28), style.Height(28), style.Radius(14),
			style.Background(p.sidebar),
			style.Align(style.Center), style.Justify(style.Center),
			style.Hover(style.Background(p.hover)),
			style.Pressed(style.Scale(0.92)),
		).FocusRing(false).Label(T("Close"))
		closeBtn.Children(func() {
			ui.Icon(iconX).Style(style.Width(14), style.Height(14), style.TextColor(p.muted))
		})
		closeBtn.OnClick(onClose)
	})
}

func (a *app) pluginFeaturesGrid(lib *library, p palette) {
	type feat struct {
		cap   string
		label string
	}
	all := []feat{
		{"search", T("Search")},
		{"stream", T("Playback")},
		{"home", T("Home")},
		{"lyrics", T("Lyrics")},
		{"playlists", T("Playlists")},
		{"shows", T("Podcasts")},
		{"stations", T("Stations")},
		{"signIn", T("Sign In")},
		{"comments", T("Comments")},
	}
	var supported []feat
	for _, f := range all {
		if lib.can(f.cap) {
			supported = append(supported, f)
		}
	}
	if len(supported) == 0 {
		return
	}
	ui.Column().Style(style.Gap(8)).Children(func() {
		ui.Text(T("Features")).Style(style.FontSize(11.5), style.FontWeight(500), style.TextColor(p.muted))
		ui.Box().Style(
			style.Columns(style.Repeat(2, style.Fr(1))),
			style.GapX(8), style.GapY(8),
		).Children(func() {
			for _, f := range supported {
				ui.Row().Key(f.cap).Style(
					style.Gap(6), style.Padding(7, 10), style.Radius(8),
					style.Background(p.sidebar), style.Align(style.Center),
				).Children(func() {
					ui.Icon(iconCheck).Style(style.Width(13), style.Height(13), style.TextColor(marketSuccessColor), style.NoShrink(true))
					ui.Text(f.label).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(p.text), style.SingleLine(true))
				})
			}
		})
	})
}

// pluginPermissions says what a plugin can reach, and asks before it may start
// programs, which can do anything the listener can. It may not until they say.
func (a *app) pluginPermissions(lib *library, g guarded, p palette) {
	perms := g.Permissions()
	ui.Column().Key("perms").Style(style.Gap(10)).Children(func() {
		if len(perms.Network) > 0 {
			reach := Tf("Can reach %s", strings.Join(perms.Network, ", "))
			if slices.Contains(perms.Network, "*") {
				reach = T("Can reach any website")
			}
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Icon(iconGlobe).Style(style.Width(14), style.Height(14), style.TextColor(p.muted), style.NoShrink(true))
				ui.Text(reach).Style(style.FontSize(12.5), style.TextColor(p.muted), style.LineHeight(1.4), style.Shrink(1), style.MinWidth(0))
			})
		}
		if len(perms.Process) == 0 {
			return
		}
		granted := ui.NewMemo(func() bool {
			a.libsRev.Get()
			return g.Granted()
		})
		colorFn := func() style.Color {
			if granted.Get() {
				return p.muted
			}
			return p.text
		}
		box := ui.Row().Style(
			style.Gap(10), style.Align(style.Center),
			style.Dynamic(func() style.Attr {
				if !granted.Get() {
					return style.Of(
						style.Padding(10, 12), style.Radius(12),
						style.Background(p.sidebar),
						style.BorderWidth(1), style.BorderColor(p.line),
					)
				}
				return style.Of()
			}),
		)
		box.Children(func() {
			ui.Icon(iconTerminal).Style(style.Width(14), style.Height(14), style.TextColor(colorFn), style.NoShrink(true))
			ui.Text(func() string {
				if granted.Get() {
					return T("Allowed to start programs")
				}
				return programsWarning(perms.Process)
			}).Style(style.FontSize(12.5), style.TextColor(colorFn), style.LineHeight(1.4), style.Grow(1), style.Shrink(1), style.MinWidth(0))
			btn := ui.ButtonBase().Key("grant").Style(
				style.Height(30), style.Padding(0, 12), style.Radius(15), style.NoShrink(true),
				style.Align(style.Center), style.Justify(style.Center),
				style.Dynamic(func() style.Attr {
					if granted.Get() {
						return style.Of(
							style.Background(p.sidebar), style.BorderWidth(1), style.BorderColor(p.line),
							style.Hover(style.Background(p.hover)),
						)
					}
					return style.Of(
						style.Background(p.button),
						style.Hover(style.Background(pillButtonHover)),
					)
				}),
				style.Pressed(style.Scale(0.96)),
			).FocusRing(false).Label(func() string {
				if granted.Get() {
					return T("Stop Allowing")
				}
				return T("Allow Programs")
			})
			btn.Children(func() {
				ui.Text(func() string {
					if granted.Get() {
						return T("Stop Allowing")
					}
					return T("Allow Programs")
				}).Style(
					style.FontSize(12), style.FontWeight(600), style.SingleLine(true),
					style.TextColor(func() style.Color {
						if granted.Get() {
							return p.text
						}
						return p.onButton
					}),
				)
			})
			btn.OnClick(func() {
				a.grantPrograms(lib, g, !granted.Peek())
			})
		})
	})
}

// boolTo is 1 for true and 0 for false, as an animation's target.
func boolTo(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// ownerAvatar is the picture of an account on GitHub, at the size of a plugin's
// tile; tests replace it, to reach no network.
var ownerAvatar = func(owner string) string {
	return "https://github.com/" + url.PathEscape(owner) + ".png?size=120"
}

// pluginIcon is the picture on a plugin's tile: the icon it names, or else, for
// one installed from GitHub, its owner's picture; or "" for none.
func pluginIcon(lib *library) string {
	plug := pluginOf(lib)
	if plug == nil {
		return ""
	}
	if icon := plug.Icon(); icon != "" {
		return icon
	}
	if o := plug.Origin(); o != nil {
		owner, _, _ := strings.Cut(o.Repo, "/")
		return ownerAvatar(owner)
	}
	return ""
}

// pluginIconTray renders a plugin's icon inside a rounded tray of size×size,
// fading in artwork over its monogram fallback.
func (a *app) pluginIconTray(lib *library, size, radius float32) {
	icon := pluginIcon(lib)
	key := sized(icon, int(size*3))
	if icon == "" {
		monogramSized(lib.name(), lib.id, size, radius)
		return
	}
	if bmp := bitmap(a.art.get(key, false)); bmp != nil {
		ui.Box().Style(style.Width(size), style.Height(size), style.Radius(radius), style.Background(marketTrayBg), style.NoShrink(true)).Children(func() {
			artImage(bmp, radius)
		})
		return
	}
	bmpMemo := ui.NewMemo(func() *ui.Bitmap { return bitmap(a.art.watch(key, false)) })
	op := ui.NewAnimated(0, artFade)
	ui.Watch(bmpMemo.Get, func(bmp, _ *ui.Bitmap) {
		if bmp != nil {
			op.Set(1)
		}
	})
	ui.Box().Style(style.Width(size), style.Height(size), style.Radius(radius), style.Background(marketTrayBg), style.NoShrink(true)).Children(func() {
		ui.Show(func() bool { return op.Get() < 1 }, func() {
			monogramSized(lib.name(), lib.id, size, radius)
		})
		ui.Show(func() bool { return bmpMemo.Get() != nil }, func() {
			ui.Image(func() ui.ImageSource { return bmpMemo.Get() }).Fit(ui.Cover).Style(
				style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0),
				style.Radius(radius), ui.LiveOpacity(op),
			)
		})
	})
}

// listingIconTray renders a community GitHub listing's avatar inside a rounded tray.
func (a *app) listingIconTray(l plugin.Listing, size, radius float32) {
	if l.Avatar == "" {
		monogramSized(l.Name, l.Repo, size, radius)
		return
	}
	key := sized(l.Avatar, int(size*3))
	if bmp := bitmap(a.art.get(key, false)); bmp != nil {
		ui.Box().Style(style.Width(size), style.Height(size), style.Radius(radius), style.Background(marketTrayBg), style.NoShrink(true)).Children(func() {
			artImage(bmp, radius)
		})
		return
	}
	bmpMemo := ui.NewMemo(func() *ui.Bitmap { return bitmap(a.art.watch(key, false)) })
	op := ui.NewAnimated(0, artFade)
	ui.Watch(bmpMemo.Get, func(bmp, _ *ui.Bitmap) {
		if bmp != nil {
			op.Set(1)
		}
	})
	ui.Box().Style(style.Width(size), style.Height(size), style.Radius(radius), style.Background(marketTrayBg), style.NoShrink(true)).Children(func() {
		ui.Show(func() bool { return op.Get() < 1 }, func() {
			monogramSized(l.Name, l.Repo, size, radius)
		})
		ui.Show(func() bool { return bmpMemo.Get() != nil }, func() {
			ui.Image(func() ui.ImageSource { return bmpMemo.Get() }).Fit(ui.Cover).Style(
				style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0),
				style.Radius(radius), ui.LiveOpacity(op),
			)
		})
	})
}

// monogramSized is a plugin's fallback tile: the first letter of its name on a
// deterministic gradient chosen by its ID.
func monogramSized(name, id string, size, radius float32) {
	letter := "?"
	for _, r := range strings.TrimSpace(name) {
		letter = strings.ToUpper(string(r))
		break
	}
	h := fnv.New32a()
	h.Write([]byte(id))
	hue := float32(h.Sum32() % 360)
	top, bottom := style.Oklch(0.66, 0.12, hue), style.Oklch(0.52, 0.14, hue+20)
	ui.Box().Style(
		style.Width(size), style.Height(size), style.Radius(radius), style.NoShrink(true),
		style.Align(style.Center), style.Justify(style.Center),
		ui.GradientFill(ui.LinearGradient{From: top, To: bottom, Angle: 180}),
	).Children(func() {
		ui.Text(letter).Style(style.FontSize(size*0.42), style.FontWeight(700), style.TextColor(style.RGB(255, 255, 255)))
	})
}

// notice says what a plugin wants before it works, with an ink dot.
func notice(p palette, text func() string) {
	ui.Row().Style(style.Gap(6), style.Align(style.Start), style.Margin(2, 0, 0, 0)).Children(func() {
		ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(p.accent), style.Margin(5, 0, 0, 0), style.NoShrink(true))
		ui.Text(text).Style(style.FontSize(12), style.TextColor(p.text), style.LineHeight(1.4), style.Shrink(1), style.MinWidth(0))
	})
}
