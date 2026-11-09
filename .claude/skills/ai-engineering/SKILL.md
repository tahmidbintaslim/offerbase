---
name: ai-engineering
description: Use when working on the AI gateway, job matching, skill-gap analysis, resume tailoring, or cover letters.
---
# AI engineering workflow
1. All model calls go through the provider-independent gateway; no SDK calls from feature code.
2. Inputs: only the candidate's own verified records + the job description. Send the minimum needed.
3. Outputs: structured (JSON schema), validated, and every claim carries a reference to its source record ID.
4. Reject or flag any output claim with no source (grounding check). Add a test with a fabricated-claim case.
5. User sees what will be sent and to which provider before the call; user approves before saving generated text.
6. Keep a small eval set in the repo for matching/tailoring and run it when prompts change.
