-- Contacts: people the candidate talks to during a search, optionally tied to one job. Additive only.
create table contacts (
    id             uuid primary key default gen_random_uuid(),
    owner_id       uuid not null references users(id) on delete cascade,
    job_id         uuid null references jobs(id) on delete set null,
    name           text not null check (char_length(name) between 1 and 200),
    company        text not null default '',
    role           text not null default '',
    email          text not null default '',
    link           text not null default '',
    notes          text not null default '' check (char_length(notes) <= 10000),
    last_contacted date null,
    created_at     timestamptz not null default now(),
    updated_at     timestamptz not null default now()
);
create index contacts_owner_created_idx on contacts(owner_id, created_at desc);
