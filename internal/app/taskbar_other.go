//go:build !windows

package app

type taskbar struct{}

func (*app) syncTaskbar() {}
func (*app) initTaskbar() {}
