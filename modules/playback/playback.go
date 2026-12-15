// Package playback connects the Go player to Android media controls.
package playback

// Controls publishes state and forwards transport commands to the Go UI thread.
//
//mygo:native
type Controls interface {
	Artwork(data []byte) error
	Bind(command func(string, int64)) error
	Update(title, artist string, duration, position int64, playing bool) error
}
