---
name: test-engineering
description: Use when adding tests, reproducing a bug, or verifying a feature end-to-end.
---
# Test workflow
1. Bug: write the failing test first, confirm it fails for the right reason.
2. Feature: cover acceptance criteria, authorization (other-user access), and one edge case per branch.
3. E2E: drive the real UI with Playwright for the journey touched.
4. Run the suite; report the command, pass/fail counts and any skipped tests.
