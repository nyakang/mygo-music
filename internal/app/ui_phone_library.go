package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/music"
)

func (a *app) phonePlaylists(title string, mine bool) {
	p := a.pal
	ui.Dynamic(func() {
		lib := a.libSig.Get()
		lib.mineRev.Get()
		lists := lib.saved
		if mine {
			lists = lib.mine
		}
		if len(lists) == 0 {
			return
		}
		ui.Text(title).Style(s.FontSize(18), s.FontWeight(650), s.TextColor(p.text), s.Margin(20, 6, 6, 6))
		for _, pl := range lists {
			ui.Row().Key(pl.ID).Style(s.Height(66), s.Align(s.Center), s.Padding(0, 4)).Children(func() {
				b := ui.ButtonBase().Label(pl.Name).Style(s.Grow(1), s.MinWidth(0), s.Basis(0), s.Height(64), s.Align(s.Center), s.Justify(s.Start), s.Gap(12), s.Radius(10), s.Pressed(s.Background(p.press))).OnClick(func() { a.open(route{page: pagePlaylist, id: pl.ID}) })
				b.Children(func() {
					a.cover(pl.ImageURL, 112, 50, 9)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
						ui.Text(pl.Name).Style(s.FontSize(16), s.FontWeight(500), s.TextColor(p.text), s.SingleLine(true))
						if line := playlistLine(&pl); line != "" {
							ui.Text(line).Style(s.FontSize(13), s.TextColor(p.muted), s.SingleLine(true))
						}
					})
				})
				var menu func(*ui.Menu)
				if mine && !pl.Fixed && (lib.can("renamePlaylist") || lib.can("deletePlaylist")) {
					menu = func(m *ui.Menu) { a.playlistMenu(m, &pl) }
				} else if !mine && lib.can("savePlaylist") {
					menu = func(m *ui.Menu) { m.Item(T("Remove from Saved")).OnClick(func() { a.toggleSaved(pl) }) }
				}
				if menu != nil {
					b.ContextMenu(menu)
					iconButton(iconMore, 20, p.muted, T("More")).Style(s.Width(48), s.Height(48)).Menu(menu)
				}
			})
		}
	})
}

func (a *app) phoneHome() {
	ui.Column().Style(s.Height(s.Fill), s.Width(s.Fill)).Children(func() {
		ui.Dynamic(func() {
			a.libsRev.Get()
			var shortcuts []sidebarItem
			for _, item := range a.sidebarItems() {
				if item.route.page == pageBrowse || item.route.page == pageStations {
					shortcuts = append(shortcuts, item)
				}
			}
			if len(shortcuts) == 0 {
				return
			}
			ui.ScrollView().Style(s.Height(52), s.Overflow(s.ScrollX), s.Padding(0, 16)).Children(func() {
				ui.Row().Style(s.Gap(8)).Children(func() {
					for _, item := range shortcuts {
						pillButton(item.icon, item.label, a.pal.hover, a.pal.text).Style(s.Height(48), s.NoShrink(true)).OnClick(func() { a.open(item.route) })
					}
				})
			})
		})
		ui.Box().Style(s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(a.content)
	})
}

const (
	phoneTrackHeight = 66
	phoneTrackCover  = 48
)

var phoneTrackStyle = s.Of(s.Height(phoneTrackHeight), s.Gap(12), s.Padding(0, 8), s.Align(s.Center))

func phoneTrackText() ui.Element {
	return ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4))
}

func (a *app) phoneTrack(tr *music.Track, pid string, playing func() bool) {
	p := a.pal
	a.cover(tr.Album.ImageURL, 108, phoneTrackCover, 8)
	phoneTrackText().Children(func() {
		ui.Text(tr.Name).Style(s.FontSize(16), s.FontWeight(500), s.SingleLine(true), s.TextColor(func() s.Color {
			if playing() {
				return p.accent
			}
			return p.text
		}))
		ui.Text(tr.ArtistNames()).Style(s.FontSize(13), s.TextColor(p.muted), s.SingleLine(true))
	})
	ui.Show(playing, a.nowPlayingBars)
	iconButton(iconMore, 20, p.muted, T("More")).Style(s.Width(48), s.Height(48)).Menu(a.songItems(tr, pid))
}
