# Plugin Template Guidelines

## Overview

This is a minimal Mattermost plugin template. The server is written in Go and the webapp in TypeScript/React.

## Architecture

- `server/` - Go plugin code. Entry point is `main.go` which calls `plugin.ClientMain(&Plugin{})`. The `Plugin` struct in `plugin.go` embeds `plugin.MattermostPlugin` and implements lifecycle hooks (`OnActivate`, `OnDeactivate`, `OnConfigurationChange`). The template demonstrates the engineering standard below with one capability, `hello`:
  - `hello.go` - the shared operation. It takes the caller's user id and enforces authorization itself (refuses no user, an unknown user, or a deactivated one).
  - `command.go` - `/template` with `hello` and `help` subcommands. The autocomplete data is the single list of subcommands; the help reply and the help-docs test read it.
  - `http.go` - `ServeHTTP`: caps every request body at `maxRequestBodyBytes`, matches `/mcp` first, then hands everything else to a `ServeMux` that puts all of `/api/v1/` behind `requireUser`. A new route registers on that mux and is authenticated without doing anything; handlers read identity only from `Mattermost-User-Id`.
  - `mcp.go`, `mcp_tools.go` - the Agents MCP server behind the `EnableMCP` setting, started and stopped on activation and on every config change.
  - `help_docs_test.go` - checks `public/help/` against the code: every page linked, every anchor resolves, every subcommand, MCP tool and setting documented, user-facing replies quoted verbatim, and no remote assets.
- `webapp/` - TypeScript/React webapp. Entry point is `src/index.tsx`. The `Plugin` class's `initialize()` method receives a `PluginRegistry` and Redux `Store` and is where components and hooks are registered. The header button calls the server's `hello` route through `src/client.ts` rather than computing its own answer. Every request goes through `apiFetch`, which sends the `MMCSRF` cookie as `X-CSRF-Token`: with strict CSRF enforcement on, Mattermost drops `Mattermost-User-Id` from a cookie-authenticated plugin request that lacks it, so a write would arrive anonymous.
- `public/help/` - built-in help pages served at `/plugins/<id>/public/help/*.html`, linked from the first setting's `help_text` in `plugin.json` and from `/template help`. The redesigned System Console plugin page does not render `settings_schema.header`, so the header link is only a fallback for older servers. They must work offline: no scripts, CDNs, web fonts or remote images.
- `plugin.json` - plugin manifest. Generates `server/manifest.go` and `webapp/src/manifest.ts` at build time (both gitignored).
- `build/` - build tooling from mattermost-plugin-starter-template (`setup.mk`, `custom.mk`, `manifest/`, `pluginctl/`).
- `assets/` - plugin icon and other static assets bundled at the top level.

## Plugin engineering standard

Plugins created from this template follow this standard. Where a plugin
differs from it, record the difference in that plugin's `CLAUDE.md`.

### Readiness checklist (definition of done)

A plugin is ready when:

| Area | Expectation |
|---|---|
| Build & release | `pr.yml`, `release-please.yml` and `release.yml` pass; release artifact validated |
| Preview | The `preview` label produces a working server, and `.preview/deploy.sh` seeds whatever a reviewer needs to try the plugin |
| Testing | Backend and frontend each reach ≥90% overall and ≥80% for every file, with authorization and visibility tests as well as happy paths |
| Slash commands | Useful subcommands with help, autocomplete, input validation, clear errors and permission checks |
| Help | Help is built into the plugin, kept current, and checked against the code |
| Security | `security-review-all` has been run, findings triaged by a human, fixes covered by regression tests |
| MCP | MCP considered and implemented for the operations it suits |
| Walkthrough | Someone has used the plugin end to end on a preview server and the feedback is written down |

### Workflow

- Use the repo skills in `.claude/skills/` rather than improvising.
- For anything beyond a small fix: `create-plan` (saves to
  `implementation-plans/YY-MM-DD-NN-<name>.md`) → `review-plan` → approval →
  `create-code` → `review-code`.
- One branch and PR per work item, with the `preview` label.
- Run `cleanup` to tear down worktrees after their PRs merge.

