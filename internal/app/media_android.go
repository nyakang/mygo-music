package app

import (
	"log"
	"mygo-music/modules/playback"
	"time"
)

func (a *app) bindMedia() {
	c, err := playback.NewControls()
	if err != nil {
		log.Print(err)
		return
	}
	p := a.pl
	err = c.Bind(func(action string, ms int64) {
		a.post(func() {
			switch action {
			case "play", "pause":
				if p.Playing() != (action == "play") {
					p.TogglePlay()
				}
			case "prev":
				p.Prev()
			case "next":
				p.Next()
			case "seek":
				p.Seek(time.Duration(ms) * time.Millisecond)
			}
		})
	})
	if err != nil {
		log.Print(err)
		return
	}
	type state struct {
		name, artist, id string
		duration         int64
		playing          bool
		seek             int
	}
	var last state
	var coverURL string
	var generation uint64
	a.mediaSync = func() {
		var s state
		var url string
		if tr := p.Current(); tr != nil {
			url = tr.Album.ImageURL
			s = state{tr.Name, tr.ArtistNames(), tr.Source + ":" + tr.ID, p.Duration().Milliseconds(), p.Playing(), p.SeekRev()}
		}
		if url != coverURL {
			coverURL = url
			generation++
			if err := c.Artwork(nil); err != nil {
				log.Print(err)
			}
			if url != "" {
				go func(seq uint64) {
					img, err := fetchImage(fetchURL(sized(url, 384)))
					if err != nil {
						return
					}
					_, data, err := shrinkArt(img, 384)
					if err != nil {
						return
					}
					a.post(func() {
						if seq == generation {
							if err := c.Artwork(data); err != nil {
								log.Print(err)
							}
						}
					})
				}(generation)
			}
		}
		if s == last {
			return
		}
		if err := c.Update(s.name, s.artist, s.duration, p.Position().Milliseconds(), s.playing); err != nil {
			log.Print(err)
			return
		}
		last = s
	}
}

const pagePad = 16
const sidebarWidth = 0
