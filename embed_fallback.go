//go:build !frontend

package main

import "embed"

// Fallback used when the frontend has not been built yet: the server still
// compiles and runs, serving this placeholder page until the real frontend
// is embedded (build with -tags frontend).

//go:embed all:webroot
var frontendFS embed.FS
