create extension if not exists pgcrypto;
set time zone 'UTC';

-- create table user_roles
-- (
--     id   int primary key,
--     role varchar(10) unique not null check (role in ('admin', 'user'))
-- );

create table users
(
    id         uuid primary key             default gen_random_uuid(),
    email      varchar(255) unique not null,
    is_admin   bool                not null,
    password   varchar(255),
    created_at timestamp           not null default current_timestamp
);

create table rooms
(
    id          uuid primary key      default gen_random_uuid(),
    name        varchar(255) not null,
    description text,
    capacity    int check (capacity > 0),
    created_at  timestamp    not null default current_timestamp
);

create table schedules
(
    id         uuid primary key default gen_random_uuid(),
    room_id    uuid not null unique references rooms (id),
    start_time time not null,
    end_time   time not null,
    check (start_time < end_time)
);

create table schedule_weekdays
(
    schedule_id uuid not null references schedules (id) on delete cascade,
    weekday     int  not null check (weekday between 1 and 7),
    primary key (schedule_id, weekday)
);

create table slots
(
    id         uuid primary key default gen_random_uuid(),
    room_id    uuid      not null references rooms (id),
    start_time timestamp not null,
    end_time   timestamp not null,
    check (start_time < end_time),
    unique (room_id, start_time, end_time)
);

-- create table booking_status
-- (
--     id     int primary key,
--     status varchar(10) unique not null check (status in ('active', 'cancelled'))
-- );

create table bookings
(
    id              uuid primary key   default gen_random_uuid(),
    slot_id         uuid      not null references slots (id),
    user_id         uuid      not null references users (id),
    is_active       bool      not null,
    conference_link text,
    created_at      timestamp not null default current_timestamp
);