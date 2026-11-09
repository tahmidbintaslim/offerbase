---
name: database-engineering
description: Use when changing PostgreSQL schema, writing migrations, or tuning queries.
---
# Database workflow
1. Read `.claude/rules/database.md` and the current schema/migrations.
2. Write a new forward migration. Include `owner_id`, timestamps, owner-leading index, FK constraints.
3. Destructive change? Stop and get approval; document rollback.
4. Run migrations up on a fresh dev DB and run integration tests. Update export/delete code for new tables.
