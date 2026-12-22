# Development

Requirements: Go 1.26 or newer, Node.js 22 or newer, and the [Wails CLI](https://wails.io/docs/gettingstarted/installation) v2.17.

```bash
git clone https://github.com/kunalgoesbyken/gostman.git
cd gostman
```

Desktop app with hot reload:

```bash
cd gostman-gui
wails dev
```

Web app (two terminals):

```bash
go run ./cmd/local            # request proxy on :8787, from the repository root
```

```bash
cd gostman-gui/frontend
npm install
npm run dev:web               # http://localhost:3000
```

Production builds:

```bash
cd gostman-gui && wails build                 # desktop binary in build/bin
cd gostman-gui/frontend && npm run build:web  # static site in dist-web
```

Checks run by CI:

```bash
go build ./... && go vet ./...                           # repository root
cd gostman-gui && go build ./... && go vet ./...
cd gostman-gui/frontend && npm run i18n:check && npm run build && npm run build:web
go generate ./locales ./workspace && git diff --exit-code -- locales workspace/request_defaults.json     # repository root
```

## Tests and pull requests

The repository keeps no test files, tracked or not. Write the tests you run in a scratch folder or module outside the checkout (a Go module with `replace github.com/kunalgoesbyken/gostman => <path to your checkout>` works), and describe in the pull request what you ran and what it showed. A test file added to a pull request is dropped when it is merged.

A pull request from a fork gets a comment from the Vercel bot asking for authorization to deploy a preview. You can ignore it; the maintainer checks previews separately.

## Contributor License Agreement

Every contributor signs the [CLA](CLA.md) once. When you open your first pull request, a bot comments with the sentence to post as a new comment; the check passes after you do. You keep the copyright in your work.

## Translations

Interface text lives in `locales/en/` and is translated in `locales/<language>/`. Do not hard-code English in components: add it to the text module and its JSON file. Run `npm run i18n:check` in `gostman-gui/frontend` after editing any file in `locales/`, and `go generate ./locales` after changing a Go message. To request a language or report a translation, use [issue #15](https://github.com/kunalgoesbyken/gostman/issues/15). [docs/translating.md](docs/translating.md) has the details.

## Layout

| Path | Contents |
| --- | --- |
| `engine/` | Go package that prepares and sends requests. Shared by the desktop app and the web proxy, so both behave the same. |
| `rpc/` | Go package for gRPC: reflection, `.proto` compilation and calls. |
| `workspace/` | A collection as YAML files in a folder. `request_defaults.json` holds the defaults of a new request. It is generated from `DefaultRequest` and the struct tags (`go generate ./workspace`) and the interface imports it. |
| `runner/` | The send pipeline in Go for the command line, running the app's script code in an embedded JavaScript engine. |
| `mock/` | The mock server. |
| `agent/`, `mcp/`, `redact/` | The MCP server, its tools and the redaction of secrets. |
| `mcpclient/` | The MCP client used to test MCP servers. |
| `capture/`, `loopback/` | The forwarding capture and the localhost-only listener it shares with the mock server. |
| `cmd/` | The command line programs: `gostman/` and `local/` (see `cmd/local/` below). |
| `cmd/gostman/` | The `gostman` command line. |
| `gostman-gui/` | Wails desktop application: `app.go` (bindings and storage), `websocket.go`, packaging assets in `build/`. |
| `gostman-gui/frontend/` | React interface used by both targets. `src/App.jsx` is the desktop entry, `src/WebApp.jsx` the web entry. |
| `gostman-gui/frontend/src/lib/` | Interface logic without JSX, one folder per domain: `request`, `response`, `tree` (collection tree, sidebar, search, trash), `run` (send pipeline, runner, load and negative tests), `data` (import, export, share, scan and lint clients), `specs`, `variables`, `auth`, `secrets`, `json`, `storage`, `shell` (dialogs, windows, shortcuts, platform), `features`, `appearance`, `tabs`, `mcp`, `graphql`, `grpc`, `capture`, `codegen`, `git`, `mock`, `flows`, `monitors`, `realtime`, `ai`, `scripting`, `actions` (action handlers for files, folders, requests, history and runs), `agents` (agent activity and session), `binary` (decodes binary bodies such as CBOR and MessagePack), `comments` (request and folder comments), `conditions` (condition presets and simulation), `dependencies` (request dependency graph), `markdown` (Markdown rendering), `proxy` (proxy settings), `backend`, `i18n` and `docs`. A `*Text.js` module sits in the folder of the code that uses it. The files left at the top are shared on purpose, for example small helpers (`utils`, `dataUtils`, `base64`, `byteSize`, `constants`, `idle`, `webAddress`, `shownUrl`, `markdown`, `motion`), app-wide modules (`appText`, `appStoreText`, `dataText`, `sizeText`, `workspaceActions`) and the files the site build reads (`siteLinks`, `firstVisit`, `routePrefetch`, `pwa`, `about`, `docs`). |
| `gostman-gui/frontend/src/components/` | React components in the same domain folders (`request`, `response`, `sidebar`, `shell`, `tools`, `variables`, `data`, `auth`, `mock`, `git`, ...), plus `ui/` for primitives, `landing/` and `docs/` for the site. `Workspace` and the page components (`LandingPage`, `GuidePage`) stay at the top. A new file goes in the folder of its domain, not at the top. |
| `api/` | Vercel serverless functions. `proxy.go` exposes the engine to the web app. |
| `cmd/local/` | The same proxy as a local server for development. |
| `loader/` | Loads an export file or workspace folder for the command line, including Bruno and OpenCollection folders, as a collection the runner sends. |
| `importer/` | Converts Bruno and OpenCollection folders, with their scripts, checks and auth, into Gostman workspace files. |
| `openapi/` | Reads OpenAPI documents for contract checks, fuzzing, examples, diff, mock routes and importing a spec as a collection. |
| `scan/` | Secret scanner: token formats, entropy checks and the rules that decide whether a value is a credential. |
| `fuzz/` | Fuzzing of OpenAPI operations: builds altered cases from the schema and runs them. |
| `loadtest/` | Load test runner: workers, pacing, stages, latency histogram and thresholds. |
| `monitor/` | Scheduled runs: stores run records, compares runs over time and sends failure notifications. |
| `tui/` | The terminal interface for browsing, editing and sending requests, with the Git tab. |
| `secrets/` | Clients for secret managers such as Vault, AWS, Azure, Google Cloud, 1Password and Bitwarden. |
| `ai/` | AI assistant providers (Anthropic, Gemini, OpenAI) and their request and error handling. |
| `gitutil/` | Git and GitHub helpers: branches, diffs, commits, the GitHub CLI and change history. |
| `locales/` | Translations and the generated message codes used by the app and the command line. |
| `editors/` | Editor integrations; `editors/vscode/` is the VS Code extension. |
| `editors/vscode/` | The VS Code extension for workspace files. |
| `examples/` | Example workspace collections that call public test APIs. |
| `docs/` | User documentation. |
| `atomicfile/` | Writes a file through a temporary file and rename so a crash does not leave half a file. |
| `awscreds/` | Reads AWS profiles, SSO sessions and `credential_process` for Signature V4 auth. |
| `childproc/` | Runs a child process with capped output and no console window on Windows. |
| `datafile/` | Reads CSV, XLSX and JSON data files for `--data`. |
| `deeplink/` | Parses `gostman://` links that open a workspace or request in the app. |
| `jsonvalue/` | JSON values and JSON pointers shared by the spec and document code. |
| `kerberos/` | Kerberos and SPNEGO for Negotiate auth. |
| `pac/` | Evaluates PAC scripts to pick a proxy. |
| `responses/` | Keeps recent responses for the desktop app's History, outside the workspace. |
| `skills/` | The embedded agent skill file (`SKILL.md`). |
| `versioncheck/` | Checks for a newer version and shows the update notice. |
| `wait/` | Waits for a duration and stops early when the context is cancelled. |
| `yamlvalue/` | Decodes YAML into JSON-like values while keeping scalar types. |
| `.github/` | CI workflows and Dependabot config. |
| `scripts/` | Install scripts and package update scripts. |
| `packaging/` | Files for package managers such as winget. |
| `benchmarks/` | Benchmark scripts, a workspace generator and recorded results. |
| `screenshots/` | Screenshots used by the README and docs. |

`git blame` shows the commit that moved the frontend files into folders for every moved line. Run `git config blame.ignoreRevsFile .git-blame-ignore-revs` once per clone to skip the commits listed in that file; GitHub already does.

## Releasing

Releases are automatic. Change `info.productVersion` in `gostman-gui/wails.json` and push to `main`. If no release exists for that version, the workflow builds the installers on Windows, macOS and Linux and publishes them as `v<version>`. The release waits for the CI run of the same commit and publishes nothing when that run fails. Start the workflow by hand from the Actions tab to skip the wait.
