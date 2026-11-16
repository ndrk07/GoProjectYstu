CREATE TABLE users (
    id bigserial primary key not null,
    name varchar not null unique,
    encrypted_password varchar not null,
    role varchar not null 
);