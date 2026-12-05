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
key. The badge appears only when there are notes for the current version and
the version is not `dev`. The modal can still show notes for other versions.

Place the trigger and modal in either order. The version button uses the
embedding application's Bootstrap link styles.

```gotemplate
<nav>
  {{.Changelog.Trigger}}
</nav>

<script src="/static/bootstrap.bundle.min.js"></script>
{{.Changelog.Modal}}
```

The embedding application must load Bootstrap 5.

The badge uses an inline script and the changelog styles use an inline
stylesheet. If your Content Security Policy blocks them, the badge stays
hidden and the changelog-specific styles do not apply. The modal can still
open if Bootstrap's own assets are allowed.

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
CSS-safe defaults from the current version. Use distinct `ModalID` values for
displays of the same version on one page. Give each app on the same origin
its own `StorageKey`: `localStorage` is shared across paths on that origin.

Upgrading from punctuation-normalized defaults changes the default IDs and
storage keys. The badge can reappear once for a release already seen.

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
