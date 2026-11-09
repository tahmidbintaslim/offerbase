---
name: security-audit
description: Use before merging auth, file upload, AI data flow, extension, or data export/deletion changes, and before releases.
---
# Security audit workflow
Check the diff and the code it connects to for:
1. AuthZ: can user A read/modify user B's data? Try it in a test.
2. Input: injection (SQL, HTML/XSS, prompt injection from job descriptions), file upload abuse, SSRF on URL capture.
3. Data: candidate PII in logs, errors, analytics or AI calls without disclosure.
4. Secrets committed or read. Dependency advisories (`govulncheck`, `npm audit`).
5. Extension permissions and message passing.
Report findings ranked by severity with a concrete exploit scenario each. Don't fix silently.
