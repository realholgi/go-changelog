# go-changelog

`go-changelog` renders release sections from a `CHANGELOG.md` and provides a
ready-to-use Bootstrap 5 display with a version link, new-release badge, modal,
and `localStorage` reminder.

## Installation

```sh
go get github.com/realholgi/go-changelog
```

## Usage

```go
package main

import (
	_ "embed"

	"github.com/realholgi/go-changelog"
)

//go:embed CHANGELOG.md
var changelogMarkdown string

// version is overridden for release builds with:
// go build -ldflags "-X main.version=v1.2.0" .
var version = "dev"

func main() {
	content := changelog.Prepare(changelogMarkdown, version)
	// Pass Content to html/template as part of the template data.
	_ = content
}
```

`version` belongs to the embedding application. Keep a development fallback
and inject the release version during the build:

```sh
go build -ldflags "-X main.version=v1.2.0" .
```

The value should match the release heading in `CHANGELOG.md`. It is used to
select the current release and derive the default modal ID and browser storage
key. A value of `dev` disables the new-release badge reminder behavior.

Place the trigger and modal where the application needs them:

```gotemplate
<nav>
  {{.Changelog.Trigger}}
</nav>

<script src="/static/bootstrap.bundle.min.js"></script>
{{.Changelog.Modal}}
```

The embedding application must load Bootstrap 5.

Customize the display with options:

```go
content := changelog.PrepareWithOptions(markdown, version, changelog.Options{
	ModalID:    "releaseNotes",
	StorageKey: "my_app_changelog_seen",
	Title:      "Release notes",
	NewIn:      "New in",
	Close:      "Close",
	Confirm:    "Got it",
})
```

When `ModalID` and `StorageKey` are empty, go-changelog derives distinct,
CSS-safe defaults from the current version. Set them explicitly when several
displays represent the same version on one page.

Release headings must use this format:

```markdown
## [Unreleased]

## [1.2.0] - 2026-07-24
```

`Content.HTML` contains every non-empty release section. `Content.Date`
contains the date of the current version when that version exists in the
changelog. If a version appears more than once, its first heading supplies
the date and each non-empty section is rendered once.

If you assign `Content.HTML` yourself, use only trusted HTML. `Modal()` inserts
it without escaping.

## License

MIT