| Skill | When to run it |
|---|---|
| `security-review-all` | When adopting the standard, before each release, and after changes to auth, HTTP routes or hooks. Read-only. |
| `add-backend-tests` | Until the Go gate passes (≥90% overall, no file <80%) |
| `add-frontend-tests` | Until the webapp gate passes (same thresholds, Playwright only) |
| `add-slash-cmds` | After adding REST endpoints or features, and before releases |
| `add-help-docs` | After changing settings, commands, endpoints or user-visible behavior, and before releases |
| `add-agents-mcp-server` | To add the MCP server, and again later to expose new tools |

### Bringing a plugin up to the standard

When adopting the standard in an existing plugin, work in this order:

1. **Baseline (no code changes).** Run `security-review-all` and save the
   report without fixing anything. Record coverage baselines with
   `make coverage-backend` and `make coverage-frontend`. Walk through every
   user flow on a preview server and note what is clunky. Combine these into
   a gap report against the readiness checklist.
2. **Harden.** Fix security findings worst first, one PR per finding or small
   cluster, each with a regression test. Then bring backend and frontend
   coverage up to the gate.
3. **Match the standard.** Add slash commands, help docs and MCP, as described
   below.
4. **Polish.** Fix the UX problems from the walkthrough, then demo the plugin
   and record the feedback.

Before each release, re-run `security-review-all`, both test skills and
`add-help-docs`.

### Testing

- `make coverage-backend` and `make coverage-frontend` fail below 90% overall
  or 80% for any file (`COVERAGE_MIN_TOTAL`, `COVERAGE_MIN_FILE`). `pr.yml`
  runs both in place of `make test`, so each suite runs once. The backend
  target runs every Go test (`./...`, with `-race`) but gates only `server/`,
  leaving out `server/main.go` and the generated `server/manifest.go`; the
  frontend gate reads the merged unit and component report.
- The frontend uses Playwright only (`*.spec.ts` unit tests, `*.pw.tsx`
  component tests). Don't add Jest. Migrate any existing Jest suites to Playwright.
- Test permissions and visibility, not only happy paths: a non-member, a
  regular user, a team admin and a system admin should each see and be able
  to do only what they are allowed to.
- `server/manifest.go` is generated. Run `make apply` (or any make target)
  before a bare `go test`, or the build fails with `undefined: manifest`.

### One shared operation per capability

Implement each capability once, as a server-side operation, and have every
front end (REST/UI, slash commands, MCP tools, calls from other plugins) call
it. Behavior must not differ between them. Move logic out of HTTP handlers
into these operations where needed. Each operation enforces authorization
itself, based on the caller's identity.

Input limits live there too: text size, and the number of channels, users or
other targets a request names. Trim and de-duplicate before counting, and
refuse an over-limit request whole before doing any work. A limit enforced in
one front end is missing from the others, and the MCP path is the one most
likely to send a large input.

### Slash commands

- Every plugin ships a slash command with subcommands, autocomplete and a
  `help` subcommand.
- `add-slash-cmds` compares REST endpoints with subcommands and suggests new
  ones. Review its suggestions instead of accepting them all. Record rejected
  suggestions in the skill file as "do not suggest".
- A subcommand enforces exactly the same permission checks as its REST
  counterpart. Reply ephemerally unless the output is meant for the whole
  channel.

### Help docs

- Serve help from the plugin bundle (`public/help/*.html`): setup,
  permissions, workflows, a commands page and troubleshooting. Add a
  server test that checks the help pages against the code, for example that
  every slash subcommand and setting is documented and every link resolves.
- Update help in the same PR as any change to a setting, command,
  authorization rule or visible behavior. Run `add-help-docs` to catch drift.

### MCP server

- Use `add-agents-mcp-server` to expose operations to the Mattermost Agents
  plugin. MCP is just another front end to the shared operations.
- MCP calls keep the caller's identity and permission checks. An agent is
  not an admin.
- Start with read-only tools. Add write tools only when they act with the
  requesting user's identity and permissions.
- Check the license of every dependency before adding it, `pluginmcp` included.
  The template already carries `mattermost-plugin-agents/v2` (Apache-2.0;
  `external/pluginmcp` imports nothing from its source-available
  `enterprise/` tree) and `modelcontextprotocol/go-sdk` (MIT/Apache-2.0).
- `pluginmcp.GetUserID(ctx)` is the only trustworthy user id inside a tool.
  Pass it to the shared operation, which refuses `""`. Never read
  `Mattermost-User-Id` or `X-Mattermost-UserID` from headers in a tool.
