package adminweb

import "embed"

// Dist holds the built Vue admin assets.
//
//go:embed all:dist
var Dist embed.FS
