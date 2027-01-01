# Changelog state machines

The Go library prepares a value and renders two HTML fragments. It does not own application build state, HTTP request retries, or Bootstrap transitions. The example prepares one value at startup and shares it read-only between requests. The browser owns reminder state and persists acknowledgment in origin-local storage.

## Release scan and date selection

Owner: `PrepareWithOptions` and `releaseHeading` in [changelog.go](changelog.go). Goldmark first parses the full document. Only top-level level-two headings in `## [version]` form are release boundaries, so matching text inside fences, quotes, and lists does not start a release. The first matching heading records the current date independently of whether that heading has a body.

| State | Input | Next state and effect |
| --- | --- | --- |
| Before a release | Body node | Stay; ignore preamble |
| Before a release or waiting for notes | Release heading | Wait for notes under the new version and date |
| Waiting for notes | Reference definition or a block with only suppressed HTML, including in quotes or lists | Stay; emit no section |
| Waiting for notes | Renderable body | Open the section, emit heading and body, and mark current notes present if its version matches exactly |
| Section open | Renderable body | Stay; append body |
| Section open | Inert node | Stay; ignore it |
| Section open | Release heading | Close the section; wait for notes under the new heading |
| Any scan state | End of document | Close an open section and return the prepared value |

Date selection is a separate two-state latch: the first exact current-version heading moves **not found** to **found**, storing its date even if empty; later headings cannot change it. The current-notes flag latches only when a current-version section opens. Duplicate headings can therefore supply one date and multiple bodies. Each non-empty section renders once, in source order. The scan checks Markdown nodes for content and renders qualifying blocks directly to the output, without a scratch buffer per node. The scanner, builder, and metadata are per call. Goldmark initializes its shared parser and renderer with `sync.Once`, then uses a per-call parse context, AST, and output writer. Concurrent calls and retries do not advance another call's scan.

## Display projection and modal

Owners: `Content.view` in [display.go](display.go), [trigger.html](templates/trigger.html), and [modal.html](templates/modal.html). `Trigger` and `Modal` project the same value independently; rendering neither consumes it nor acknowledges it. Repeated renders are equivalent. Parallel rendering is safe with immutable `Content` and distinct output writers; concurrent writes to the same caller-owned `Content` are outside the contract.

| Input | Display state | Output |
| --- | --- | --- |
| No HTML | Unavailable | Version text only; no modal or badge |
| HTML, but no prepared current notes or version is `dev` | Available, no reminder | A labeled trigger and a modal |
| HTML and prepared current notes for a non-`dev` build | Available, reminder eligible | The same trigger and modal, plus an initially hidden badge and reminder script |

`Content.HTML` may hold trusted custom HTML. It controls availability, not date or current-notes metadata from `Prepare`. Direct construction has no release metadata and gets display defaults on render. Prepared values already have resolved options. A generated modal ID is not normalized again: a trailing `-` can be part of the encoded version. Supply distinct modal IDs after normalization on a shared page, including distinct IDs for multiple displays of the same version. The modal ID is the widget's DOM ID; its buttons use the same Bootstrap target and identify themselves with data attributes scoped by that modal ID, avoiding collisions with another widget's modal ID. The modal has an accessible name from its title option without claiming a derived title ID.

| Bootstrap state | Event | Next state and library effect |
| --- | --- | --- |
| Hidden | Accepted open from a trigger or programmatic `show()` | Opening; no acknowledgment yet |
| Hidden | Canceled open | Hidden; no acknowledgment |
| Opening | `shown.bs.modal` on this modal | Shown; acknowledge if eligible, even if the event does not reach `document` |
| Shown | Accepted close | Closing; acknowledgment is not undone |
| Shown | Canceled close | Shown |
| Closing | `hidden.bs.modal` | Hidden; if a badge opened it, restore focus to that badge's paired version button |

Bootstrap owns visibility, animation, and whether to accept or ignore requests while transitioning. Without Bootstrap the buttons cannot open a modal. If CSP blocks the inline script, the badge remains hidden and Bootstrap can still open the modal. The trigger and modal may appear in either source order; initialization runs when the DOM is ready, but a completed open can be recorded before then.

## Browser reminder and persistence

Owner: [modal.html](templates/modal.html). An acknowledgement is scoped to an origin, a storage namespace, and the exact release version. The storage key is the configured namespace plus the exact version (without stripping a leading `v`), so two versions never update the same entry. One page shares its in-memory acknowledgments among matching widgets. The page can remember a successful open even when persistence is unavailable.

