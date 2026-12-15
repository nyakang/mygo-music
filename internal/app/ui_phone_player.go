package app

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/music"
)

var iconDownload = strokeIcon(`<path d="M12 3v12m-5-5 5 5 5-5M4 15v4a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-4"/>`)

func phoneBars(open bool) {
	style := mygo.BarStyleAuto
	if open {
		style = mygo.BarStyleLight
	}
	mygo.SystemBars.SetStyle(style)
}

func (a *app) phonePlayer(art func() *artwork, tint, accent func() s.Color) {
	size := ui.Current().Size()
	safe := ui.Current().SafeArea()
	cover := ui.NewSignal(true)
	toggle := func() { cover.Set(!cover.Peek()) }
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Dynamic(func() s.Attr {
		in := safe.Get()
		return s.Padding(in.Top, 18+in.Right, 8+in.Bottom, 18+in.Left)
	}), s.Background(s.RGBA(0, 0, 0, .2))).Children(func() {
		ui.Row().Style(s.Height(52), s.Align(s.Center)).Children(func() {
			phoneIcon(iconDown, white, T("Close"), a.back)
			ui.Text(T("Now Playing")).Style(s.Grow(1), s.TextAlign(s.Center), s.FontSize(16), s.FontWeight(600))
			ui.DynamicOn(a.ps.track.Get, func(tr *music.Track) {
				if tr != nil {
					a.songMenu(tr, 22, white).Style(s.Width(48), s.Height(48))
				}
			})
		})
		ui.DynamicOn(func() bool { sz := size.Get(); return sz.Width > sz.Height && sz.Width > 520 }, func(wide bool) {
			body := ui.Column
			if wide {
				body = ui.Row
			}
			body().Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Gap(12), s.Align(s.Stretch)).Children(func() {
				ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Dynamic(func() {
						tr := a.ps.track.Get()
						if tr == nil {
							return
						}
						if cover.Get() {
							side := func() float32 {
								sz := size.Get()
								in := safe.Get()
								sz.Width -= in.Left + in.Right
								sz.Height -= in.Top + in.Bottom
								if wide {
									return max(1, min((sz.Width-48)*.44, sz.Height-76))
								}
								return max(1, min(sz.Width*.84, sz.Height-340, 520))
							}
							dim := func() s.Length { return s.Length(side()) }
							ui.Box().Key("phone-cover").Style(s.Width(dim), s.Height(dim), s.AlignSelf(s.Center)).Label(T("Lyrics")).OnClick(toggle).Children(func() { a.npCover(art, side, tint) })
							return
						}
						pane := a.normalizePane(tr, a.npPane.Get())
						ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
							if tr.ShowID != "" {
								if pane == paneCaptions {
									a.captionsPane(tr)
								} else {
									a.showPane(tr)
								}
							} else {
								a.lyricsPane(tr)
							}
						})
					})
				})
				controls := ui.Column().Style(s.Gap(6), s.Justify(s.Center), s.MinWidth(0))
				if wide {
					controls.Style(s.Grow(1.15), s.Basis(0))
				}
				controls.Children(func() {
					ui.DynamicOn(a.ps.track.Get, func(tr *music.Track) {
						if tr == nil {
							return
						}
						ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
								ui.Text(tr.Name).Style(s.FontSize(22), s.FontWeight(700), s.SingleLine(true))
								ui.Text(tr.ArtistNames()).Style(s.FontSize(15), s.TextColor(white.Alpha(.8)), s.SingleLine(true))
							})
							a.likeButton(tr, 24, white).Style(s.Width(48), s.Height(48))
						})
					})
					a.scrubber(&a.npScrub, white.Alpha(.3), white, 30, accent)
					ui.Row().Style(s.Justify(s.SpaceBetween), s.Margin(-8, 0, 0, 0), s.FontSize(12), s.TextColor(white.Alpha(.82))).Children(func() {
						ui.Text(func() string {
							if a.npScrub.held.Get() {
								return clock(secs(a.npScrub.v.Get()))
							}
							return clock(a.ps.pos.Get())
						})
						ui.Text(func() string { return clock(a.ps.dur.Get()) })
					})
					a.transportDyn(white, white.Alpha(.75), accent, 35)
					ui.Row().Style(s.Height(48), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
						ui.DynamicOn(a.ps.track.Get, func(tr *music.Track) {
							if tr == nil {
								return
							}
							ui.Dynamic(func() {
								label, icon := T("Lyrics"), iconLyrics
								if tr.ShowID != "" {
									label = T("About")
								}
								if !cover.Get() {
									label, icon = T("Album"), iconAlbum
								}
								phoneIcon(icon, white, label, toggle)
							})
							if tr.ShowID != "" && a.captionsShown() {
								phoneIcon(iconPodcast, white, T("Captions"), func() { a.choosePane(paneCaptions); cover.Set(false) })
							}
							if a.trackLib(tr).can("comments") {
								phoneIcon(iconComment, white, T("Comments"), func() { a.choosePane(paneComments); a.commentsFor(tr); a.phone.comments.Set(true) })
							}
							if a.canDownload(tr) {
								phoneIcon(iconDownload, white, T("Download"), func() { a.download(*tr) })
							}
						})
						phoneIcon(iconQueue, white, T("Queue"), func() { a.phone.queue.Set(true) })
					})
				})
			})
		})
	})
}
