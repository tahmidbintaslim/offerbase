create extension if not exists vector;

create table users (
    id            uuid primary key default gen_random_uuid(),
    email         text not null unique,
    password_hash text not null,
    created_at    timestamptz not null default now()
);

create table sessions (
    token_hash bytea primary key,
    user_id    uuid not null references users(id) on delete cascade,
    expires_at timestamptz not null,
    created_at timestamptz not null default now()
);
create index sessions_user_id_idx on sessions(user_id);

create table profiles (
    owner_id   uuid primary key references users(id) on delete cascade,
    full_name  text not null default '',
    headline   text not null default '',
    location   text not null default '',
    summary    text not null default '',
    links      jsonb not null default '[]',
    updated_at timestamptz not null default now()
);

create table evidence (
    id         uuid primary key default gen_random_uuid(),
    owner_id   uuid not null references users(id) on delete cascade,
    parent_id  uuid null references evidence(id) on delete set null,
    kind       text not null check (kind in ('role','achievement','project','skill','education','story')),
    title      text not null,
    body       text not null default '',
    details    jsonb not null default '{}',
    source     text not null default 'manual' check (source in ('manual','resume_import','json_resume')),
    verified   boolean not null default false,
    search     tsvector generated always as (to_tsvector('english', title || ' ' || body)) stored,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);
create index evidence_owner_kind_idx on evidence(owner_id, kind);
create index evidence_search_idx on evidence using gin(search);

create table jobs (
    id          uuid primary key default gen_random_uuid(),
    owner_id    uuid not null references users(id) on delete cascade,
    url         text not null default '',
    company     text not null,
    title       text not null,
    location    text not null default '',
    description text not null default '',
    source      text not null default 'manual' check (source in ('manual','extension','ats')),
    created_at  timestamptz not null default now(),
    updated_at  timestamptz not null default now()
);
create index jobs_owner_created_idx on jobs(owner_id, created_at desc);
create unique index jobs_owner_url_idx on jobs(owner_id, url) where url <> '';

create table applications (
    id         uuid primary key default gen_random_uuid(),
    owner_id   uuid not null references users(id) on delete cascade,
    job_id     uuid not null references jobs(id) on delete cascade,
    status     text not null default 'saved' check (status in ('saved','applied','interviewing','offer','rejected','withdrawn')),
    applied_at timestamptz null,
    notes      text not null default '',
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    unique (owner_id, job_id)
);
create index applications_owner_status_idx on applications(owner_id, status);

create table application_events (
    id             bigserial primary key,
    owner_id       uuid not null references users(id) on delete cascade,
    application_id uuid not null references applications(id) on delete cascade,
    from_status    text null,
    to_status      text not null,
    at             timestamptz not null default now()
);
create index application_events_owner_app_idx on application_events(owner_id, application_id);
