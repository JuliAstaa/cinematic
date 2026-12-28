// Package assets embeds the mock artwork and the demo reel, so the API runs as
// a single binary. Real media will be read from storage instead.
package assets

import "embed"

//go:embed posters backdrops reel
var Files embed.FS
