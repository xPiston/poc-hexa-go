create table resources (
    id varchar(36) not null primary key,
    name varchar(255) not null,
    capacity integer not null
);

create table users (
    id varchar(36) not null primary key,
    attendee_id varchar(36) not null unique,
    email varchar(180) not null unique,
    name varchar(255) not null,
    password varchar(255) not null
);

create table api_tokens (
    token varchar(64) not null primary key,
    user_id varchar(36) not null references users(id) on delete cascade,
    created_at timestamptz not null
);

create table bookings (
    id varchar(36) not null primary key,
    resource_id varchar(36) not null,
    attendee_id varchar(36) not null,
    starts_at timestamptz not null,
    ends_at timestamptz not null,
    status varchar(40) not null,
    waitlisted boolean not null,
    requested_at timestamptz not null
);

create index idx_bookings_resource_slot on bookings (resource_id, starts_at, ends_at);
create index idx_bookings_status_requested on bookings (status, requested_at);
create index idx_bookings_attendee on bookings (attendee_id);
