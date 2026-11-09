# User research plan

## Goals
Validate which parts of the journey hurt most, how people use AI today, and what they will/won't trust AI to do.

## Hypotheses to test
| # | Hypothesis | Kill signal |
|---|---|---|
| H1 | Job seekers juggle ≥3 tools and lose track of applications | Most use one spreadsheet happily |
| H2 | Tailoring each resume is the most time-consuming step | Most send one generic resume and don't care |
| H3 | People distrust AI that invents experience but want speed | Users happily accept fabricated bullets |
| H4 | Technical users would self-host for data ownership | Nobody would run docker for this |
| H5 | Claude users want to manage job search from inside Claude | No interest in MCP/plugin flow |
| H6 | Users want batch-prepared applications but still want to click submit | Users demand fully unattended apply |

## Method (3 weeks, zero budget)
1. **Interviews:** 10–12 × 30 min. Mix: 6 technical active seekers, 3 career switchers, 2 recently hired, 1–2 career coaches.
2. **Survey:** 10 questions, target 100+ responses (Reddit, Discord, LinkedIn post), to size H1/H2/H4/H5.
3. **Diary (optional):** 5 active seekers log their week of applications.
4. **Competitor walkthroughs:** use competitors as an ordinary user; record needs in the clean-room log.

## Screener
Actively job searching now or in last 6 months · role type · # of applications · current tools · uses AI (which) · comfortable with Docker (y/n).

## Interview guide (abridged)
1. Walk me through your last job search from deciding to look to accepting an offer.
2. Where did you keep track of everything? Show me if you can.
3. Tell me about the last time you tailored a resume. How long? What did you change?
4. How have you used AI in your search? What went well, what went wrong?
5. Has AI ever written something about you that wasn't true? What did you do?
6. If a tool could prepare 20 applications for you to review, how would you want that to work?
7. What would make you trust a tool with your resume and job history?
8. Last time you prepared for an interview — what did you do?

## Ethics & privacy
Written consent; record only with permission; anonymize notes (P01…); store in a private location, not this repo;
delete recordings after synthesis. No incentives that create pressure; a small gift card is fine.

## Output
`docs/product/research-synthesis.md`: themes, quotes (anonymized), hypotheses verdicts, and the PRD changes they drive.
