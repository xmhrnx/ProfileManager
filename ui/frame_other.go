//go:build !darwin

package ui

import "github.com/xmhrnx/giode"

// Elsewhere the native title bar shows the app's icon and name, so the
// toolbar under it holds only the search field and actions.
const toolbarShowsTitle = false

var toolbarVariant = giode.TitleBarSystemVariant()

func platformFrame(*giode.NativeFrame) {}
