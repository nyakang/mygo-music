package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
	"mygo-music/internal/music"
)

type phoneTab int

const (
	homeTab phoneTab = iota
	searchTab
	libraryTab
	accountTab
)

type phoneStack struct {
	current route
	history []route
	scroll  map[route]*ui.ScrollState
	section string
}
type phoneState struct {
	tab                      *ui.Signal[phoneTab]
	section                  *ui.Signal[string]
	sources, queue, comments *ui.Signal[bool]
	stacks                   [4]phoneStack
}

func (a *app) initPhone() {
	if a.phone != nil {
		return
	}
	a.phone = &phoneState{tab: ui.NewSignal(homeTab), section: ui.NewSignal(""), sources: ui.NewSignal(false), queue: ui.NewSignal(false), comments: ui.NewSignal(false)}
	a.phoneScroll(a.route.Peek())
}

func (a *app) phoneScroll(r route) {
	stack := &a.phone.stacks[a.phone.tab.Peek()]
	if stack.scroll == nil {
		stack.scroll = make(map[route]*ui.ScrollState)
	}
	if stack.scroll[r] == nil {
		stack.scroll[r] = ui.NewScrollState()
	}
	a.pageScroll = stack.scroll[r]
	a.scrolled = r
}

func (a *app) selectPhoneTab(t phoneTab) {
	n := a.phone
	old := n.tab.Peek()
	cur := a.route.Peek()
	a.dismissSuggestions()
	root := route{page: pageHome, src: cur.src}
	if old == t {
		if cur == root && n.section.Peek() == "" {
			a.pageScroll.ScrollTo(0, 0)
			return
		}
		n.stacks[t] = phoneStack{}
	} else {
		prev := &n.stacks[old]
		prev.current, prev.history, prev.section = cur, a.history, n.section.Peek()
	}
	dst := &n.stacks[t]
	if dst.current.src != cur.src || dst.current.src == "" {
		*dst = phoneStack{current: root}
	}
	a.history, a.forward = dst.history, nil
	n.tab.Set(t)
	n.section.Set(dst.section)
	a.phoneScroll(dst.current)
	bump(a.historyRev)
	a.show(dst.current)
	if t == searchTab && a.library.can("search") {
		ui.Flush()
		a.searchBox.Focus()
	}
}

func phoneIcon(icon *ui.SVG, color s.Color, label string, fn func()) {
	iconButton(icon, 22, color, label).Style(s.Width(48), s.Height(48)).OnClick(fn)
}

func (a *app) phoneRow(icon *ui.SVG, label string, fn func()) {
	p := a.pal
	ui.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Height(54), s.Padding(0, 8), s.Align(s.Center), s.Gap(14), s.Justify(s.Start), s.Radius(12), s.Pressed(s.Background(p.press))).OnClick(fn).Children(func() {
		ui.Icon(icon).Style(s.Width(21), s.Height(21), s.TextColor(p.accent))
		ui.Text(label).Style(s.FontSize(16), s.FontWeight(500), s.TextColor(p.text), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		ui.Icon(iconForward).Style(s.Width(14), s.Height(14), s.TextColor(p.muted))
	})
}

