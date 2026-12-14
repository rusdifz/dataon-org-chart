package views

import "embed"

// FS holds embedded HTML templates so both local binary and Vercel serverless
// can render views regardless of working directory.
//
//go:embed *.html
var FS embed.FS
