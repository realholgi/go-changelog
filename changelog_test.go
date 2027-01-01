package changelog

import (
	"strconv"
	"strings"
	"sync"
	"testing"
)

func TestReleaseSectionStopsAtNextRelease(t *testing.T) {
	markdown := `# Changelog

## [Unreleased]

- Not released yet

## [1.2.0] - 2026-07-24

- Released

## [1.1.0]

- Older`

	html := Prepare(markdown, "1.2.0").HTML
	for _, want := range []string{
		`data-version="Unreleased"><h3>Version Unreleased</h3><ul>` + "\n<li>Not released yet</li>",
		`data-version="1.2.0"><h3>Version 1.2.0 — 2026-07-24</h3><ul>` + "\n<li>Released</li>",
		`data-version="1.1.0"><h3>Version 1.1.0</h3><ul>` + "\n<li>Older</li>",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing release body %q in:\n%s", want, html)
		}
	}
}

func TestEmptyFirstDuplicateKeepsDateAndLaterBody(t *testing.T) {
	markdown := "## [1.0.0] - 2026-01-01\n\n## [1.0.0] - 2026-02-01\n\n- Content\n"
	got := Prepare(markdown, "1.0.0")
	if got.Date != "2026-01-01" || strings.Count(got.HTML, `data-version="1.0.0"`) != 1 ||
		!strings.Contains(got.HTML, ">Content</li>") {
		t.Fatalf("got date %q and HTML:\n%s", got.Date, got.HTML)
	}
}

func TestDuplicateVersionsRenderBothSections(t *testing.T) {
	markdown := "## [1.0.0] - 2026-01-01\n\n- First\n\n## [1.0.0] - 2026-02-01\n\n- Second\n"
	got := Prepare(markdown, "1.0.0")

	if got.Date != "2026-01-01" {
		t.Fatalf("Date = %q, want first heading date", got.Date)
	}
	first, second := strings.Index(got.HTML, ">First</li>"), strings.Index(got.HTML, ">Second</li>")
	if first < 0 || second <= first || strings.Count(got.HTML, `data-version="1.0.0"`) != 2 {
		t.Fatalf("HTML does not render both sections in source order:\n%s", got.HTML)
	}
}

func TestPrepareConcurrentCallsKeepReleaseStateIsolated(t *testing.T) {
	const count = 8
	var wait sync.WaitGroup
	for i := range count {
		wait.Add(1)
		go func(version string) {
			defer wait.Done()
			got := Prepare("## ["+version+"]\n\n- "+version+"\n", version)
			if got.Date != "" || !strings.Contains(got.HTML, `data-version="`+version+`"`) ||
				!strings.Contains(got.HTML, ">"+version+"</li>") {
				t.Errorf("version %q produced another call's output: %+v", version, got)
			}
		}(strconv.Itoa(i))
	}
	wait.Wait()
}

func TestCommentOnlyCurrentReleaseDoesNotShowBadge(t *testing.T) {
	for name, body := range map[string]string{
		"single line": "<!-- TODO -->",
		"multiline":   "<!--\nTODO\n-->",
		"blockquote":  "> <!--\n> TODO\n> -->",
		"list":        "- <!--\n  TODO\n  -->",
		"inline":      "### <!-- TODO -->",
	} {
		t.Run(name, func(t *testing.T) {
			markdown := "## [1.0.0] - 2026-07-24\n\n" + body + "\n\n## [0.9.0]\n\n- Older\n"
			got := Prepare(markdown, "1.0.0")
			if got.Date != "2026-07-24" || !strings.Contains(got.HTML, "<li>Older</li>") ||
				strings.Contains(got.HTML, `data-version="1.0.0"`) || strings.Contains(string(got.Trigger()), "New in") {
				t.Fatalf("comment-only release became current notes: date=%q HTML=%s Trigger=%s", got.Date, got.HTML, got.Trigger())
			}
		})
	}
}

