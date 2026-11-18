-- Tailored resumes: a resume tailored to one job, built only from the owner's verified evidence. Additive only.
-- content holds the grounded resume plus provider, model and what grounding dropped (see internal/tailor).
create table tailored_resumes (
    id         uuid primary key default gen_random_uuid(),
    owner_id   uuid not null references users(id) on delete cascade,
    job_id     uuid not null references jobs(id) on delete cascade,
    content    jsonb not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);
create index tailored_resumes_owner_job_idx on tailored_resumes(owner_id, job_id, created_at desc);
