package ui

import "github.com/xmhrnx/giode"

const toolbarHeight = 48

// Toolbar is the strip under the native title bar: the search field
// and the global actions. It's Giode's title bar with the window
// buttons left to the system, so on macOS, where the view extends under
// the title bar, it shares the row with the traffic lights and drags
// the window; elsewhere it sits below the native title bar.
type Toolbar struct {
	ui    *UI
	bar   *giode.TitleBarElement
	sync  *IconButton
	theme *IconButton
}

func newToolbar(u *UI) *Toolbar {
	t := &Toolbar{ui: u}
	t.sync = newIconButton("refresh-cw", "Sync all profiles now (F5)", func(giode.ClickEvent) { u.syncAll() })
	t.theme = newIconButton("sun", "Light or dark appearance", func(giode.ClickEvent) { u.toggleTheme() })
	settings := newIconButton("settings", "Settings (Ctrl+,)", func(giode.ClickEvent) { u.settings.open() })
	title := ""
	if toolbarShowsTitle {
		title = "Profile Manager"
	}
	t.bar = giode.TitleBar(u.app, title, giode.Styles{
		Background: colSidebar, Color: colText, Height: toolbarHeight, FontSize: 13,
		FontWeight: giode.FontWeightSemiBold, Padding: giode.SymmetricInset(14, 0),
	}).
		Variant(toolbarVariant).
		NativeButtons().
		Leading(giode.Box(giode.Styles{Width: 340}, u.search)).
		Trailing(t.sync, t.theme, settings)
	return t
}

func (t *Toolbar) Layout(gtx giode.Context) giode.Dimensions {
	if giode.CurrentMode() == giode.ModeDark {
		t.theme.SetIcon("sun")
	} else {
		t.theme.SetIcon("moon")
	}
	t.sync.SetActive(t.ui.syncing)
	return t.bar.Layout(gtx)
}

// NativeFrame styles the system's window frame to match the app: its
// title bar in the toolbar's color, the theme's text and border colors,
// light or dark with the app's theme. Theme tokens follow switches.
func NativeFrame() giode.NativeFrame {
	f := giode.NativeFrame{
		Appearance: giode.FrameAppearanceTheme,
		TitleBar:   colSidebar,
		TitleText:  colText,
		Border:     colBorderStrong,
		Corners:    giode.FrameCornersRound,
	}
	platformFrame(&f)
	return f
}
