package changelog

import (
	"strings"
	"testing"
)

func TestDisplayWithDefaultOptions(t *testing.T) {
	content := Prepare("## [v1.2.0]\n\n- New\n", "v1.2.0")
	trigger := string(content.Trigger())
	modal := string(content.Modal())
	id := displayAttribute(t, modal, "id")
	if strings.Count(trigger, `<button type="button"`) != 2 {
		t.Fatalf("version and badge must be buttons:\n%s", trigger)
	}

	for _, want := range []string{
		`data-bs-target="#` + id + `"`,
		`data-changelog-badge-for="` + id + `"`,
		`New in v1.2.0`,
	} {
		if !strings.Contains(trigger, want) {
			t.Fatalf("Trigger does not contain %q:\n%s", want, trigger)
		}
	}
	for _, want := range []string{
		`aria-label="Close"`,
		`>Changelog</h5>`,
		`>OK</button>`,
	} {
		if !strings.Contains(modal, want) {
			t.Fatalf("Modal does not contain %q:\n%s", want, modal)
		}
	}
}

func TestDisplayWithoutCurrentReleaseNotesHasNoBadge(t *testing.T) {
	const older = "## [1.1.0]\n\n- Older notes\n"
	for _, tt := range []struct {
		name, version, markdown string
	}{
		{"missing release", "1.2.0", older},
		{"empty release", "1.2.0", "## [1.2.0] - 2026-01-01\n\n" + older},
		{"development build", "dev", "## [dev]\n\n- Work in progress\n\n" + older},
	} {
		t.Run(tt.name, func(t *testing.T) {
			content := Prepare(tt.markdown, tt.version)
			trigger, modal := string(content.Trigger()), string(content.Modal())
			if strings.Contains(trigger, "New in") || strings.Contains(modal, "<script>") ||
				!strings.Contains(trigger, `data-bs-toggle="modal"`) || !strings.Contains(modal, "Older notes") {
				t.Fatalf("want older notes accessible without a reminder:\n%s\n%s", trigger, modal)
			}
		})
	}
}

func TestDisplayNormalizesCustomModalID(t *testing.T) {
	content := PrepareWithOptions(
		"## [1.0.0]\n\n- New\n",
		"1.0.0",
		Options{ModalID: "release notes/#1"},
	)
	got := string(content.Trigger()) + string(content.Modal())

	for _, want := range []string{
		`id="release-notes-1"`,
		`data-bs-target="#release-notes-1"`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("display does not contain normalized identifier %q:\n%s", want, got)
		}
	}
}

func TestModalNamesDoNotClaimDerivedIDs(t *testing.T) {
	first := string(PrepareWithOptions(
		"## [1.0.0]\n\n- First\n", "1.0.0", Options{ModalID: "notes"},
	).Modal())
	second := string(PrepareWithOptions(
		"## [1.0.0]\n\n- Second\n", "1.0.0", Options{ModalID: "notesLabel"},
	).Modal())
	combined := first + second
	if strings.Count(combined, `id="`) != 2 || strings.Contains(combined, "aria-labelledby=") {
		t.Fatalf("modal names must not claim derived IDs:\n%s", combined)
	}
}

func TestDisplayControlsHaveNoDerivedIDCollisions(t *testing.T) {
	first := string(PrepareWithOptions(
		"## [1.0.0]\n\n- First\n", "1.0.0", Options{ModalID: "first"},
	).Trigger())
	second := string(PrepareWithOptions(
		"## [1.0.0]\n\n- Second\n", "1.0.0", Options{ModalID: "first-badge"},
	).Trigger())
	if strings.Contains(first+second, `id="`) {
		t.Fatalf("widget controls must not claim derived IDs:\n%s\n%s", first, second)
	}
	if !strings.Contains(first, `data-changelog-badge-for="first"`) ||
		!strings.Contains(second, `data-changelog-badge-for="first-badge"`) {
		t.Fatalf("controls do not identify their modal:\n%s\n%s", first, second)
	}
}

