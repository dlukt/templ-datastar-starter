package assets

import "embed"

// Files are the source assets embedded into the production binary.
// There is no Node build in this milestone; Go serves these bytes as-is.
//
//go:embed css/app.css js/app.js
var Files embed.FS