func (a *app) phoneView() {
	a.initPhone()
	n, p := a.phone, a.pal
	size := ui.Current().Size()
	tab := n.tab
	safe := ui.Current().SafeArea()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(p.bg), s.Dynamic(func() s.Attr {
		in := safe.Get()
		return s.Padding(in.Top, in.Right, in.Bottom, in.Left)
	})).Children(func() {
		ui.Dynamic(func() {
			t, r, section := tab.Get(), a.route.Get(), n.section.Get()
			detail := r.page != pageHome || section != ""
			title := []string{T("Home"), T("Search"), T("Library"), T("Me")}[t]
			if detail {
				title = a.library.name()
				if r.page == pagePlugins {
					title = T("Plugins")
				}
				if section != "" {
					title = section
				}
			}
			ui.Row().Style(s.Height(56), s.Align(s.Center), s.Padding(0, 12), s.Gap(6)).Children(func() {
				if detail {
					phoneIcon(iconBack, p.text, T("Back"), a.back)
				}
				ui.Text(title).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(func() float32 {
					if detail {
						return 17
					}
					return 26
				}), s.FontWeight(700), s.TextColor(p.text), s.Margin(0, 6))
				if !detail && t == homeTab {
					ui.ButtonBase().Label(T("Plugin")).Style(s.Height(48), s.MaxWidth(190), s.Gap(6), s.Align(s.Center), s.Padding(0, 8)).OnClick(func() { n.sources.Set(true) }).Children(func() {
						ui.Text(func() string { return a.libSig.Get().name() }).Style(s.FontSize(15), s.TextColor(p.text), s.SingleLine(true), s.Shrink(1))
						ui.Icon(iconDown).Style(s.Width(14), s.Height(14), s.TextColor(p.muted))
					})
				}
				if !detail && t == libraryTab && a.library.can("createPlaylist") {
					phoneIcon(iconPlus, p.text, T("New Playlist"), func() { a.newPlaylist(nil) })
				}
			})
		})
		ui.Box().Style(s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
			ui.Dynamic(func() {
				t, r, section := tab.Get(), a.route.Get(), n.section.Get()
				if t == searchTab && (r.page == pageHome || r.page == pageSearch) {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						if a.library.can("search") {
							ui.Box().Style(s.Padding(4, 16)).Children(a.searchField)
							if r.page == pageHome {
								ui.ScrollView().TrackScroll(a.pageScroll).Style(s.Grow(1), s.Padding(0, 16)).Children(func() {
									ui.Dynamic(func() {
										a.settingsRev.Get()
										if len(a.settings.SearchHistory) > 0 {
											a.section(T("Recent Searches"))
										}
										for _, q := range a.settings.SearchHistory {
											a.phoneRow(iconSearch, q, func() { a.search(q) })
										}
										if len(a.settings.SearchHistory) > 0 {
											a.phoneRow(iconMore, T("Clear Recent Searches"), a.clearSearchHistory)
										}
									})
								})
							} else {
								ui.Box().Style(s.Grow(1), s.Basis(0)).Children(a.content)
							}
						} else {
							a.phoneRow(iconPlug, T("Plugins"), a.openPlugins)
						}
					})
					return
				}
				if r.page == pageHome && t == homeTab {
					a.phoneHome()
					return
				}
				if r.page != pageHome {
					a.content()
					return
				}
				ui.ScrollView().Key(titleKey(t, section)).TrackScroll(a.pageScroll).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 16, 28, 16), s.Gap(4)).Children(func() {
					if t == libraryTab {
						a.phoneLibrary()
						return
					}
					if section == "" {
						a.accountRow()
						a.phoneRow(iconPlug, T("Plugins"), a.openPlugins)
					}
					for _, sec := range a.settingsSections(p) {
						if sec.id == "agents" || sec.id == "updates" || sec.id == "notch" {
							continue
						}
						if section == "" {
							a.phoneRow(sec.icon, sec.title, func() { n.section.Set(sec.title); a.pageScroll.ScrollTo(0, 0) })
						} else if section == sec.title {
							a.settingsGroup(p, sec, "", "")
						}
					}
				})
			})
		})
		ui.DynamicOn(a.ps.track.Get, func(tr *music.Track) {
			if tr == nil {
				return
			}
			ui.Box().Style(s.Height(2), s.Background(p.hover)).Children(func() {
				ui.Box().Style(s.Height(2), s.Background(p.accent), s.Width(func() s.Length {
					return s.Length(size.Get().Width * clamp01(float32(a.ps.pos.Get())/float32(max(1, a.ps.dur.Get()))))
				}))
			})
			ui.Row().Style(s.Height(64), s.Padding(6, 14), s.Gap(10), s.Align(s.Center), s.Background(p.sidebar)).Children(func() {
				mini := ui.ButtonBase().Key("mini").Label(tr.Name).Style(s.Align(s.Center), s.Justify(s.Start), s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(10))
				var start ui.Point
				var tracking, swiped bool
				mini.OnPointer(func(e ui.PointerEvent) {
					switch e.Kind {
					case ui.PointerPress:
						start = e.Window
						tracking = true
						swiped = false
					case ui.PointerCancel:
						tracking = false
					case ui.PointerRelease:
						if !tracking {
							return
						}
						tracking = false
						dx, dy := e.Window.X-start.X, e.Window.Y-start.Y
						if dy < -32 && -dy > max(dx, -dx) {
							swiped = true
							a.nowPlaying.Set(true)
						} else if max(dx, -dx) > 48 && max(dx, -dx) > max(dy, -dy) {
							swiped = true
							if dx < 0 {
								a.pl.Next()
							} else {
								a.pl.Prev()
							}
						}
					}
				})
				mini.OnClick(func() {
					if !swiped {
						a.nowPlaying.Set(true)
					}
					swiped = false
				}).Children(func() {
					a.cover(tr.Album.ImageURL, 96, 44, 8)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
						ui.Text(tr.Name).Style(s.FontSize(15), s.FontWeight(600), s.TextColor(p.text), s.SingleLine(true))
						ui.Text(tr.ArtistNames()).Style(s.FontSize(12), s.TextColor(p.muted), s.SingleLine(true))
					})
				})
				playButton(a.ps.playing.Get, 24, p.text).Style(s.Width(48), s.Height(48)).OnClick(a.pl.TogglePlay)
				phoneIcon(iconQueue, p.text, T("Queue"), func() { a.phone.queue.Set(true) })
			})
		})
		ui.Row().Style(s.Height(60), s.Align(s.Center)).Children(func() {
			for i, item := range []struct {
				icon  *ui.SVG
				label string
			}{{iconHome, T("Home")}, {iconSearch, T("Search")}, {iconAlbum, T("Library")}, {iconUser, T("Me")}} {
				t := phoneTab(i)
				color := func() s.Color {
					if tab.Get() == t {
						return p.accent
					}
					return p.muted
				}
				ui.ButtonBase().Key(item.label).Label(item.label).Style(s.Grow(1), s.Basis(0), s.Height(56)).OnClick(func() {
					a.selectPhoneTab(t)

					if t == accountTab && a.win != nil {
						a.measureCache()
					}
				}).Children(func() {
					ui.Column().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
						ui.Icon(item.icon).Style(s.Width(20), s.Height(20), s.TextColor(color))
						ui.Text(item.label).Style(s.FontSize(12), s.TextColor(color))
					})
				})
			}
		})
	})
}

