package app

import (
	"github.com/egoist/mygo/ui"
	"mygo-music/internal/music"
	"testing"
)

// The phone mini player opens the current song and the header navigates back from plugins.
func TestPhoneNavigation(t *testing.T) {
	a := newTestApp()
	posts(a)
	a.pl.Cue([]music.Track{song("one", "Phone song")})
	tt := ui.NewTester(func() {
		a.pal = appPalette
		a.phoneView()
	}, 390, 844)
	tt.Frame()
	if err := tt.Click("Me"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Plugins"); err != nil {
		t.Fatal(err)
	}
	if a.route.Peek().page != pagePlugins {
		t.Fatal("did not navigate to plugins")
	}
	if err := tt.Click("Library"); err != nil {
		t.Fatal(err)
	}
	if a.route.Peek().page != pageHome || a.phone.tab.Peek() != libraryTab {
		t.Fatal("library inherited plugin route")
	}
	if err := tt.Click("Me"); err != nil {
		t.Fatal(err)
	}
	if a.route.Peek().page != pagePlugins {
		t.Fatal("lost plugin route on tab switch")
	}
	if err := tt.Click("Back"); err != nil {
		t.Fatal(err)
	}
	if a.route.Peek().page != pageHome {
		t.Fatal("did not return home")
	}
	if err := tt.Click("Phone song"); err != nil {
		t.Fatal(err)
	}
	if !a.nowPlaying.Peek() {
		t.Fatal("mini player did not expand")
	}
}

// Returning from a fully expanded player keeps the library tab and its navigation history.
func TestPhonePlayerReturn(t *testing.T) {
	a := newTestApp()
	posts(a)
	a.initPhone()
	a.pl.Cue([]music.Track{song("one", "Phone song")})
	a.pl.SetLyrics(nil)
	tt := ui.NewTester(a.view, 360, 800)
	tt.Frame()
	if err := tt.Click("Library"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Phone song"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if a.phone.tab.Peek() != libraryTab || a.nowPlaying.Peek() {
		t.Fatal("lost library after expanding player")
	}
}
