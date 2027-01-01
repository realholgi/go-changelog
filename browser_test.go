package changelog

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestBrowserReminder(t *testing.T) {
	chrome := os.Getenv("CHANGELOG_CHROME")
	if chrome == "" {
		t.Skip("set CHANGELOG_CHROME to run the rendered widget test")
	}

	widget := func(id, key, version string) Content {
		return PrepareWithOptions("## ["+version+"]\n\n- Notes\n", version, Options{ModalID: id, StorageKey: key})
	}
	migrated := widget("migrated", "", "v1")
	first := widget("first", "releases", "v1")
	peer := widget("peer", "releases", "v1")
	other := widget("other", "releases", "1")
	early := widget("early", "early-releases", "v1")

	// Bootstrap events are dispatched at its DOM boundary so event order is deterministic.
	page := `<!doctype html><meta charset="utf-8"><style>.d-none,.modal{display:none}</style>
<script>
localStorage.setItem('changelog_seen_djE', '1');
localStorage.setItem('releases', '1');
</script>` + string(migrated.Trigger()) + string(migrated.Modal()) +
		string(first.Modal()) + string(first.Trigger()) + string(first.Trigger()) +
		string(peer.Trigger()) + string(peer.Modal()) + string(other.Trigger()) + string(other.Modal()) +
		string(early.Modal()) + `<script>
document.querySelector('#early').dispatchEvent(new Event('shown.bs.modal'));
</script>` + string(early.Trigger()) + `
<output id="result">pending</output>
<script>
document.addEventListener('DOMContentLoaded', () => {
  const badge = id => document.querySelector('[data-changelog-badge-for="' + id + '"]');
  const version = id => document.querySelector('[data-changelog-version-for="' + id + '"]');
  const hidden = id => getComputedStyle(badge(id)).display === 'none';
  const notify = storageArea => window.dispatchEvent(new StorageEvent('storage', {
    key: 'releases:1', newValue: '1', storageArea
  }));
  const failures = [];
  const check = (condition, name) => { if (!condition) failures.push(name); };
  try {
    check(hidden('migrated') && localStorage.getItem('changelog_seen_djE:v1') === 'v1', 'default legacy migration');
    check(!hidden('first') && !hidden('other'), 'ignore ambiguous custom legacy value');
    check(hidden('early') && localStorage.getItem('early-releases:v1') === 'v1', 'open before DOM ready');

    const modal = document.querySelector('#first');
    modal.dispatchEvent(Object.assign(new Event('shown.bs.modal'), {relatedTarget: badge('first')}));
    check(hidden('first') && hidden('peer'), 'non-bubbling shown event and same-page synchronization');
    check(!hidden('other') && localStorage.getItem('releases:v1') === 'v1', 'exact version isolation');
    modal.dispatchEvent(new Event('hidden.bs.modal'));
    check(document.activeElement === version('first'), 'restore focus to the first badge’s paired trigger');

    badge('other').focus();
    sessionStorage.setItem('releases:1', '1');
    notify(sessionStorage);
    check(!hidden('other') && document.activeElement === badge('other'), 'ignore session storage event');
    localStorage.setItem('releases:1', '1');
    notify(localStorage);
    check(hidden('other') && document.activeElement === version('other'), 'local storage event preserves keyboard focus');
  } catch (error) {
    failures.push(String(error));
  }
  document.querySelector('#result').textContent = failures.join('; ') || 'PASS';
});
</script>`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, page)
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, chrome, "--headless", "--no-sandbox", "--dump-dom", "--user-data-dir="+t.TempDir(), server.URL)
	dom, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			t.Fatalf("Chrome: %v\n%s", err, exit.Stderr)
		}
		t.Fatal(err)
	}
	_, result, _ := strings.Cut(string(dom), `<output id="result">`)
	result, _, _ = strings.Cut(result, `</output>`)
	if result != "PASS" {
		t.Fatalf("rendered widget regressions: %q", result)
	}
}