func TestReleaseKeepsNotesNextToSuppressedHTML(t *testing.T) {
	got := Prepare("## [1.0.0]\n\n> <!--\n> TODO\n> -->\n>\n> **Visible**", "1.0.0")
	if !strings.Contains(got.HTML, "<strong>Visible</strong>") || !strings.Contains(string(got.Trigger()), "New in") {
		t.Fatalf("lost visible release notes: HTML=%s Trigger=%s", got.HTML, got.Trigger())
	}
}

func TestReleaseHeadingRemainsPermissive(t *testing.T) {
	got := Prepare("## [1.0.0] notes\n\n- Content\n", "1.0.0")
	if !strings.Contains(got.HTML, ">Content</li>") {
		t.Fatalf("missing release body:\n%s", got.HTML)
	}
}

func TestReleaseHeadingsInsideFencesAreCode(t *testing.T) {
	for _, fence := range []string{"```", "~~~"} {
		t.Run(fence, func(t *testing.T) {
			markdown := "## [1.0.0]\n\n" + fence + "markdown\n## [Example]\n" + fence +
				"\n\nAfter the example.\n\n## [0.9.0]\n\nOlder.\n"
			got := Prepare(markdown, "1.0.0").HTML
			if strings.Contains(got, `data-version="Example"`) ||
				!strings.Contains(got, "## [Example]\n</code></pre>\n<p>After the example.</p>\n</div>") ||
				!strings.Contains(got, `data-version="0.9.0"`) {
				t.Fatalf("fence changed release boundaries:\n%s", got)
			}
		})
	}
}

func TestPrepareRendersEveryReleaseAndDate(t *testing.T) {
	markdown := "## [Unreleased]\n\n- Open\n\n## [1.2.0] - 2026-07-24\n\n- Done\n\n## [1.0.0]\n\n- Old\n"
	got := Prepare(markdown, "1.2.0")

	if got.Date != "2026-07-24" {
		t.Fatalf("Date = %q", got.Date)
	}
	for _, version := range []string{"Unreleased", "1.2.0", "1.0.0"} {
		if !strings.Contains(got.HTML, `data-version="`+version+`"`) {
			t.Fatalf("version %q missing:\n%s", version, got.HTML)
		}
	}
}

func TestMissingCurrentVersionHasNoDate(t *testing.T) {
	got := Prepare("## [1.0.0] - 2026-01-01\n\n- First version\n", "dev")
	if got.Date != "" {
		t.Fatalf("Date = %q, want empty", got.Date)
	}
}

func TestReleaseDateExcludesClosingHeadingMarkers(t *testing.T) {
	got := Prepare("## [1.0.0] - 2026-01-01 ###\r\n\r\n- New\r\n", "1.0.0")
	if got.Date != "2026-01-01" || !strings.Contains(got.HTML, "Version 1.0.0 — 2026-01-01</h3>") {
		t.Fatalf("got date %q and HTML:\n%s", got.Date, got.HTML)
	}
}

func TestReleasePreservesLeadingIndentedCode(t *testing.T) {
	got := Prepare("## [1.0.0]\n\n    **literal**\n\n### Added\n\n- **New** feature\n", "1.0.0").HTML
	want := "<pre><code>**literal**\n</code></pre>\n<h3>Added</h3>\n<ul>\n<li><strong>New</strong> feature</li>\n</ul>\n"
	if !strings.Contains(got, want) {
		t.Fatalf("release body lost code indentation or Markdown formatting:\n%s", got)
	}
}

func TestReleaseResolvesReferencesAcrossSections(t *testing.T) {
	markdown := "## [1.0.0]\n\nSee the [guide][docs].\n\n## [0.9.0]\n\nOlder.\n\n[docs]: https://example.com/guide\n"
	got := Prepare(markdown, "1.0.0").HTML
	if !strings.Contains(got, `See the <a href="https://example.com/guide">guide</a>.`) {
		t.Fatalf("release body lost its link definition:\n%s", got)
	}
}

func TestReleaseMetadataIsEscaped(t *testing.T) {
	got := Prepare("## [<script>]\n\n- Content\n", "dev").HTML
	if strings.Contains(got, "<script>") {
		t.Fatalf("HTML contains unescaped version:\n%s", got)
	}
}
