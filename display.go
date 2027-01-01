package changelog

import (
	"bytes"
	"embed"
	"encoding/base64"
	"html/template"
	"strings"
	"unicode"
)

// Options customizes display IDs, browser storage, and labels.
// Empty IDs and storage keys are derived from the current version; empty labels
// are replaced by English defaults.
type Options struct {
	ModalID    string
	StorageKey string
	Title      string
	NewIn      string
	Close      string
	Confirm    string
}

func (o Options) withDefaults(version string) Options {
	var suffix string
	if o.ModalID == "" || o.StorageKey == "" {
		suffix = base64.RawURLEncoding.EncodeToString([]byte(version))
	}
	if o.ModalID == "" {
		o.ModalID = "changelogModal-" + suffix
	} else {
		o.ModalID = normalizeIdentifier(o.ModalID)
	}
	if o.StorageKey == "" {
		o.StorageKey = "changelog_seen_" + suffix
	}
	if o.Title == "" {
		o.Title = "Changelog"
	}
	if o.NewIn == "" {
		o.NewIn = "New in"
	}
	if o.Close == "" {
		o.Close = "Close"
	}
	if o.Confirm == "" {
		o.Confirm = "OK"
	}
	return o
}

func normalizeIdentifier(value string) string {
	var output strings.Builder
	previousSeparator := false
	for _, r := range value {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' {
			output.WriteRune(r)
			previousSeparator = false
			continue
		}
		if !previousSeparator {
			output.WriteByte('-')
			previousSeparator = true
		}
	}
	normalized := strings.Trim(output.String(), "-")
	if normalized == "" {
		return "changelog"
	}
	first := normalized[0]
	if first >= '0' && first <= '9' {
		return "changelog-" + normalized
	}
	return normalized
}

//go:embed templates/*.html
var displayTemplates embed.FS

var triggerTemplate = template.Must(template.ParseFS(displayTemplates, "templates/trigger.html"))

var modalTemplate = template.Must(template.ParseFS(displayTemplates, "templates/modal.html"))

type view struct {
	Version           string
	HTML              template.HTML
	Available         bool
	ShowBadge         bool
	ModalID           string
	StorageKey        string
	DefaultStorageKey bool
	Title             string
	NewIn             string
	Close             string
	Confirm           string
}

// Trigger renders the version and, when changelog content is available, a
// button to open the Bootstrap modal. The badge requires current release notes.
func (c Content) Trigger() template.HTML {
	return execute(triggerTemplate, c.view())
}

// Modal renders the styles, Bootstrap modal, and localStorage behavior.
// The embedding application must load Bootstrap 5.
func (c Content) Modal() template.HTML {
	return execute(modalTemplate, c.view())
}

func (c Content) view() view {
	options := c.options
	if options.ModalID == "" {
		options = options.withDefaults(c.currentVersion)
	}
	return view{
		Version:           c.currentVersion,
		HTML:              template.HTML(c.HTML),
		Available:         c.HTML != "",
		ShowBadge:         c.hasCurrentRelease && c.currentVersion != "dev",
		ModalID:           options.ModalID,
		StorageKey:        options.StorageKey,
		DefaultStorageKey: c.defaultStorageKey,
		Title:             options.Title,
		NewIn:             options.NewIn,
		Close:             options.Close,
		Confirm:           options.Confirm,
	}
}

func execute(tmpl *template.Template, data view) template.HTML {
	var output bytes.Buffer
	if err := tmpl.Execute(&output, data); err != nil {
		return ""
	}
	return template.HTML(output.String())
}
