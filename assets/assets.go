package assets

import "embed"

// CursorFS embeds the original .cur and .ani cursor files without modification.
//
//go:embed cursors/*.cur cursors/*.ani
var CursorFS embed.FS

// PreviewPNG embeds the theme preview image.
//
//go:embed preview.png
var PreviewPNG []byte
