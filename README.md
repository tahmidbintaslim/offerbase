<div align="center">

<img src="web/public/icons/icon-192.png" width="72" height="72" alt="">

# Offerbase

**Your whole job search in one place you own.**
Track every job, keep your career evidence, and get AI help that never makes things up.

[![CI](https://github.com/tahmidbintaslim/offerbase/actions/workflows/ci.yml/badge.svg)](https://github.com/tahmidbintaslim/offerbase/actions/workflows/ci.yml)
[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-D43A1F.svg)](LICENSE)
[![Go 1.26](https://img.shields.io/badge/go-1.26-00ADD8.svg)](go.mod)
[![MCP server](https://img.shields.io/badge/MCP-server-1F1633.svg)](#use-it-from-claude-mcp)

[**Open the app**](https://offerbase.tahmid.space) · [**Try the demo**](https://offerbase-demo.vercel.app) · [Self-host](#self-host-in-one-command) · [Roadmap](#roadmap)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/tracker-dark.webp">
  <img src="docs/assets/tracker-light.webp" width="900" alt="Offerbase tracker board with jobs in Saved, Applied, Interviewing, Offer and Rejected columns">
</picture>

</div>

## Why Offerbase

Job search tools rent your own data back to you, cap you at a handful of jobs, and let AI pad your resume with
things you never did. Offerbase is the opposite:

- **You own it.** Free and open source. Export everything as JSON, delete everything in one click, or run it on your own machine.
- **AI that cites its sources.** Tailored resumes, match checks and cover letters are built only from evidence you verified. Every bullet links back to where it came from; anything it can't ground is dropped.
- **Bring your own AI.** Use the free built-in model, plug in your own Anthropic or OpenAI-compatible key, or ask Claude about your search through the MCP server.
- **You stay the one who applies.** Offerbase prepares; you review and submit. No bots spraying applications.

## Features

| | |
|---|---|
| **Tracker** | Drag-and-drop board and table view, stage history, salary, deadline and excitement per job |
| **Job import** | Paste a link from Greenhouse, Lever, Ashby or any page with job data; or save it with the browser extension |
| **Evidence library** | Import your resume (PDF, Word, LinkedIn PDF) and confirm each fact before AI may use it |
| **Match check** | Maps the job's requirements to your evidence and shows the gaps |
| **ATS score** | Rule-based, no AI: keywords, sections, dates and layout, with a fix for every lost point |
| **Tailored resume** | Built from verified evidence only, editable, exported as ATS-safe PDF or Word |
| **Cover letter and interview prep** | Grounded in your own records |
| **Contacts and insights** | People linked to jobs, stage funnel and weekly activity |
| **Privacy** | Every AI call says what it sends and where, before you click |

<table>
  <tr>
    <td><img src="docs/assets/job-light.webp" alt="Job page with notes, description, match check, ATS score and tailored resume cards"></td>
    <td><img src="docs/assets/evidence-light.webp" alt="Evidence library with verified and unverified career facts"></td>
  </tr>
  <tr>
    <td><img src="docs/assets/insights-light.webp" alt="Insights page with stage bars and weekly activity"></td>
    <td align="center"><img src="docs/assets/tracker-phone.webp" width="220" alt="Tracker on a phone"></td>
  </tr>
</table>

## Self-host in one command

Requires Docker.

```bash
git clone https://github.com/tahmidbintaslim/offerbase && cd offerbase
OFFERBASE_ALLOW_SIGNUP=true docker compose up -d
curl -s localhost:8080/healthz   # → ok
```

Open http://localhost:8080 and create your account. The first account is always allowed; restart without
`OFFERBASE_ALLOW_SIGNUP=true` afterwards so nobody else can sign up. Ports bind to `127.0.0.1`; put a TLS
reverse proxy in front to expose it and set `OFFERBASE_SECURE_COOKIES=true`. All settings are in
[`.env.example`](.env.example), including free built-in AI (Cloudflare Workers AI) and hosted sign-in (Clerk).

## Use it from Claude (MCP)

```bash
go build -o bin/offerbase-mcp ./cmd/offerbase-mcp
claude mcp add offerbase -e DATABASE_URL='postgres://offerbase:offerbase@localhost:5432/postgres?sslmode=disable' \
  -- "$PWD/bin/offerbase-mcp" -user you@example.com
```

Then ask Claude: *"Which jobs am I waiting to hear back from?"* The tools are read-only:
`get_profile`, `search_evidence`, `list_jobs`, `get_job`, `list_applications`.

## Browser extension

[`extension/`](extension/) adds a **Save to Offerbase** button for LinkedIn, Indeed and company career pages.
It reads only the page you click on and nothing runs in the background. Load it unpacked from
`chrome://extensions` for now.

## How it works

<img src="docs/assets/architecture.svg" width="760" alt="Architecture: web app, browser extension and MCP clients talk to a Go modular monolith, which uses PostgreSQL with pgvector, an AI gateway and Clerk or local auth">

A Go modular monolith with an OpenAPI 3.1 contract ([`api/openapi.yaml`](api/openapi.yaml)), a React 19 + Vite
app embedded in the same binary, and PostgreSQL with pgvector. The diagram source is
[`docs/architecture/architecture.excalidraw`](docs/architecture/architecture.excalidraw); open it at
[excalidraw.com](https://excalidraw.com). Decisions live in [`docs/adr/`](docs/adr/).

## Develop

Requires Go 1.26, Node 22 and Docker.

```bash
docker compose up -d db
go test ./...
go run ./cmd/offerbase            # API on :8080, needs DATABASE_URL (see .env.example)
cd web && npm ci && npm run dev   # UI with hot reload on :5173, proxies /api to :8080
npm test                          # UI unit tests
npm run e2e                       # full journey in a real browser against the Go server
```

Engineering rules for humans and agents: [`CLAUDE.md`](CLAUDE.md). Status: [`docs/project/PROGRESS.md`](docs/project/PROGRESS.md).

## Roadmap

From the [MVP plan](docs/strategy/03-MVP-PLAN.md):

- [x] Tracker, job import, evidence library, resume import
- [x] Grounded match check, tailored resume, cover letter, interview prep
- [x] ATS score, contacts, insights, data export and deletion
- [x] Hosted app with sign-in, free built-in AI and bring-your-own key
- [ ] More free AI capacity (cheaper model, checked by the eval harness)
- [ ] Follow-ups: next step and due date per job, a Today list, weekly digest
- [ ] Guided first run
- [ ] Assisted autofill for Greenhouse, Lever and Ashby, with a record of what was filled
- [ ] Resume templates and a master resume editor
- [ ] Email status updates through a private forwarding address

## License

[Apache-2.0](LICENSE). "Offerbase" and the logo are covered by [`TRADEMARK.md`](TRADEMARK.md): forks must rename.

Built by [Tahmid Rafi](https://tahmid.space).
