# Owner setup checklist (run on your machine)

## 1. Claude Code
```bash
claude --version
claude doctor
```

## 2. Plugins (inside Claude Code: `/plugin` → Discover), or:
```bash
claude plugin install frontend-design@claude-plugins-official
claude plugin install superpowers@claude-plugins-official
claude plugin install code-review@claude-plugins-official
claude plugin install context7@claude-plugins-official
claude plugin install code-simplifier@claude-plugins-official
claude plugin install commit-commands@claude-plugins-official
```
Figma later: `claude plugin install figma@claude-plugins-official`.
Context7 comes from its plugin; don't also add the standalone server.
Marketplace plugin names can change — if one fails, find it under `/plugin` → Discover.

## 3. MCP
Playwright is in `.mcp.json` (shared, no secrets). GitHub is personal (user scope):
```bash
claude mcp add --scope user --transport http github https://api.githubcopilot.com/mcp/
```
Later: PostgreSQL (restricted dev role only), Sentry at beta.

## 4. Verify
```bash
claude mcp list
```
In Claude Code: `/plugin`, `/mcp`, `/agents`, `/context`. Hooks need `jq` installed.

## 5. Claude Web
Create Project "OpenCareer — Product & Engineering HQ", paste `docs/prompts/02-claude-web-project-instructions.md`,
add docs/ files as knowledge as they get written. Connect GitHub under Customize → Connectors.

## 6. Start
Open Claude Code in this repo, Plan mode, paste `docs/prompts/03-engineering-initialization.md`.
