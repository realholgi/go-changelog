// Package changelog prepares a Keep a Changelog-style Markdown document for a
// reusable Bootstrap display.
package changelog

import (
	"bufio"
	"bytes"
	"html"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// Content contains the rendered changelog and the current release date.
type Content struct {
	// HTML is rendered by Prepare. Modal inserts it without escaping.
	// Assign only trusted HTML to this field.
	HTML string
	Date string

	currentVersion    string
	hasCurrentRelease bool
	options           Options
	defaultStorageKey bool
}

// Prepare renders every non-empty release section with the default options.
func Prepare(markdown, currentVersion string) Content {
	return PrepareWithOptions(markdown, currentVersion, Options{})
}

// PrepareWithOptions renders every non-empty release section in source order
// and configures the display.
func PrepareWithOptions(markdown, currentVersion string, options Options) Content {
	source := []byte(markdown)
	document := markdownEngine.Parser().Parse(text.NewReader(source))
	renderer := markdownEngine.Renderer()

	var output strings.Builder
	var writer *bufio.Writer
	var version, date, currentDate string
	foundCurrent, sectionOpen := false, false
	hasCurrentRelease := false
	for node := document.FirstChild(); node != nil; node = node.NextSibling() {
		if nextVersion, nextDate, ok := releaseHeading(node, markdown); ok {
			if sectionOpen {
				output.WriteString(`</div>`)
				sectionOpen = false
			}
			version, date = nextVersion, nextDate
			if !foundCurrent && version == currentVersion {
				currentDate = date
				foundCurrent = true
			}
			continue
		}
		if version == "" || !hasNotes(node, source) {
			continue
		}
		if !sectionOpen {
			if version == currentVersion {
				hasCurrentRelease = true
			}
			escapedVersion := html.EscapeString(version)
			output.WriteString(`<div class="changelog-section" data-version="`)
			output.WriteString(escapedVersion)
			output.WriteString(`"><h3>Version `)
			output.WriteString(escapedVersion)
			if date != "" {
				output.WriteString(` — `)
				output.WriteString(html.EscapeString(date))
			}
			output.WriteString(`</h3>`)
			sectionOpen = true
		}
		if writer == nil {
			writer = bufio.NewWriter(&output)
		}
		if err := renderer.Render(writer, source, node); err != nil {
			panic(err) // The default renderer writes only to an in-memory buffer.
		}
	}
	if sectionOpen {
		output.WriteString(`</div>`)
	}

	return Content{
		HTML:              output.String(),
		Date:              currentDate,
		currentVersion:    currentVersion,
		hasCurrentRelease: hasCurrentRelease,
		options:           options.withDefaults(currentVersion),
		defaultStorageKey: options.StorageKey == "",
	}
}

var markdownEngine = goldmark.New()

func hasNotes(node ast.Node, source []byte) bool {
	switch node.Kind() {
	case ast.KindHTMLBlock, ast.KindRawHTML, ast.KindLinkReferenceDefinition:
		return false
	case ast.KindText:
		return len(bytes.TrimSpace(node.(*ast.Text).Value(source))) != 0
	case ast.KindBlockquote, ast.KindList, ast.KindListItem, ast.KindParagraph, ast.KindTextBlock, ast.KindHeading, ast.KindEmphasis:
		for child := node.FirstChild(); child != nil; child = child.NextSibling() {
			if hasNotes(child, source) {
				return true
			}
		}
		return false
	default:
		return true
	}
}

func releaseHeading(node ast.Node, markdown string) (version, date string, ok bool) {
	heading, ok := node.(*ast.Heading)
	if !ok || heading.Level != 2 || heading.Lines().Len() == 0 {
		return "", "", false
	}
	segment := heading.Lines().At(0)
	lineStart := strings.LastIndexByte(markdown[:segment.Start], '\n') + 1
	line := markdown[lineStart:segment.Stop]
	if !strings.HasPrefix(line, "## [") {
		return "", "", false
	}
	end := strings.Index(line[len("## ["):], "]")
	if end == -1 {
		return "", "", false
	}
	end += len("## [")
	version = line[len("## ["):end]
	if version == "" {
		return "", "", false
	}

	rest := strings.TrimSpace(line[end+1:])
	if strings.HasPrefix(rest, "- ") {
		date = strings.TrimSpace(strings.TrimPrefix(rest, "- "))
	}
	return version, date, true
}
