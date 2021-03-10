create table if not exists accuracies
(
    name text    not null,
    id   integer not null
        constraint accuracies_pk
            primary key autoincrement
);

create unique index if not exists accuracies_name_uindex
    on accuracies (name);

create table if not exists devices
(
    name text    not null,
    id   integer not null
        constraint devices_pk
            primary key autoincrement,
    type text    not null
);

create unique index if not exists devices_id_uindex
    on devices (id);

create unique index if not exists devices_name_uindex
    on devices (name);

create table if not exists latest
(
    reference_number text not null,
    operator         text not null,
    temperature      text not null,
    pressure         text not null,
    humidity         text,
    type             text not null
        constraint latest_pk
            primary key,
    reference_limit  text not null,
    reference_unit   text not null
);

create unique index if not exists latest_type_uindex
    on latest (type);

create table if not exists limits
(
    name text    not null,
    id   integer not null
        constraint limits_pk
            primary key autoincrement
);

create unique index if not exists limits_name_uindex
    on limits (name);

create table if not exists operators
(
    name text    not null,
    id   integer not null
        constraint operators_pk
            primary key autoincrement,
    mark text
);

create unique index if not exists operators_id_uindex
    on operators (id);

create unique index if not exists operators_mark_uindex
    on operators (mark);

create unique index if not exists operators_name_uindex
    on operators (name);

create table if not exists owners
(
    name text    not null,
    id   integer not null
        constraint owners_pk
            primary key autoincrement
);

create unique index if not exists owners_id_uindex
    on owners (id);

create unique index if not exists owners_name_uindex
    on owners (name);

create table if not exists protocols
(
    id               integer  not null
        constraint protocols_pk
            primary key autoincrement,
    name             text     not null,
    number           text     not null,
    position         text     not null,
    owner            text     not null,
    accuracy         text     not null,
    "limit"          text     not null,
    unit             text     not null,
    points           smallint not null,
    date             integer  not null,
    result           text     not null,
    result_id        integer  not null,
    humidity         text     not null,
    pressure         text     not null,
    temperature      text     not null,
    comment          text,
    operator         text     not null,
    next_calibration integer,
    reference        text,
    mark             text,
    type             text     not null,
    output           text
);

create index if not exists protocols_date_index
    on protocols (date);

create unique index if not exists protocols_id_uindex
    on protocols (id);

create index if not exists protocols_next_calibration_index
    on protocols (next_calibration);

create index if not exists protocols_number_index
    on protocols (number);

create index if not exists protocols_position_index
    on protocols (position);

create unique index if not exists protocols_value_id_uindex
    on protocols (result_id);

create table if not exists "references"
(
    number   text    not null,
    name     text    not null,
    "limit"  text    not null,
    unit     text    not null,
    accuracy text    not null,
    id       integer not null
        constraint references_pk
            primary key autoincrement,
    type     text
);

create unique index if not exists references_id_uindex
    on "references" (id);

create table if not exists results
(
    id         integer not null
        constraint result_pk
            primary key autoincrement
        constraint results_protocols_result_id_fk
            references protocols (result_id)
            on update cascade on delete cascade,
    pressures  text    not null,
    uppers     text    not null,
    downs      text    not null,
    variations text    not null,
    errors     text    not null,
    allowables text    not null,
    results    text    not null
);

create unique index if not exists result_id_uindex
    on results (id);

create table if not exists settings
(
    type      text
        constraint settings_pk
            primary key,
    baud_rate text,
    com_port  text,
    address   int,
    paper     text
);

create unique index if not exists settings_type_uindex
    on settings (type);


create table if not exists machines
(
    id   integer not null
        constraint machine_pk
            primary key autoincrement,
    machine text not null
)
