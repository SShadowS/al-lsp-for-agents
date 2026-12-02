# AL LSP for Agents

Code intelligence for AL (Microsoft Dynamics 365 Business Central) that works with **GitHub Copilot agent mode** and **Claude Code**.

This extension gives AI agents the same code navigation tools that developers use — go to definition, find references, call hierarchy, and code quality diagnostics — so they can understand and modify AL code with full semantic awareness.

## Features

### Language Model Tools for Copilot

When using GitHub Copilot in agent mode, these tools become available:

| Tool | Description |
|------|-------------|
| `bclsp_goToDefinition` | Navigate to where a symbol is defined |
| `bclsp_hover` | Get type info, signatures, field lists, and declared properties |
| `bclsp_findReferences` | Find all usages of a symbol across the project |
| `bclsp_prepareCallHierarchy` | Get call hierarchy item at a cursor position |
| `bclsp_incomingCalls` | Find all callers of a procedure |
| `bclsp_outgoingCalls` | Find all procedures called by a procedure |
| `bclsp_codeLens` | Get reference counts and quality metrics for procedures |
| `bclsp_codeQualityDiagnostics` | Unused procedures, high complexity, long methods, etc. |
| `bclsp_documentSymbols` | Get the symbol tree for an AL file |
| `bclsp_renameSymbol` | Rename an AL symbol across all files in the workspace |
| `bclsp_symbolRelations` | Find how an object relates to others (extends, implements, source table, extended by) |
| `bclsp_inspectPage` | Inspect a page's control tree or action tree (incl. dependency pages) |

### Enriched Hover

Hover results are automatically enriched with:

- **XML doc comments** from source code (summaries, parameter descriptions, return values)
- **Field properties** from table definitions (Caption, FieldClass, CalcFormula, TableRelation, Editable, etc.)
- **Action properties** from page definitions (RunObject, ToolTip, Image, ShortcutKey, etc.)

All declared properties are extracted — if a property isn't shown, it genuinely isn't set in the source code.

### Code Quality Diagnostics

Real-time diagnostics powered by [al-sem](https://github.com/SShadowS/al-sem):

- Unused procedures (no callers)
- High cyclomatic complexity
- Too many parameters
- High fan-in (many callers)
- Long methods

> **Note:** Code quality diagnostics are disabled by default in the editor. To enable them, set `alLspForAgents.enableCodeQualityDiagnostics` to `true` in your VS Code settings. The `bclsp_codeQualityDiagnostics` tool always works regardless of this setting.

### Configurable Thresholds

Diagnostic thresholds are configurable at two levels. All values are optional — missing values use sensible defaults.

#### Global Defaults

Set defaults for all your projects in `~/.al-sem/config.json`:

```json
{
  "diagnostics": {
    "complexity": { "warning": 8, "critical": 15 },
    "unusedProcedures": false
  }
}
```

#### Per-Workspace Overrides

Override for a specific project in `{workspace}/.al-sem.json`:

```json
{
  "diagnostics": {
    "complexity": { "enabled": true, "warning": 8, "critical": 15 },
    "parameters": { "enabled": false },
    "lineCount": { "warning": 30, "critical": 80 },
    "fanIn": { "enabled": false },
    "unusedProcedures": false
  }
}
```

Config is merged per field: **built-in defaults → global → workspace**. A workspace config only needs to specify fields it wants to override. Set `"enabled": false` on any category to disable it entirely.

These files were called `~/.al-call-hierarchy/config.json` and `{workspace}/.al-call-hierarchy.json` before the analysis engine was renamed to al-sem. Both old names are still read when the new ones are absent, so existing setups keep working — no migration needed.

### Call Hierarchy

Full incoming and outgoing call analysis for procedures, including cross-file navigation and event subscriber detection.

## Prerequisites

- **VS Code** with the [AL Language extension](https://marketplace.visualstudio.com/items?itemName=ms-dynamics-smb.al) installed
- An AL project with `app.json` and downloaded symbols (`.alpackages`)

The extension bundles all required binaries — no additional installation needed.

## How It Works

The extension starts a Go wrapper that combines:

1. **Microsoft AL Language Server** — compiler-powered definitions, hover, references, and diagnostics
2. **al-call-hierarchy** — tree-sitter-powered call hierarchy, code lens, code quality diagnostics, and property extraction
3. **Microsoft `almcp` MCP server** — backs symbol relations and page inspection. Preferred via the nuget `al` dotnet global tool, with a fallback to the AL extension's bundled `almcp`.

The wrapper merges capabilities from all three and presents a single enriched LSP interface.

> **Note:** `bclsp_inspectPage` requires the nuget `al` build tools (`dotnet tool install --global microsoft.dynamics.businesscentral.development.tools --prerelease`). The extension-bundled `almcp` does not include page inspection.

## Also Available for Claude Code

This project also provides Claude Code plugins for the same AL code intelligence:

```
/plugin marketplace add SShadowS/al-lsp-for-agents
```

See the [GitHub repo](https://github.com/SShadowS/al-lsp-for-agents) for details.

## License

[MIT](https://opensource.org/licenses/MIT). The bundled al-sem binary (`al-call-hierarchy`) is GPL-3.0, with its source at [SShadowS/al-sem](https://github.com/SShadowS/al-sem). The extension includes `THIRD-PARTY-NOTICES.md` and the license text, `LICENSE-al-sem`.
