# Claude skills, MCP server, plugin and connector

**Yes — and it should be a launch artifact.** The same backend serves the web app and an MCP server, so
users can run their job search from Claude (or any MCP client) with their own AI subscription.

## How the pieces fit
```
Claude Desktop / Claude Code / claude.ai      other MCP clients
        │  plugin (skills + commands + MCP config)        │
        ▼                                                  ▼
   OpenCareer MCP server  ── stdio (self-host, local)  /  Streamable HTTP + OAuth (hosted → custom connector)
        │
   OpenCareer Go services (same authz, same data, same grounding validator)
        │
   PostgreSQL + pgvector
```

## 1. MCP server (Go, official `modelcontextprotocol/go-sdk`)
Lives in the monorepo as `cmd/opencareer-mcp`, calling the same service layer as the REST API — no second business-logic path.

| Kind | Name | Notes |
|---|---|---|
| Tool (read) | `get_profile`, `search_evidence`, `list_jobs`, `get_job`, `list_applications`, `get_application` | Read-only, safe to auto-approve |
| Tool (write) | `capture_job`, `add_evidence`, `update_application_status`, `add_note`, `create_task` | Write; client should confirm |
| Tool (AI-assisted) | `analyze_fit`, `draft_tailored_resume`, `draft_cover_letter`, `prepare_interview` | Return **drafts with evidence citations**; grounding validator still runs server-side |
| Resource | `profile://me`, `resume://{id}`, `application://{id}` | Read-only context |
| Prompt | `tailor-for-job`, `weekly-review`, `interview-prep` | Reusable workflows |

When used via Claude, Claude does the generation; the server supplies evidence and validates drafts before saving.
No submission tool. No tool that sends email on the user's behalf without explicit confirmation.

## 2. Claude plugin (`opencareer` plugin)
Repository folder `integrations/claude-plugin/`:
- `.claude-plugin/plugin.json` — manifest
- `.mcp.json` — points at the local or hosted MCP server
- `skills/` — `job-search-coach`, `resume-tailor`, `interview-prep`, `application-tracker`, `weekly-review`
- `commands/` — `/oc-capture`, `/oc-tailor`, `/oc-prep`, `/oc-status`
Distribute first via our own GitHub-hosted marketplace (`/plugin marketplace add <org>/<repo>`), then submit to the official directory.

## 3. Standalone Claude skills
The same `skills/` in Agent Skills format, usable in claude.ai without the server (paste resume / JD into chat).
Lower-friction entry point; upsell to the full app for persistence.

## 4. Connector
Hosted MCP endpoint (Streamable HTTP, OAuth 2.1) → users add it in Claude: Customize → Connectors → Add custom connector.
Directory listing later; it requires a hosted service, privacy policy, security review and support commitments.

## 5. Developer-facing (for contributors)
The repo's own `.claude/` setup (rules, skills, agents) is for building OpenCareer; the plugin above is for using it. Keep them separate.

## Security notes
- MCP auth: stdio = local trust; HTTP = OAuth with per-user tokens, scoped (read vs write).
- Tool descriptions are static; content from jobs/emails is returned as data and labelled untrusted.
- Rate-limit AI-assisted tools; log tool calls (not content) for the user's own audit view.

## Milestones
M1: read-only MCP tools (stdio). M2: write tools + plugin with 3 skills. M3: hosted HTTP + OAuth connector. M4: directory submissions.
