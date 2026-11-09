# Testing rules
- New logic (branch, parser, auth check, money, AI grounding) ships with a test.
- Bug fixes start with a failing test that reproduces the bug.
- Report test results with the actual command and output. "Should pass" is not a result.
- E2E (Playwright) covers the core journey: profile → resume → capture job → tailor → track application.
