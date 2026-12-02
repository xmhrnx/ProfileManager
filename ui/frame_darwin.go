//go:build darwin

package ui

import "github.com/xmhrnx/giode"

// On macOS the view runs under a transparent title bar, as in Finder
// and Safari: the toolbar shares its row with the traffic lights and
// carries the app's name, so the system's title is hidden.
const toolbarShowsTitle = true

var toolbarVariant = giode.TitleBarMac

func platformFrame(f *giode.NativeFrame) {
	f.ContentUnderTitleBar = true
	f.HideTitle = true
}
