-- Hosted sign-in via Clerk (ADR-0007). Clerk users have no local password.
alter table users
    add column clerk_id text null unique,
    alter column password_hash drop not null;
