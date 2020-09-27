create table if not exists settings
(
    id integer not null
        constraint settings_pk
            primary key autoincrement,
    baud_rate text,
    com_port text,
    address int
);

create unique index if not exists settings_id_uindex
    on settings (id);
