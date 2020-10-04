create table if not exists settings
(
    type text constraint settings_pk
        primary key,
    baud_rate text,
    com_port text,
    address int
);

create unique index if not exists settings_type_uindex
    on settings (type);
