package webdashboard

import (
	"embed"
)

// distFS holds the built React dashboard assets.
// Build the frontend first with:
//   cd dashboard/app && npm install && npm run build
//
//go:embed dist/**
var distFS embed.FS
