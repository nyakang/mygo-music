package app

import (
	"bytes"
	"errors"
	"testing"

	"github.com/egoist/mygo"
	"mygo-music/internal/music"
)

// The taskbar heart follows the source even without a frame and rolls back a rejected unlike.
func TestTaskbarHeart(t *testing.T) {
	a := newTestApp()
	ch := posts(a)
	a.account = &music.Account{ID: "1"}
	fake(a).isLiked = func([]string) (map[string]bool, error) { return map[string]bool{"7": true}, nil }
	fake(a).like = func(string, bool) error { return errors.New("offline") }
	var buttons []mygo.ThumbButton
	updates := 0
	a.taskbar.set = func(b []mygo.ThumbButton) error { buttons = b; updates++; return nil }
	a.syncTaskbar()
	for _, b := range buttons {
		if !b.Disabled {
			t.Fatal("enabled with empty queue")
		}
	}
	a.pl.Cue([]music.Track{song("7", "Song", "Artist")})
	runPost(t, ch)
	if buttons[3].Disabled || !bytes.Equal(buttons[3].Icon, thumbLiked) {
		t.Fatal("missing initial like")
	}
	before := updates
	a.syncPlayer()
	if updates != before {
		t.Fatal("reinstalled unchanged toolbar")
	}
	buttons[3].Click(&buttons[3], nil)
	if a.liked["7"] || !bytes.Equal(buttons[3].Icon, thumbLike) {
		t.Fatal("unlike did not take effect")
	}
	runPost(t, ch)
	if !bytes.Equal(buttons[3].Icon, thumbLiked) {
		t.Fatal("rejected unlike left the heart empty")
	}
}
