-- The candidate's next step on an application and when it is due. Additive only: existing rows have no next step.
alter table applications
    add column next_step     text not null default '' check (char_length(next_step) <= 200),
    add column next_step_due date null;