| Reminder state | Event or guard | Next state and effect |
| --- | --- | --- |
| Pending DOM | Ready, neither memory nor storage has acknowledgment | Visible |
| Pending DOM | Acknowledgment observed before or at readiness | Hidden, seen |
| Pending DOM or visible | Default namespace has a matching legacy acknowledgment on readiness or `pageshow` | Hidden, seen; try to save the exact-version entry |
| Pending DOM or visible | Own modal reaches `shown.bs.modal` | Hidden, seen; notify same-page widgets and attempt persistence |
| Pending DOM or visible | Matching same-page notification, `localStorage` event, or exact-version record found on `pageshow` | Hidden, seen; if synchronization hides a focused badge, focus its paired version button |
| Any | `sessionStorage` event | No change |
| Hidden, seen | Another completed open | Stay hidden; retry persistence, including after a write failure |
| Hidden, seen | Other versions write; records are deleted or cleared | Stay hidden in this document |
| Any | New document | Start pending; read the current record again |

Only a completed open creates a new acknowledgment. A failed read is treated as no persisted acknowledgment; a failed write cannot undo what the current page knows. Two tabs acknowledging the same release write the same value. Different releases do not compete for a last-writer slot. Other tabs converge when browser storage is shared and notifications are delivered, or on `pageshow` if a matching record exists. If storage is blocked, another tab or reload may still show the reminder; that is expected. Migration only reads the old unversioned record for a generated namespace, which already identifies the exact version. It checks the legacy value with its old leading-`v` convention and leaves that record in place for older pages. A custom namespace's legacy record cannot distinguish `v1` from `1` and is ignored. Clearing local storage permits the next document to remind again.

## Example request lifecycle

Owner: [example/main.go](example/main.go). A build supplies a version or keeps `dev`. The process prepares content and parses the page template before listening. `ListenAndServe` failure terminates the example. Each accepted request independently executes the shared read-only template against its own response writer; success ends that request, and the example reports execution failure as HTTP 500 if the response has not yet been committed. A disconnected client may receive a partial response. Retrying creates a new request and does not change server-side changelog state. Browser acknowledgment is never sent back to the server.

## Confirmed issues, ranked by impact

The issue groups include failures from `4c2aa43` and regressions found during review of the first fix. The transition tables above describe the corrected behavior.

| Issue | Reachable invalid state and evidence | Regression |
| --- | --- | --- |
| **SM-1 — Broken widget target (highest)** | Direct `Content` with HTML rendered an empty ID, target `#`, and empty labels. Derived button and title IDs could occupy another widget's modal ID. The first fix also normalized generated IDs twice, merging `v1>` (`changelogModal-djE-`) with `v1` (`changelogModal-djE`). | `TestDirectContentGetsDisplayDefaults`, `TestDisplayControlsHaveNoDerivedIDCollisions`, `TestModalNamesDoNotClaimDerivedIDs`, `TestDefaultDisplayIdentityDistinguishesVersions` |
| **SM-2 — Acknowledgment lost or stale under interleaving** | An open before DOM readiness or a `shown` event stopped at the modal could be lost. Upgrades ignored previous default acknowledgments. Shared custom keys allowed older tabs to overwrite newer releases and confused `v1` with `1`; `sessionStorage` events could also be mistaken for persisted acknowledgment. Hiding a focused badge could lose focus, and closing with duplicate trigger placements could focus the wrong placement. | `TestBrowserReminder` checks rendered widgets in Chromium: migration, early and modal-local events, exact-version and same-page synchronization, storage area, and paired focus. |
| **SM-3 — False current-release notes** | Suppressed HTML opened a section and latched current notes. The first fix matched a single omission marker, but Goldmark emits two for a multiline comment and wraps nested comments in container tags. It also allocated and copied a scratch buffer per body node. Structural filtering keeps the heading date and lets visible notes render directly to the output. | `TestCommentOnlyCurrentReleaseDoesNotShowBadge`, `TestReleaseKeepsNotesNextToSuppressedHTML` |

`TestPrepareConcurrentCallsKeepReleaseStateIsolated` exercises the shared parser and renderer under the race detector. Run the browser regression with `CHANGELOG_CHROME=google-chrome go test -run '^TestBrowserReminder$' .` or set `CHANGELOG_CHROME` to the local Chromium executable.
