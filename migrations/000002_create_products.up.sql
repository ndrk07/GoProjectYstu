CREATE TABLE products (
    id bigserial primary key not null,
    name varchar not null,
    quantity int not null default 0 check (quantity >= 0),
    price numeric(10, 2) not null
);