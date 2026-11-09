# Security & privacy rules
- Authorize by owner on every read and write. Deny by default.
- Never log resume content, contact details, tokens or AI prompts containing candidate data.
- Uploaded files: size limit, content-type sniffing, stored outside the web root, never executed.
- Secrets only from env/secret store. Never commit them; never read `.env*`.
- Every call to an external AI provider is disclosed in the UI and can be disabled per user.
- Browser extension: minimum permissions, no broad host permissions without an ADR.
- Data export and full deletion must keep working for every new table.