- In `ServeHTTP`, `serveMCPIfMatch` runs after the body cap and before any
  route, method check or session check. Don't add an auth gate around it;
  `pluginmcp` refuses callers other than the Agents plugin.
- Keep to about ten tools. Prefer one tool with union-typed arguments over
  several narrow ones.
- Keep `ExposeExternal: false`. With `true`, the tools also join the Agents
  plugin's external MCP aggregate, which MCP clients outside Mattermost can
  reach. Turn it on only as a reviewed decision, recorded in the plugin's
  `CLAUDE.md`.
- `Unregister` cancels a server's registration for good, so each time
  `EnableMCP` turns on, `syncMCPServer` builds a new server rather than
  re-registering the old one.

### Security

- Treat `security-review-all` findings as leads that need human triage, in
  addition to the established security process.
- Pay particular attention to authorization boundaries, private-channel
  membership and data visibility, leakage through search, summaries or
  aggregates, privileged admin operations and their audit trail, and
  sensitive material committed to the repo.
- Take the user's identity only from the `Mattermost-User-Id` header. Never
  trust user or actor IDs in request bodies or post props.
- Register every REST route on the `/api/v1` mux in `server/http.go`, so the
  session check is the router's, not each handler's. A route that must work
  without a session (a static page, a webhook) goes on the root mux on
  purpose, and carries no data.
- Every request body is capped before anything reads it, `/mcp` included.

### Mattermost API pitfalls

Each of these cost a fix in a plugin built to this standard.

- **Reading a public channel.** `HasPermissionToChannel` with
  `PermissionReadChannelContent` answers false for a team member who never
  joined a public channel, though Mattermost shows them its posts. For a public
  channel (archived ones included), also accept `HasPermissionToTeam` with
  `PermissionReadPublicChannel` on its team. Test a channel member, a team
  member outside a public channel, a guest, a user who left a private channel,
  and an archived channel.
- **Deleting while paging the KV store.** `KV.ListKeys` pages by offset.
  Deleting keys inside the scan shifts later keys left, and the next page skips
  exactly as many. Collect every page first, then delete.
- **Concurrent writes.** Two requests that load, change and save the same KV
  record lose one write. Save with compare-and-set against the bytes that were
  loaded (`KVSetWithOptions` with `Atomic` and `OldValue`), and answer a
  conflict with 409. A hook has no caller to answer, so it reloads and decides
  again, with a fixed number of attempts.
- **Reaction hooks.** Don't re-read a post's reactions inside
  `ReactionHasBeenAdded` or `ReactionHasBeenRemoved`. Mattermost serves them
  from a cache or read replica, and a re-added reaction keeps its original
  `CreateAt`. Judge each event by its own timestamps.
- **Posts the plugin makes.** Side effects post as the plugin's bot, never as
  the user who triggered them, so nothing lands in a channel that user cannot
  post in. A bot post never fires `@all`, `@channel` or `@here`, and a user's
  post fires them only with `PermissionUseChannelMentions`.
- **Pages served without a session.** A page that must load without auth (a
  pop-out window, for example) carries no data in its HTML. It fetches
  everything from the authenticated API, and escapes every value it writes
  into the DOM.

## Coding conventions

- Match the style of surrounding code.
- Don't add speculative features or abstractions. In this template repo itself, keep the plugin minimal and limit it to the shared standard.
- Server: follow Mattermost plugin API conventions. Use `p.API.LogError`/`LogWarn`/`LogInfo` for logging.
- Webapp: prefer functional React components with hooks.
- Don't write the em dash character (U+2014) in any tracked file: code, comments, docs, workflows or commit-tracked text. `TestNoEmDashInTrackedFiles` in `server/hygiene_test.go` fails on the character and its three HTML entity forms. `CHANGELOG.md` is excluded because release-please writes it. Where code must match the character, write it as an escape.

## Build and test

- `make dist` - build the plugin bundle
- `make check-style` - lint both Go and webapp code
- `make test` - run tests
- `make coverage` - the Go and webapp coverage gates (`coverage-backend`, `coverage-frontend`)
- `make deploy` - build and deploy to a running Mattermost server

