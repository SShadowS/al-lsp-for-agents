# AL LSP for Agents

AL Language Server wrappers for AI-powered Business Central development. Works with Claude Code, OpenCode, and VS Code (GitHub Copilot agent mode).

## Available Wrappers

| Wrapper | Platform | Description |
|---------|----------|-------------|
| `al-language-server-go-windows` | Windows | **Recommended** - Go wrapper with Code Lens & Call Hierarchy |
| `al-language-server-go-linux` | Linux | **Recommended** - Go wrapper with Code Lens & Call Hierarchy |
| `al-language-server-go-darwin` | macOS | **Recommended** - Go wrapper with Code Lens & Call Hierarchy |
| `al-language-server-python` | Cross-platform | *Deprecated* - Basic LSP features only |

> **Migration Note:** If you're using the Python wrapper, switch to the Go wrapper for your platform to get Code Lens (reference counts) and Call Hierarchy features.

## Features

- **Hover** - Type information and documentation
- **Go to Definition** - Jump to symbol definitions (tables, codeunits, enums, procedures)
- **Document Symbols** - List all symbols in a file
- **Find References** - Find all references to a symbol
- **Call Hierarchy** - Find incoming and outgoing calls for procedures
- **Symbol Relations** - How an object relates to others (extends, implements, source table, extended-by)
- **Inspect Page** - A page's control tree or action tree, including dependency pages
- **Multi-project support** - Workspaces with multiple AL apps

## Prerequisites

1. **VS Code** with the [AL Language extension](https://marketplace.visualstudio.com/items?itemName=ms-dynamics-smb.al) installed

The Go wrappers are compiled binaries with no runtime dependencies. The wrapper automatically finds the newest AL extension version in your VS Code extensions folder.

The AL Language Server itself (AL extension 18 and later) needs the .NET 10 runtime including ASP.NET Core. The wrapper uses the one the AL extension already downloaded into VS Code, or a machine-wide install. On macOS and Linux that's the only way it runs, so if VS Code hasn't been opened on an AL project yet, install .NET 10 from https://dotnet.microsoft.com/download/dotnet/10.0.

> **macOS:** the `al-language-server-go-darwin` plugin is new and not yet tested on real hardware. Reports in [#19](https://github.com/SShadowS/al-lsp-for-agents/issues/19) are welcome.

## Installation

### OpenCode

One-command setup:

**Linux:**
```bash
curl -fsSL https://raw.githubusercontent.com/SShadowS/al-lsp-for-agents/main/scripts/setup-opencode.sh | bash
```

**Windows (PowerShell):**
```powershell
irm https://raw.githubusercontent.com/SShadowS/al-lsp-for-agents/main/scripts/setup-opencode.ps1 | iex
```

The script downloads the latest binaries, checks for the AL VS Code extension, and configures `opencode.json`. Run it again to update. Use `SCOPE=project` to write config to the current directory instead of globally.

### Claude Code

> **Requires Claude Code 2.1.288 or later** (`claude --version`, update with `claude update`). The plugin sets `requestTimeout` so a slow first request on a large project (a cold find-references on the Base Application takes about a minute) isn't cut off at Claude Code's 60-second default. Older versions don't know that field and refuse to load the plugin.

#### 1. Enable LSP Tool

```powershell
# PowerShell (current session)
$env:ENABLE_LSP_TOOL = "1"
claude

# PowerShell (permanent)
[Environment]::SetEnvironmentVariable("ENABLE_LSP_TOOL", "1", "User")
```

```bash
# Bash
export ENABLE_LSP_TOOL=1
claude
```

#### 2. Add Marketplace

```
/plugin marketplace add SShadowS/al-lsp-for-agents
```

#### 3. Install Plugin

1. Type `/plugins`
2. Tab to `Marketplaces`
3. Enter `al-lsp-for-agents` marketplace
4. Select the Go wrapper for your platform:
   - Windows: `al-language-server-go-windows`
   - Linux: `al-language-server-go-linux`
   - macOS: `al-language-server-go-darwin`
5. Press "i" to install
6. Restart Claude Code

## LSP Operations

Claude can use these LSP operations on AL files:

| Operation | Status | Description |
|-----------|--------|-------------|
| `goToDefinition` | Working | Go to symbol definition |
| `goToImplementation` | Working | Go to implementation |
| `hover` | Working | Get type/documentation info |
| `documentSymbol` | Working | List symbols in file |
| `findReferences` | Working | Find all references |
| `prepareCallHierarchy` | Working | Get call hierarchy item at position |
| `incomingCalls` | Working | Find callers of a procedure |
| `outgoingCalls` | Working | Find calls made by a procedure |
| `workspaceSymbol` | Working | Pass a `query`; needs Claude Code 2.1.x+ |
| `symbolRelations` | VS Code only | Related symbols (extends/implements/source table/extended-by) |
| `inspectPage` | VS Code only | Page control/action tree (requires nuget al tool) |

`symbolRelations` and `inspectPage` are custom wrapper methods. The VS Code extension exposes them as the `bclsp_symbolRelations` and `bclsp_inspectPage` tools. Claude Code's LSP tool only offers the fixed operations above, so Claude can't call them there.

## Known Issues

### workspaceSymbol (resolved in Claude Code 2.1.x)

Older Claude Code versions hardcoded an empty `query` for `workspaceSymbol`, so it always returned 0 symbols ([anthropics/claude-code#17149](https://github.com/anthropics/claude-code/issues/17149)). Fixed client-side in Claude Code 2.1.x — pass a search term and it works.

On older clients, use `documentSymbol` (per-file symbols) or `Grep` as fallbacks. See [KnownIssues.md](KnownIssues.md) for full details.

## License

[MIT](LICENSE). The bundled al-sem binaries (`al-call-hierarchy` and `alsem`) are GPL-3.0: see [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md) and [LICENSE-al-sem](LICENSE-al-sem). Their source is at [SShadowS/al-sem](https://github.com/SShadowS/al-sem).
