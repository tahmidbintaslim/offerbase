-- Richer job fields (product plan v2, features 2 and 3). Additive only: existing rows get the defaults.
alter table jobs
    add column salary_min      integer  null check (salary_min >= 0),
    add column salary_max      integer  null check (salary_max >= 0),
    add column salary_currency text     not null default '' check (char_length(salary_currency) <= 3),
    add column deadline        date     null,
    add column excitement      smallint null check (excitement between 1 and 5),
    -- Rich-text document from the editor; opaque to the backend. The 200 KB limit is enforced by the API.
    add column notes           jsonb    not null default '{}'::jsonb check (jsonb_typeof(notes) = 'object'),
    add constraint jobs_salary_range_check check (salary_max >= salary_min);