Webapp coverage uses c8 over V8 data. Unit tests (`*.spec.ts`) run under c8 in Node; component tests (`*.pw.tsx`) run in Chromium, so `webapp/playwright/ct-coverage.ts` collects coverage through CDP and must be where they import `test` and `expect` from (eslint enforces it). Collection runs only when `PW_CT_COVERAGE` is set, which `npm run test:pw-ct-coverage` does, so `make test` stays fast and the CI coverage gate still sees component coverage. The fixture must keep every entry in a source map's `sources`: mappings index into that array, and dropping entries makes c8 silently report nothing.

## Air-gapped (enclave) builds

`make dist` is able to run with **no network access**. See
[`docs/ENCLAVE.md`](docs/ENCLAVE.md) for the full workflow; the essentials:

- `make enclave-bundle` (networked machine) produces a self-contained tarball;
  inside the enclave, `make dist` builds from it. `make enclave-preflight`
  checks the enclave has a new enough Go and Node.
- `vendor/` and `build/enclave/` are **generated artifacts and gitignored**:
  `make enclave-stage` produces them and the tarball carries them. Don't commit
  either: plugins that never target an enclave should carry no cost, and there
  is no vendor tree to drift from `go.mod`.
- Offline mode auto-enables inside a shipped bundle, or explicitly via
  `make OFFLINE=1 dist`, useful to prove a change didn't introduce a fetch. It
  sets `GOFLAGS=-mod=vendor GOPROXY=off GOTOOLCHAIN=local` and installs npm
  packages from a staged cache with `--offline --ignore-scripts`.
- Only the **plugin build** is supported offline. Lint, test and security
  targets download tooling and deliberately fail fast in offline mode.
- Don't add a webapp `postinstall` step that downloads anything, and prefer Go
  dependencies that vendor cleanly; both break the enclave build.

## Commits and releases

This repo automates releases with **release-please** driven by
[Conventional Commits](https://www.conventionalcommits.org/). Full details live
in [`docs/RELEASING.md`](docs/RELEASING.md); the essentials:

- **Write conventional commit subjects** (and PR titles, since PRs squash-merge).
  The prefix drives the version bump: `feat:` → minor, `fix:`/`perf:`/`deps:` →
  patch, `feat!:` or a `BREAKING CHANGE:` footer → major. `chore:`/`docs:`/
  `test:`/`refactor:`/`style:`/`build:`/`ci:` don't bump or appear in the
  changelog.
- **Do not** hand-edit `plugin.json`'s `version` or `CHANGELOG.md` for a normal
  release; release-please owns them via its Release PR. The version is seeded at
  `0.1.0`.
- A release ships when the maintainer merges the open "chore(main): release
  X.Y.Z" PR, which tags `vX.Y.Z` and fires `release.yml`.

## CI and security

Workflows live in `.github/workflows/`: `pr.yml` (style/test/build), `security.yml`
(SBOM + Grype + CodeQL → Code Scanning), `release-please.yml`, `release.yml`, and
`preview.yml` (the `preview` PR label deploys `pr.yml`'s `plugin-dist` artifact to a
throwaway server; keep that artifact a single `dist/*.tar.gz`). Server setup beyond the
bundle goes in `.preview/` (`mattermost.env` for `MM_*` settings, `deploy.sh` run after
install), which both the preview and `make deploy` apply; previews read it from the base
branch, so changes reach them only after merge.
Everything is reproducible locally through `make`: CI runs the same targets, so
verify changes with these before pushing:

- `make check-style && make coverage` - what `pr.yml` gates on (`make test` runs the same suites without the coverage gates)
- `make sbom-audit` - dependency CVE scan (fails on HIGH/CRITICAL)
- `make govulncheck` - reachable Go vulnerability scan (fails on any)
- `make codeql-analyze && make security-gate` - static analysis + finding gate
- `make release` - the full security-gated pipeline `release.yml` runs on a tag

When touching dependencies or adding code, expect the security workflow to gate
the PR. Suppress false-positive CVEs in `.grype.yaml` with a documented reason
(never blanket-ignore). See [`docs/SECURITY.md`](docs/SECURITY.md) for the full
process, the Code Scanning requirement, and release signing.

GitHub Actions are pinned to full commit SHAs with a `# vX.Y.Z` comment. When
adding or bumping an action, resolve the tag to its commit SHA and keep the
comment accurate, and don't use floating tags like `@v4`.
