package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// phonePreferences uses stable section IDs so changing language keeps the current page open.
func (a *app) phonePreferences(section string) {
	p := a.pal
	ui.Dynamic(func() {
		a.settingsRev.Get()
		a.libsRev.Get()
		lib := a.libSig.Get()
		lib.accountRev.Get()
		if section == "" {
			ui.Column().Style(s.Background(p.sidebar), s.Radius(18), s.Padding(14), s.Gap(6), s.Margin(6, 0, 10, 0)).Children(func() {
				ui.Text(lib.name()).Style(s.FontSize(19), s.FontWeight(700), s.TextColor(p.text), s.SingleLine(true))
				if lib.account != nil || lib.can("signIn") {
					a.accountRow()
				}
			})
		}
		sections := a.settingsSections(p)
		if section == "" {
			ui.Column().Style(s.Background(p.sidebar), s.Radius(18), s.Padding(6, 10), s.Gap(4)).Dividers(s.Rule{Width: 1, Color: p.hairline}).Children(func() {
				a.phoneRow(iconPlug, T("Plugins"), a.openPlugins)
				for _, sec := range sections {
					if sec.id == "agents" || sec.id == "updates" || sec.id == "notch" {
						continue
					}
					a.phoneRow(sec.icon, sec.title, func() { a.phone.section.Set(sec.id); a.pageScroll.ScrollTo(0, 0) })
				}
			})
			return
		}
		for _, sec := range sections {
			if sec.id != section {
				continue
			}
			if section == "cache" && a.cacheUsed.Get() >= 0 {
				ui.Text(func() string { a.cacheUsed.Get(); return a.cacheUsage() }).Style(s.FontSize(24), s.FontWeight(700), s.TextColor(p.accent), s.Margin(12, 6))
			}
			sec.build(func(label, desc string, control func()) {
				if section == "cache" && label == T("Song Cache") {
					desc = Tf("Songs from elsewhere are kept here to play again at once, without the network. %s", "")
				}
				inline := section == "experiments" || section == "playback" && label != T("Quality") || section == "cache" && label == T("Clear the Cache")
				ui.Column().Key(label).Style(s.Width(s.Fill), s.Radius(16), s.Background(p.sidebar), s.Padding(16), s.Gap(9), s.Margin(4, 0)).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
						ui.Text(label).Style(s.Grow(1), s.MinWidth(0), s.FontSize(17), s.FontWeight(600), s.TextColor(p.text), s.LineHeight(1.3))
						if inline {
							ui.Row().Style(s.MinHeight(48), s.MinWidth(48), s.Align(s.Center), s.Justify(s.End)).Children(control)
						}
					})
					if desc != "" {
						ui.Text(desc).Style(s.FontSize(14), s.TextColor(p.muted), s.LineHeight(1.45))
					}
					if !inline {
						ui.Row().Style(s.MinHeight(48), s.Align(s.Center), s.Justify(s.End)).Children(control)
					}
				})
			}, func(_ string, draw func()) { draw() })
		}
	})
}
