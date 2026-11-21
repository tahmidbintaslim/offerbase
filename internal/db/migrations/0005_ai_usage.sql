-- AI usage: free built-in AI calls per user per UTC day, for the daily cap (ADR-0008). Additive only.
create table ai_usage (
    owner_id uuid not null references users(id) on delete cascade,
    day      date not null,
    calls    int  not null default 0,
    primary key (owner_id, day)
);