func titleKey(t phoneTab, section string) string {
	if t == libraryTab {
		return "library"
	}
	return "account:" + section
}

func (a *app) phoneLibrary() {
	ui.Dynamic(func() {
		a.libsRev.Get()
		for _, item := range a.sidebarItems() {
			switch item.route.page {
			case pageLiked, pageSavedAlbums, pageShows:
				a.phoneRow(item.icon, item.label, func() { a.open(item.route) })
			}
		}
	})
	if a.local != nil {
		a.phoneRow(iconFolder, T("Local Files"), func() { a.switchSource(a.local.Info().ID); a.selectPhoneTab(homeTab) })
	}
	if a.library.can("playlists") {
		a.phonePlaylists(T("My Playlists"), true)
		a.phonePlaylists(T("Saved Playlists"), false)
	}
}

func (a *app) phoneSheets() {
	n := a.phone
	mobile.Sheet(n.sources, mobile.SheetOptions{Label: T("Plugin"), Detents: []float32{.5, .92}}, func() {
		ui.ScrollView().Style(s.Grow(1), s.Padding(12, 18)).Children(func() {
			for _, lib := range a.libs {
				icon := iconNote
				if lib == a.library {
					icon = iconCheck
				}
				a.phoneRow(icon, lib.name(), func() { n.sources.Set(false); a.switchSource(lib.id) })
			}
			a.phoneRow(iconPlug, T("Plugins"), func() { n.sources.Set(false); a.selectPhoneTab(accountTab); a.openPlugins() })
		})
	})
	for _, comments := range []bool{false, true} {
		open, label := n.queue, T("Queue")
		if comments {
			open, label = n.comments, T("Comments")
		}
		mobile.Sheet(open, mobile.SheetOptions{Label: label, Background: s.Hex("#202126"), Detents: []float32{.64, .95}}, func() {
			ui.Column().Style(s.Grow(1), s.Padding(12, 18), s.TextColor(white), s.Gap(12)).Children(func() {
				ui.Text(label).Style(s.FontSize(20), s.FontWeight(700))
				if comments {
					ui.DynamicOn(a.ps.track.Get, func(tr *music.Track) {
						if tr != nil {
							a.commentsPane(tr)
						}
					})
				} else {
					a.queuePane()
				}
			})
		})
	}
}
