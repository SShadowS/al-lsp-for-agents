# Changelog

All notable changes to AL LSP for Agents are documented here.

## [1.19.3] - 2026-12-05

### Fixed
- **Linux and macOS: the AL Language Server could still be left running** when the client had already exited during shutdown. If the AL server sent anything in that moment, writing it to the closed client killed the wrapper before it had stopped the server, and the lock file stayed behind. The wrapper now carries on and finishes the cleanup. Thanks to sergeyol for the report and the fix. (#21) Same al-sem build as 1.19.2.

## [1.19.2] - 2026-12-05

### Fixed
- **On Linux and macOS, every session left the AL Language Server running** (about 70 to 90 MB each). Claude Code ends a session with `shutdown` and then SIGTERM. The wrapper didn't handle the signal, Unix doesn't kill children with their parent, and the AL server ignores `exit` anyway. The wrapper now stops it on `exit`, on SIGTERM, SIGINT and SIGHUP, and when stdin closes. On Linux it also goes down if the wrapper is SIGKILLed. Windows was never affected. Thanks to sergeyol for the report, which was the first test on a real Mac. (#19)
- **macOS plugin:** the wrappers are now built with Go 1.24. Go 1.21 binaries lack a load command that the newest macOS insists on, so they would not have started there. Duplicate-instance detection works on macOS too, since it used to read `/proc`, which macOS doesn't have. (#19)
- A hover on a table from a symbol package no longer logs `Action properties error: Invalid file URI`. The hover itself was always fine. (#19)

### Changed
- **Bundles al-sem 3.1.0 plus 87 commits** ([`128648c`](https://github.com/SShadowS/al-sem/commit/128648c870efdf7237b0f24ae89da4bfcab842f1)). For editor users: two requests right after an edit can no longer hang al-sem while it rebuilds, an app that declares the same object twice is now refused by al-sem and labelled as such in the editor, and calls to platform methods resolve by what the compiler bound instead of by name.

## [1.19.1] - 2026-12-02

### Fixed
- **License files now ship with every package.** The project is MIT (the repo README wrongly said GPL-3.0). The bundled al-sem binary is GPL-3.0, and the extension, the Claude Code plugins and the release zips now include `LICENSE`, `THIRD-PARTY-NOTICES.md` and al-sem's license text, `LICENSE-al-sem`. No code changes: same wrapper and same al-sem v3.1.0 as 1.19.0.

## [1.19.0] - 2026-12-02

### Added
- **macOS plugin for Claude Code** (`al-language-server-go-darwin`), for Apple Silicon and Intel Macs. Not tested on a real Mac yet, so reports are welcome in #19. The VS Code extension still ships for Windows x64 and Linux x64 only.

### Fixed
- **Windows on ARM (Claude Code plugin):** the AL Language Server died with "You must install .NET" when the installed .NET was ARM64. Microsoft's AL launcher is x64-only and can't use an ARM64 runtime, so the wrapper now starts the server through `dotnet` when the CPU types differ. (#14)

### Changed
- **Bundles [al-sem v3.1.0](https://github.com/SShadowS/al-sem/releases/tag/v3.1.0)**, up from v1.7.1. If you keep an al-sem baseline file or upload its SARIF, re-baseline once: every finding fingerprint changed (the al-sem notes have the steps). The VS Code extension and the Claude Code plugins now ship the same al-sem build; before, the extension took al-sem's latest release and could differ.

## [1.18.11] - 2026-10-14

### Changed
- **Bundles al-sem v1.7.1.** Code navigation, call hierarchy and diagnostics are unchanged from 1.18.10. The Claude Code plugins also carry the signed `alsem` command-line tool, whose `digest` and `query` now load the workspace's dependencies by default (`--single-app` turns that off).

## [1.18.10] - 2026-10-13

### Changed
- **The Claude Code plugin now needs Claude Code 2.1.288 or later.** It sets `requestTimeout` to 120 seconds, so a slow first request on a large project is no longer cut off at Claude Code's 60-second default. A cold find-references on the 8,000-file Base Application takes about 65 seconds. Older Claude Code versions don't know the field and refuse to load the plugin; run `claude update`.
- **The wrapper waits up to 115 seconds for the AL Language Server instead of 30.** Cold hover and find-references on large projects used to fail with "timeout waiting for response" while the server was still loading.

### Fixed
- **Workspace symbol search for names with a slash, such as `G/L Account`, searches for the whole name.** A leftover file-path workaround cut the query to `L Account`, which returned unrelated symbols like `Paypal Account Proxy`.

## [1.18.9] - 2026-10-13

### Changed
- **Bundles al-sem v1.6.0.** The bundled al-call-hierarchy now builds against tree-sitter-al `8682cb5f`. More `#if` layouts parse: a property value made of several `#if` groups, `#if` inside an `implements` list, a key's field list, a variable name list, and an event subscriber's attribute arguments. The names, fields and event subscriptions inside them are now found instead of dropped.
- **Lower memory for the bundled al-call-hierarchy.** The server stores only the call graph facts it reads, and links to dependency events are shared by every workspace root instead of kept once per root.

### Fixed
- **A call no longer resolves to a trigger with the same name.** Call hierarchy and references could point a call to procedure `X` at a trigger also named `X`.

## [1.18.8] - 2026-10-05

### Changed
- **Bundles al-sem v1.4.0.** The bundled al-call-hierarchy now builds against the current tree-sitter-al grammar. Several `#if` / `#else` layouts found in Business Central 29 code used to parse as errors, or were parsed and then partly dropped. They now parse, and the calls, global variables, table fields, keys and `case ... else` branches inside them are found.

### Fixed
- **A `.al` file that is not valid UTF-8 (for example saved as Windows-1252) no longer breaks the project.** Every part of the server now reads source files the same way: a leading byte-order mark is dropped and invalid bytes are replaced. In a file that starts with a byte-order mark, positions on the first line now match what the editor shows.
- **The server and the analysis now see the same files.** A `.AL` extension in any case counts, `.alpackages`, `.snapshots` and `node_modules` are skipped in any case, and linked folders and files are followed.
- **A full temp drive no longer silently drops a dependency.** When the temporary copy of a dependency's symbols cannot be written, the symbols are now read in memory instead, so calls into that dependency keep resolving.
- **A property whose whole value sits in `#if`** (for example `TableNo = #if X Customer; #else Vendor; #endif`) no longer becomes a table with a made-up name.

## [1.18.7] - 2026-10-04

### Changed
- **Bundles al-sem v1.3.5: much lower idle memory for the bundled al-call-hierarchy.** Each workspace project's background updater no longer keeps a large lookup table over every dependency routine, and the server no longer stores event links that have no subscriber (nothing used them). Measured on a 7-project workspace with BC 28.4 symbols (default `embedded` mode), with every project's updater idle: from about 764 MB to about 311 MB. Per project, the idle updater went from about 57 MB to about 5 MB. Results are unchanged.

## [1.18.6] - 2026-10-04

### Changed
- **Bundles al-sem v1.3.4: much lower start-up memory for the bundled al-call-hierarchy.** Each dependency file is now summarized right after it is parsed and its syntax tree dropped, instead of every dependency's tree staying in memory until the first workspace finished loading. Measured on a 7-project workspace with BC 28.4 symbols (default `embedded` mode): the first project's build peak fell from about 1,120 MB to about 320 MB. Memory kept after start-up is unchanged.

## [1.18.5] - 2026-10-04

### Changed
- **Bundles al-sem v1.3.3.** With the default `embedded` dependency source, workspace roots that share a dependency set now share the parsed dependencies too (7 roots: about 2.9 GB to 1.3 GB, and faster). Large dependency files are read with less memory at once.
- **`alsem` is now built and signed by CI** together with al-call-hierarchy.

### Fixed
- **A rare hang in `alsem analyze`** when the transaction-integrity detectors (d47, d49, d51) ran together with other detectors.

## [1.18.4] - 2026-10-03

### Added
- **`AL_SEM_DEPENDENCY_SOURCE=symbols` (or `--dependency-source symbols`) for the bundled al-call-hierarchy.** It indexes each dependency from its symbols only. Calls from your code into Base Application and other dependencies still resolve, but the dependencies' own internals are not indexed. Use it where memory is tight. The default (`embedded`) is unchanged.

### Changed
- **Workspaces with several AL projects use much less memory.** The bundled engine (al-sem v1.3.2) now loads each dependency once and shares it between all workspace roots that use the same `.alpackages`. Before, every root kept its own copy. Measured on a 7-project workspace with the BC 28.4 Microsoft packages and `symbols`: about 1.2 GB peak before, about 0.5 GB after. Reading Microsoft's 58 MB Base Application symbol file also no longer takes about 1 GB of temporary memory.
- `alsem` (Windows and Linux) rebuilt from al-sem v1.3.2.

## [1.18.3] - 2026-10-03

### Fixed
- **Base Application, System Application and other Microsoft apps from BC 28 are no longer missing.** Microsoft ships them as Ready-to-Run packages, which nest the real app inside a second `.app`. The bundled engine (al-sem v1.3.1) read only the outer package, logged `NavxManifest.xml not found in app package`, and skipped the app, so call hierarchy, code lens and `alsem` could not see into it. On a BC 28.4 test workspace the engine went from 290 to 111,635 dependency definitions. Applies to `al-call-hierarchy` and to `alsem` on both Windows and Linux.
- **Find references now includes callers in other workspace projects.** Before answering, the wrapper loads the workspace projects that depend on the file's project (the top-level ones, once per session), then switches back.

## [1.18.2] - 2026-10-03

### Fixed
- **Each project now waits for its dependencies to load the first time it is activated.** Before, only the session's first project waited, so the first request in any other project could run before its dependencies were loaded.
- **Workspace symbol search works before any project is active.** It now activates the AL project found at startup when no project is active yet.

## [1.18.1] - 2026-10-03

### Fixed
- **`alsem` now runs on Windows Server Core** (for example Business Central containers). The Windows plugin's `alsem.exe` was a 1.14.0-era build that needed `VCRUNTIME140.dll` from the VC++ redistributable, so it failed at startup there. It is now al-sem v1.3.0, with the C runtime built in, and signed.

## [1.18.0] - 2026-10-03

### Fixed
- **Call hierarchy and code lens now work on Windows Server Core** (for example Business Central containers). The bundled al-call-hierarchy (al-sem v1.3.0) now has the C runtime built in. Before, it needed `VCRUNTIME140.dll` from the VC++ redistributable, which Server Core does not ship, so it exited at startup and the wrapper reported `write |1: The pipe is being closed`.
- **Editing a file in a project that isn't the active one now publishes its diagnostics.** The AL Language Server only reports diagnostics for the active project, and the wrapper switched projects only on definition, hover, document symbols and references. It now also switches on `didOpen` and `didChange`. If the project is already active, nothing changes.
- A client-sent `al/setActiveWorkspace` now also updates the wrapper's record of the active project, so a later request no longer skips a project switch it needs.

## [1.17.0] - 2026-09-23

### Added
- **`AL_LSP_SOURCE_ROOTS`: resolve dependencies from source.** Set it to one or more folders (path list) that hold the source of other apps, for example the companion repos next to the app under review. The wrapper scans them once at startup. Any dependency one of them satisfies (same app id, same or higher version) is loaded from source, the way VS Code handles project references in a multi-root workspace. Hover, go to definition and find references then work across apps without `.alpackages`, and definitions land in the real source files. A source project also takes precedence over a `.app` of the same app, so a PR's source isn't shadowed by an older package. Symlinked folders, `.alpackages` and apps with non-numeric versions (e.g. Microsoft's `$(...)` placeholders) are skipped. Every referenced project gets compiled, so memory grows with the number of apps pulled in. Unset means no change.

### Fixed
- **Compiler errors could disappear behind code-quality hints on Windows.** The bundled al-sem engine reports a file's diagnostics under a differently-cased path than the AL Language Server, so the two sets never merged, and whichever arrived last replaced the other. They now merge, and each file's diagnostics come under one URI.
- **The wrapper log went missing on Linux and macOS when `TMPDIR` was set.** The log was always written to `/tmp`, while the lock file followed `TMPDIR`. Both now use the OS temp directory.
- **The first workspace symbol search of a session no longer times out on large setups.** It builds the AL Language Server's symbol index first, which took 24-45 s with the Base Application symbols and several source projects loaded. The wrapper gave up after 30 s. It now waits up to 120 s, and later searches still answer in milliseconds. Building the index adds about 1 GB to the AL Language Server's memory, the first time you search.
- `app.json` files with a UTF-8 byte order mark are now read correctly.

### Changed
- No engine change: bundles [al-sem v1.2.0](https://github.com/SShadowS/al-sem/releases/tag/v1.2.0), same as 1.16.0.

## [1.16.0] - 2026-09-23

### Added
- **`AL_LSP_PACKAGE_CACHE`: point the wrapper at extra symbol package folders.** For setups that have the AL source but no `.alpackages` next to the project, such as CI or review containers with a shared symbol cache. The value is a path list (`:` on Linux, `;` on Windows). Those folders are searched after the project's own and ancestor `.alpackages`. Without symbols, nothing from other apps resolves: no Base Application tables, no system tables, and workspace symbol search can hang on the missing dependencies. Folders that don't exist are skipped. If the variable isn't set, nothing changes.

### Changed
- No engine change: this release bundles [al-sem v1.2.0](https://github.com/SShadowS/al-sem/releases/tag/v1.2.0), the same as 1.15.0.

## [1.15.0] - 2026-09-10

### Fixed
- **AL 18 support, now that AL 18 is the stable channel.** The AL extension went framework-dependent in 18.x: the package ships portable .NET code plus a Windows-only launcher, and **no Linux or macOS binary at all**. That broke the wrapper two ways -- on Linux and macOS there was nothing to start, and on Windows the launcher only runs when .NET 10 is installed machine-wide, so a machine could run the AL extension happily (it quietly fetches its own private copy of .NET that only VS Code can see) while the wrapper failed with "You must install .NET to run this application."

  The wrapper now runs the AL Language Server through `dotnet` when it cannot use the native launcher, finding a runtime either machine-wide or among the ones VS Code's .NET Install Tool has already downloaded -- the same runtime the AL extension itself uses. Verified end to end on Linux against stable AL 18, where the package contains no Linux binary whatsoever. The same applies to the bundled `almcp` behind `bclsp_symbolRelations` and `bclsp_inspectPage`.

  If nothing suitable exists, the error now names the runtime to install instead of failing obscurely.

  **Setups that already work are untouched.** The native launcher is still preferred whenever it exists and can actually run, so AL 17.x and any Windows machine with .NET 10 installed behave exactly as before.

  This supersedes the note in 1.13.0 that "the current stable 17.x is unaffected" -- true when written, but AL 18 has since become the stable release.

- **The newest installed AL extension is no longer chosen blindly.** Selection went by version number alone, so with AL 18 installed next to a working 17.x the wrapper picked 18.x and failed at startup while a perfectly good extension sat beside it. It now picks the newest extension it can actually launch.

### Changed
- No engine change: this release bundles [al-sem v1.2.0](https://github.com/SShadowS/al-sem/releases/tag/v1.2.0), the same as 1.14.0.

## [1.14.0] - 2026-09-03

### Fixed
- **Huge memory use in multi-root workspaces** -- a 33-root workspace drove the bundled `al-call-hierarchy` engine to a **17 GB peak / 4.7 GB resident with nothing opened**. Every configured root was analysed in full the moment the workspace loaded, and each root independently retains its whole dependency closure (Base Application and friends) with no sharing between roots, so 33 near-identical copies of the same data were held at once. Roots are now analysed on first use and cached, so you pay for the roots you actually work in. Measured with 8 roots and nothing opened: **3643 MB to 26 MB**, and the burst of unsolicited diagnostics on startup is gone entirely. Delivered by [al-sem v1.2.0](https://github.com/SShadowS/al-sem/releases/tag/v1.2.0).
- **Code-quality diagnostics are no longer computed when they are switched off.** `alLspForAgents.enableCodeQualityDiagnostics` is off by default, and the extension already discarded those diagnostics on arrival -- but the engine still produced them, which meant a full analysis of every workspace root you opened, for output nothing consumed. The extension now tells the engine to skip the work.

### Changed
- Wrapper logs are far more useful and much smaller. Repeated notification forwarding is aggregated instead of one line each (in the report that prompted this, 1848 of 2081 log lines were a single repeated message), the al-sem child's memory is now recorded at each snapshot build and at shutdown, and a one-line session header records pid, platform, launcher and flags. Logs live in `%TEMP%` as `al-lsp-wrapper-go-<pid>.log`.

## [1.13.1] - 2026-08-24

### Changed
- **Documentation only; no code changes.** Corrects the 1.13.0 entry below, which described recent AL extension builds as "platform-specific VSIXes". Verified against the published packages: the AL extension is still a single universal VSIX (the marketplace has no per-platform package for it). What 18.0.2668733 actually changed is that it became framework-dependent -- portable IL plus a Windows-only apphost, with the per-platform native binaries removed. The corrected entry also records that this leaves no binary for the wrapper to launch on Linux or macOS, which the original text did not mention.

## [1.13.0] - 2026-08-24

### Fixed
- **Wrapper crash with AL extension 18.0.2668733 (prerelease)** -- that build moved `Microsoft.Dynamics.Nav.EditorServices.Host` and `almcp` out of the per-platform `bin/win32`/`bin/linux` subfolders into a flat `bin/`. The wrapper only looked in the old location, so it failed to spawn the AL Language Server, crashed on startup, and VS Code disabled it after 5 restarts. The wrapper now probes the flat layout first and falls back to the legacy one. On Windows that restores startup; see Known limitations below for Linux/macOS and for the .NET 10 requirement. The current stable AL extension (17.0.2273547) still uses the old layout and was never affected.

### Known limitations
- **AL extension 18.0.2668733 (prerelease) needs a machine-wide .NET 10 runtime on Windows, and is not yet supported on Linux/macOS.** That build is framework-dependent: it ships portable IL (`Host.dll`, `almcp.dll`) plus a Windows-only apphost, and no Linux or macOS native binaries at all. On Windows the apphost starts only when .NET 10 (both `Microsoft.NETCore.App` and `Microsoft.AspNetCore.App`) is installed machine-wide -- the runtime the official AL extension acquires for itself is private to VS Code and invisible to the wrapper -- and otherwise exits with "You must install .NET to run this application." On Linux and macOS there is no binary for the wrapper to launch at all. Launching via `dotnet <dll>`, which addresses both, is in progress. Older AL extensions, including the current stable 17.x, are unaffected.

### Changed
- Bundled al-call-hierarchy engine updated to [al-sem v1.1.1](https://github.com/SShadowS/al-sem/releases/tag/v1.1.1), built on the tree-sitter-al v4.0.1 grammar (a breaking parse-tree release upstream, absorbed with no change to the analysis surface).
- All Windows binaries shipped from the repo are now Authenticode-signed via Azure Trusted Signing.

### Added
- The `alsem` analysis CLI ships alongside the language server in the Claude Code plugin dirs, so agent containers can call `alsem analyze` directly.

## [1.12.2] - 2026-06-27

### Fixed
- **Enriched hover and code-quality diagnostics restored on the v3 AL grammar.** The bundled al-call-hierarchy binary is updated to [v0.9.3](https://github.com/SShadowS/al-call-hierarchy/releases/tag/v0.9.3), which completes the port to tree-sitter-al v3. v1.12.1 shipped a binary that had been built against the v3 grammar without the matching source changes, so field/action property extraction (enriched hover) returned nothing and several code-quality detectors silently stopped finding candidates. v0.9.3 fixes the full set: every grammar-dependent traversal now descends the v3 wrapper nodes (`statement_block`/`declaration_body`/...), and its release pipeline now runs the whole test suite as a gate so this class of mismatch can't ship again.

## [1.12.1] - 2026-06-26

### Fixed
- **EventSubscribers and other framework-invoked procedures no longer flagged `unused-procedure`** ([#20](https://github.com/SShadowS/al-lsp-for-agents/issues/20)) -- procedures with `[EventSubscriber]`, `[Test]`, test handler attributes (`[ConfirmHandler]`, `[MessageHandler]`, `[PageHandler]`, ...), and public event publishers (`[IntegrationEvent]`/`[BusinessEvent]`) are invoked by a framework or a downstream app rather than by a direct call, so the code-quality `unused-procedure` warning no longer fires on them. `[InternalEvent]` publishers are still flagged when orphaned, since they can only be subscribed within the same app -- an unused one is genuine dead code. Delivered by [al-call-hierarchy v0.9.0](https://github.com/SShadowS/al-call-hierarchy/releases/tag/v0.9.0).
- **Diagnostics no longer disappear after running `prepareCallHierarchy`** -- the wrapper fronts two backends (the Microsoft AL Language Server and the al-call-hierarchy server) over one client connection. Because LSP `publishDiagnostics` replaces all diagnostics for a file, the two backends were overwriting each other: al-call-hierarchy's code-quality warnings vanished as soon as the AL LS republished a file (which `prepareCallHierarchy` triggers), leaving only the compiler diagnostics. The wrapper now merges diagnostics per file across both backends so neither can erase the other's.

## [1.12.0] - 2026-06-16

### Added
- **`bclsp_symbolRelations` tool** -- finds how an AL object relates to others. Returns outgoing relations (SourceTable, TableRelation, Implements, Extends, ExtensionOf) and incoming relations (ExtendedBy, ImplementedBy, UsedAsSourceTable) for a symbol. Takes a required `symbolName` plus `symbolKind` (Table/Page/Codeunit/Interface/Enum) and optional filters (`relationTypes`, `direction`, `scope`, `limit`). Exposed as the custom LSP method `al/symbolRelations` for non-VS-Code clients.
- **`bclsp_inspectPage` tool** -- returns a Business Central page's control tree (areas/groups/fields/parts) or action tree. Takes a required `pageName` plus `content` (`Controls` default or `Actions`). Resolves pages defined in dependencies (e.g. "Customer Card"). Exposed as the custom LSP method `al/inspectPage`.
- **Microsoft `almcp` MCP backend** -- both new tools are backed by Microsoft's `almcp` MCP server, spawned and owned by the wrapper. Backend discovery prefers the nuget `al` dotnet global tool (`~/.dotnet/tools`, 15 tools including `al_inspectpage`) and falls back to the AL VS Code extension's bundled `almcp` (12 tools, no `al_inspectpage`). `bclsp_inspectPage` requires the nuget `al` tool; when only the bundled `almcp` is present the wrapper returns an actionable error pointing to `dotnet tool install --global microsoft.dynamics.businesscentral.development.tools --prerelease`.
- **EditorServices fallback for symbol relations** -- `al/symbolRelations` tries the MCP tool first, but Microsoft's `al_symbolrelations` MCP tool is currently broken by an upstream DI bug (`SymbolRelationsService` not registered), so the wrapper automatically falls back to the inner AL Language Server's native `al/symbolRelations` method, which works. Once Microsoft fixes the MCP tool the wrapper will prefer it automatically. Drafted upstream bug report in `docs/ms-almcp-symbolrelations-di-bug.md`.

## [1.11.4] - 2026-06-04

### Fixed
- **`workspaceSymbol` empty-results race on the first search of a session** -- the AL Language Server builds its workspace symbol index asynchronously after `initialize`, so the first `al/symbolSearch` could land before the index was warm and return `[]` even when the symbol existed (an agent would then wrongly conclude the symbol does not exist). The wrapper now retries an empty result with bounded backoff (~1.6s total) while no search has yet succeeded this session; once any search returns results, `0` is treated as a genuine miss with no further retries.

### Changed
- The upstream Claude Code bug where `workspaceSymbol` sent an empty query ([anthropics/claude-code#17149](https://github.com/anthropics/claude-code/issues/17149)) is fixed in Claude Code 2.1.x. The wrapper's empty-query handling (returns `[]` plus a one-time warning instead of erroring) is kept as a fallback for older Claude Code versions and non-Claude LSP clients, and its warning text was reworded to reflect the fix. Documentation across the repo updated to mark the bug resolved.

## [1.11.3] - 2026-05-26

### Fixed
- **Malformed Windows extended-path file URIs from MS AL Language Server crash Claude Code** -- the MS AL LSP (.NET) sometimes emits hybrid file URIs like `file://%3F\C:\Users\...\foo.al` when it canonicalizes a path through Windows' `\\?\` extended-length form. Bun/Node's `pathToFileURL` rejects these (the percent-encoded `?` is not a valid URL component) and crashes the Claude Code CLI. The wrapper now sanitizes every outbound message: a field-agnostic JSON walker rewrites `file://%3F\...` and bare `\\?\...` to standard `file:///C:/...` form (drive and UNC variants), including URI keys in `WorkspaceEdit.changes`. Inbound traffic to the AL LSP is left untouched so the server's URI-keyed file tracking stays consistent. A byte-scan fast path skips healthy payloads. Telemetry: first occurrence logs WARN with a sample, every 100th logs DEBUG, session total logged at exit.

## [1.11.2] - 2026-05-13

### Fixed
- **`al-preview:/` URI passthrough when the URI's "app" segment doesn't match a `.app` filename** -- in some workspaces (notably when the project doesn't declare an explicit `Base Application` dependency in `app.json`), MS AL LSP encodes the requesting **workspace name** as the al-preview URI's "app" segment (e.g. `al-preview:/allang/test-al-project/Codeunit/1535/Approvals Mgmt..dal` for a Base Application symbol). The wrapper's filename-based candidate matcher couldn't find a `.app` containing `_test-al-project_` and silently passed the URI through, leaving the v1.11.1 rewrite unable to fire. The wrapper now adds a content-scan fallback that scans every `.app` in `packageCachePaths` for one containing the requested source file, regardless of whether the archive's filename matches the URI's app segment.
- **MS source-filename convention mismatch** -- Microsoft strips trailing dots and spaces when generating `.al` filenames inside `.app` archives. Object name `"Approvals Mgmt."` becomes `ApprovalsMgmt.Codeunit.al` in `src/OtherCapabilities/Approvals/`. The wrapper's strict-name candidates produced `Approvals Mgmt..Codeunit.al` (literal) and never matched. Added a canonical alphanumeric matcher (case-insensitive, punctuation-stripped) as a fallback so trivially-differently-punctuated names match.
- **Unit tests no longer pollute the production preview-cache directory** -- the previous `newPreviewCache(workspaceRoot)` constructor derived `os.UserCacheDir()` as the cache base, so tests using `t.TempDir()` as workspace still wrote into the user's real preview-cache. Refactored to `newPreviewCache(workspaceRoot, cacheRoot)` with explicit cache root; production helper `newPreviewCacheForWorkspace` retains the original behavior for the wrapper. Tests now use `t.TempDir()` for both.

### Added
- New `test-al-project/agent-flows/` end-to-end test harness driven by the Claude Agent SDK. Runs a real Claude Code agent against a fixture AL project and asserts on tool-call patterns (LSP tool used, no fallback thrashing, `documentSymbol` returned IntegrationEvent symbols, final answer enumerates BC events). Catches LSP-tool-surface integration bugs that unit tests can't reach. Documented under `test-al-project/agent-flows/README.md`. Nightly-cron oriented, not every PR.

## [1.11.1] - 2026-05-12

### Fixed
- **`al-preview:/` URIs rejected by Claude Code's LSP tool surface** -- Claude Code performs a filesystem existence check on `filePath` before forwarding LSP requests, so any tool call against an `al-preview:/...dal` URI returned by `goToDefinition` failed with "File does not exist" before the wrapper saw it (the v1.10.1 Phase A fallback in `DocumentSymbolHandler` was unreachable in real Claude Code usage). The wrapper now materializes the `.al` source on demand from the dependency `.app` archive into a per-workspace cache under `<UserCacheDir>/al-lsp-for-agents/preview-cache/`, rewrites `goToDefinition` responses to point at the materialized file, and translates subsequent `documentSymbol`/`hover`/`goToDefinition` requests on cache paths back to the original virtual URI before forwarding to the AL LSP. Cache lives outside the workspace so the AL LSP's project scanner doesn't pick it up as duplicate object declarations (avoids the same family of bugs as #17).

## [1.11.0] - 2026-05-11

### Fixed
- **AL Language Server silent hang on `al/symbolSearch`** -- when transitive dependency `.app` files (e.g. Microsoft Base Application required by Continia Core) were not in the project's own `.alpackages`, MS AL LSP threw an unhandled `NullReferenceException` in `SymbolSearchService.SymbolDescriptor.Create` and never sent a JSON-RPC response. The wrapper now walks ancestor directories for additional `.alpackages` folders and adds them to `packageCachePaths` so transitive deps stay resolvable. Stops at `.git` boundary or filesystem root. Captured stack trace + Microsoft issue draft in `docs/al-lsp-bugs/silent-symbolsearch-crash.md`.
- **Empty `workspace/symbol` queries no longer return an error** -- Claude Code's LSP tool surface has no `query` parameter on `workspaceSymbol`, so agents previously retry-looped on the `-32602` error. Returns `[]` instead, and fires a one-shot `window/showMessage` warning so the user sees the upstream Claude Code limitation.

### Added
- **`documentSymbol` event-publisher overlay (local files)** -- procedures decorated with `[IntegrationEvent]`, `[BusinessEvent]`, or `[InternalEvent]` are tagged `SymbolKind.Event` (24) with the attribute name prepended to their detail string. Makes event publishers immediately distinguishable from regular procedures in agent symbol enumeration.
- **`documentSymbol` synthesis for dependency objects** -- when MS AL LSP returns empty for `al-preview:/` virtual URIs (a known limitation), the wrapper synthesizes a complete `DocumentSymbol[]` from the `.app` archive's `SymbolReference.json` data. Includes full method signatures, parameter types, and event-publisher tagging. Tested against Base Application's `Approvals Mgmt.` codeunit (258 methods, 137 IntegrationEvents).
- **Hover enrichment on event-name literals** -- hovering on `'OnAfterPostApprovalEntries'` inside an `[EventSubscriber(...)]` attribute returns the publisher's full signature, attribute kind, and source app metadata, all in a single hover call. Multi-line attributes (one-argument-per-line formatting) and embedded comments are supported.

### Changed
- Updated al-call-hierarchy to v0.8.0 (ancestor `.alpackages` walk, event-aware indexing, new RPCs for the wrapper's hover/documentSymbol enrichment paths).

## [1.10.2] - 2026-04-30

### Fixed
- **Misleading "Another instance is already running" warning** -- the duplicate-instance detector now identifies which two clients spawned conflicting wrappers (VS Code extension, Claude Code plugin, or unidentified) and gives concrete steps to disable each. PID-reuse false positives are eliminated by verifying the live process is actually `al-lsp-wrapper`. Lock file format upgraded to JSON with backwards-compatible reads of legacy raw-PID files. (#18)

### Added
- **`alLspForAgents.verboseDiagnosticLogging` setting** -- when enabled, the middleware dumps every diagnostic (source, code, severity, line, message) to the output channel for investigating issues #15/#17.

### Changed
- Updated al-call-hierarchy to v0.6.0 (V2 grammar follow-up: expanded LSP surface, parser refinements).
- Build uses `-trimpath` for reproducible binaries.

## [1.10.1] - 2026-04-08

### Fixed
- **Virtual URI handling for dependency apps** -- LSP operations (definition, hover, documentSymbol, references) now work on files from dependency .app packages that use `al-preview:` URIs, instead of failing with "File does not exist".

## [1.10.0] - 2026-04-07

### Added
- **Auto-download AL Language extension** -- the wrapper can now automatically download and manage the Microsoft AL Language extension from the VS Code Marketplace, enabling use in environments without VS Code (Sublime Text, standalone). Controlled via `--auto-download-al-extension` flag.
- **Release channel selection** -- choose between release and prerelease versions of the AL extension with `--al-extension-channel release|prerelease`.
- **Background update checks** -- when auto-download is enabled, the wrapper checks for extension updates once per day in the background. Use `--force-update-al-extension` to update immediately.

## [1.9.9] - 2026-03-28

### Fixed
- **Extension conflict with AL Test Runner** -- added `--vscode` flag that disables `textDocumentSync` in server capabilities, preventing other extensions from flooding the wrapper's AL LSP with document events. (#17)
- **Duplicate didOpen notifications** -- the wrapper now tracks files opened via VS Code's LanguageClient in `openedFiles`, so `EnsureFileOpened` no longer sends a second `didOpen` for files already synced.

### Changed
- Updated al-call-hierarchy to v0.5.0.

## [1.9.8] - 2026-03-22

### Added
- **`symbolName` parameter** for position-based tools (`bclsp_goToDefinition`, `bclsp_hover`, `bclsp_findReferences`) -- when provided alongside a position, the wrapper verifies the symbol at that position matches the expected name, reducing false results from stale line numbers.

## [1.9.7] - 2026-03-22

### Fixed
- **Reverted document sync suppression** -- suppressing `didOpen`/`didClose` via middleware caused the LanguageClient to shut down the server 300ms after initialization. Reverted to allowing document sync through. (#16)

## [1.9.3-1.9.6] - 2026-03-21

### Fixed
- **Duplicate "Object Already Declared" diagnostics** -- multiple fixes to prevent false compiler errors when running alongside the MS AL extension in VS Code. (#15)
  - Filter compiler diagnostics in the VS Code middleware (only show `al-call-hierarchy` diagnostics).
  - Disable `backgroundCodeAnalysis` in the wrapper to prevent unnecessary compilation.
  - Detect duplicate wrapper instances on the same workspace and warn the user.
  - Remove `semanticTokensProvider` from capabilities (caused crashes in the AL LSP).
  - Remove `executeCommandProvider` to avoid command registration conflicts.

## [1.9.2] - 2026-03-21

### Fixed
- **Multi-root workspace crash** — the wrapper crashed with `cannot unmarshal string into Go struct field Message.error of type wrapper.RPCError` when the AL Language Server returned a plain string error instead of a JSON-RPC error object. The custom `UnmarshalJSON` now handles both formats. (#13)
- **Workspace folder state not updated on add/remove** — `al/didChangeWorkspaceFolders` forwarded the notification but never updated the wrapper's internal folder list, causing stale state.
- **app.json search only checked first workspace folder** — `handleInitialize` now searches all workspace folders for an AL project, not just the `rootUri`.
- **Hardcoded folder index in workspace activation** — `al/setActiveWorkspace` now sends the correct folder index instead of always `0`.
- **Format mismatch for al-call-hierarchy notifications** — `workspace/didChangeWorkspaceFolders` now wraps params in the standard LSP `{event: ...}` format when forwarding to al-call-hierarchy.

## [1.9.1] - 2026-03-16

### Changed
- **Code quality diagnostics are now opt-in** — disabled by default in the VS Code editor. Enable via `alLspForAgents.enableCodeQualityDiagnostics` setting. The `bclsp_codeQualityDiagnostics` tool and Claude Code diagnostics are unaffected.

### Added
- New VS Code setting: `alLspForAgents.enableCodeQualityDiagnostics` (default: `false`).

## [1.9.0] - 2026-03-16

### Added
- **Multi-root workspace support** — all AL project folders in a multi-root workspace now receive proper LSP support, not just the first one. The extension automatically switches the active workspace when tool requests target files in different folders.
- Go wrapper forwards `workspaceFolders` to both the AL Language Server and al-call-hierarchy during initialization.
- Workspace folder add/remove events forwarded via `al/didChangeWorkspaceFolders`.

## [1.8.2] - 2026-03-16

### Removed
- Removed `bclsp_workspaceSymbols` and `bclsp_symbolSearch` from the VS Code extension — redundant with the MS AL extension's `al_symbolsearch` tool which is always available in VS Code and has more filters. The Go wrapper still handles `workspace/symbol` for Claude Code users.

## [1.8.1] - 2026-03-16

### Fixed
- **workspace/symbol query filtering** — the Go wrapper was sending `{"filter": "..."}` but the AL Language Server expects `{"query": "..."}`. Queries now return filtered results instead of the first 200 unfiltered symbols.

### Added
- `bclsp_symbolSearch` tool exposing the full `al/symbolSearch` capabilities including member-level search via `filters.memberKinds`, `filters.objectName`, and `filters.kinds`.

## [1.8.0] - 2026-03-16

### Added
- `bclsp_documentSymbols` — get the hierarchical symbol tree for an AL file (objects, procedures, fields, actions).
- `bclsp_workspaceSymbols` — search for symbols across the workspace by name.
- `bclsp_renameSymbol` — rename a symbol at a position, applying changes across all files.

### Changed
- Updated esbuild to 0.27.4, @types/node to 25.5.0.

## [1.7.0] - 2026-03-16

### Changed
- **Renamed all tool prefixes from `al_` to `bclsp_`** to avoid collision with Microsoft's AL Language Extension tools which also use `al_*`. The `bclsp_` prefix ("BC LSP") uniquely identifies these tools without reading descriptions.
- Updated al-call-hierarchy to v0.4.3 (fixes URI percent-decoding on Windows).

### Breaking
- All tool names changed: `al_goToDefinition` → `bclsp_goToDefinition`, etc. Update any instruction files or prompt configurations that reference the old names.

## [1.6.2] - 2026-03-14

### Fixed
- Updated al-call-hierarchy with fix for case-sensitive path lookup on Windows.

## [1.6.1] - 2026-03-11

### Fixed
- Fixed EMFILE (too many open files) exhaustion by disabling redundant file watcher that conflicted with the LanguageClient's built-in file watching.

## [1.6.0] - 2026-03-11

### Added
- Code quality diagnostics: unused procedures, high cyclomatic complexity, too many parameters, high fan-in, long methods.
- Code lens showing reference counts per procedure.
- Configurable diagnostic thresholds via global (`~/.al-call-hierarchy/config.json`) and per-workspace (`.al-call-hierarchy.json`) configuration.

## [1.5.2] - 2026-03-10

### Added
- Enriched hover with XML doc comments, field properties, and action properties extracted via tree-sitter.
- Configurable diagnostic thresholds with per-category enable/disable flags.

## [1.5.0] - 2026-03-10

### Added
- Initial VS Code Marketplace release.
- Language Model Tools for GitHub Copilot agent mode: `al_goToDefinition`, `al_hover`, `al_findReferences`, `al_prepareCallHierarchy`, `al_incomingCalls`, `al_outgoingCalls`, `al_codeLens`, `al_codeQualityDiagnostics`.
- Go wrapper combining Microsoft AL Language Server with al-call-hierarchy.
- Bundled binaries for Windows and Linux — no additional installation needed.
