// Package steps embeds the skills and shared rules that LiteSpec installs.
package steps

import "embed"

// Files holds one folder per skill plus litespec-shared, as they are installed.
//
//go:embed litespec-*/SKILL.md litespec-shared/*.md
var Files embed.FS
