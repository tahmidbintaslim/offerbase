-- Resumes: extracted plain text of an imported resume. The uploaded file itself is never stored. Additive only.
-- No updated_at: a resume is immutable (import again to replace it).
create table resumes (
    id         uuid primary key default gen_random_uuid(),
    owner_id   uuid not null references users(id) on delete cascade,
    name       text not null check (char_length(name) between 1 and 200),
    source     text not null check (source in ('pdf','docx','linkedin_pdf','text')),
    text       text not null check (char_length(text) <= 100000),
    created_at timestamptz not null default now()
);
create index resumes_owner_created_idx on resumes(owner_id, created_at desc);
