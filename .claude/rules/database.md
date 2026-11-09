---
paths:
  - "**/migrations/**"
  - "**/*.sql"
---
# Database rules
- Schema changes only through new, forward migrations. Never edit an applied migration.
- Every candidate-owned table has `owner_id`, `created_at`, `updated_at` and an index leading with `owner_id`.
- Destructive migrations (drop/rename/type change) need an explicit owner approval and a rollback note.
- Never run SQL against staging or production from a Claude session.
