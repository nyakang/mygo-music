package app

import (
	_ "embed"
	"log"

	"github.com/egoist/mygo"
)

var (
	//go:embed taskbar/prev.png
	thumbPrev []byte
	//go:embed taskbar/play.png
	thumbPlay []byte
	//go:embed taskbar/pause.png
	thumbPause []byte
	//go:embed taskbar/next.png
	thumbNext []byte
	//go:embed taskbar/like.png
	thumbLike []byte
	//go:embed taskbar/liked.png
	thumbLiked []byte
)

type taskbar struct {
	set  func([]mygo.ThumbButton) error
	last *thumbState
}

type thumbState struct {
	active, playing, canLike, liked bool
}

// The player can advance while minimized, without a view asking about hearts.
func (a *app) syncTaskbar() {
	bar := &a.taskbar
	if bar.set == nil {
		return
	}
	tr := a.pl.Current()
	s := thumbState{active: tr != nil, playing: a.pl.Playing()}
	if tr != nil {
		lib := a.trackLib(tr)
		s.canLike = lib.canLike(tr)
		if s.canLike && lib.can("isLiked") {
			if _, known := lib.liked[tr.ID]; !known {
				a.askLiked(lib, []string{tr.ID})
			}
		}
		s.liked = lib.liked[tr.ID]
	}
	if bar.last != nil && *bar.last == s {
		return
	}
	play, playTip := thumbPlay, T("Play")
	if s.playing {
		play, playTip = thumbPause, T("Pause")
	}
	heart, heartTip := thumbLike, T("Like")
	if s.liked {
		heart, heartTip = thumbLiked, T("Unlike")
	}
	button := func(icon []byte, tip string, enabled bool, run func()) mygo.ThumbButton {
		return mygo.ThumbButton{Icon: icon, ToolTip: tip, Disabled: !enabled, Click: func(*mygo.ThumbButton, *mygo.Window) { run() }}
	}
	err := bar.set([]mygo.ThumbButton{
		button(thumbPrev, T("Previous"), s.active, a.pl.Prev),
		button(play, playTip, s.active, a.pl.TogglePlay),
		button(thumbNext, T("Next"), s.active, a.pl.Next),
		button(heart, heartTip, s.canLike, a.likeCurrent),
	})
	if err != nil {
		log.Printf("taskbar: %v", err)
		return
	}
	bar.last = &s
}

func (a *app) initTaskbar() {
	a.taskbar.set = a.win.SetThumbBar
	a.syncTaskbar()
}