func TestDefaultDisplayIdentityDistinguishesVersions(t *testing.T) {
	const markdown = "## [Unreleased]\n\n- New\n"
	for _, versions := range [][2]string{{"1.2.3+build", "1.2.3-build"}, {"v1", "v1>"}} {
		first := string(Prepare(markdown, versions[0]).Modal())
		second := string(Prepare(markdown, versions[1]).Modal())
		for _, attr := range []string{"id", "data-changelog-storage-key"} {
			if displayAttribute(t, first, attr) == displayAttribute(t, second, attr) {
				t.Errorf("versions %q share %s", versions, attr)
			}
		}
	}
}

func displayAttribute(t *testing.T, markup, name string) string {
	t.Helper()
	_, tail, _ := strings.Cut(markup, ` `+name+`="`)
	value, _, ok := strings.Cut(tail, `"`)
	if !ok || value == "" {
		t.Fatalf("missing %s in:\n%s", name, markup)
	}
	return value
}

func TestModalStylesAcceptDoubleHyphenID(t *testing.T) {
	content := PrepareWithOptions("## [1.0.0]\n\n- New\n", "1.0.0", Options{ModalID: "release--notes"})
	modal := string(content.Modal())
	if displayAttribute(t, modal, "id") != "release--notes" || strings.Contains(modal, "ZgotmplZ") {
		t.Fatalf("custom ID was filtered:\n%s", modal)
	}
}

func TestDisplayPrefixesNumericCustomModalID(t *testing.T) {
	content := PrepareWithOptions(
		"## [1.0.0]\n\n- New\n",
		"1.0.0",
		Options{ModalID: "1 release"},
	)
	if got := string(content.Modal()); !strings.Contains(got, `id="changelog-1-release"`) {
		t.Fatalf("display does not contain a CSS-safe identifier:\n%s", got)
	}
}

func TestDisplayWithCustomOptions(t *testing.T) {
	content := PrepareWithOptions(
		"## [2.0.0]\n\n- New\n",
		"2.0.0",
		Options{
			ModalID:    "releaseNotes",
			StorageKey: "my_app_seen",
			Title:      "Release notes",
			NewIn:      "Fresh in",
			Close:      "Dismiss",
			Confirm:    "Got it",
		},
	)
	got := string(content.Trigger()) + string(content.Modal())

	for _, want := range []string{
		`id="releaseNotes"`,
		`Fresh in 2.0.0`,
		`Release notes`,
		`aria-label="Dismiss"`,
		`>Got it</button>`,
		`data-changelog-storage-key="my_app_seen"`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("display does not contain %q:\n%s", want, got)
		}
	}
}

func TestDirectContentGetsDisplayDefaults(t *testing.T) {
	content := Content{HTML: "<p>Notes</p>"}
	trigger, modal := string(content.Trigger()), string(content.Modal())
	id := displayAttribute(t, modal, "id")
	for _, want := range []string{
		`data-bs-target="#` + id + `"`,
		`aria-label="Changelog"`,
		`aria-label="Close"`,
		`>Changelog</h5>`,
		`>OK</button>`,
	} {
		if !strings.Contains(trigger+modal, want) {
			t.Fatalf("direct Content display missing %q:\n%s\n%s", want, trigger, modal)
		}
	}
}

func TestDisplayWithoutChangelog(t *testing.T) {
	content := Prepare("", "dev")
	if got := string(content.Trigger()); got != "dev" {
		t.Fatalf("Trigger = %q, want dev", got)
	}
	if got := content.Modal(); got != "" {
		t.Fatalf("Modal = %q, want empty", got)
	}
}

func TestDisplayEscapesVersionAndOptions(t *testing.T) {
	const version = `<script>alert("x")</script>`
	content := PrepareWithOptions(
		"## ["+version+"]\n\n- New\n",
		version,
		Options{Title: `<img src=x onerror=alert(1)>`},
	)
	got := string(content.Trigger()) + string(content.Modal())
	if strings.Contains(got, `<script>alert("x")</script>`) || strings.Contains(got, "<img src=x") {
		t.Fatalf("display contains unescaped values:\n%s", got)
	}
}
