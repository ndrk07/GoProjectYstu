CREATE TABLE basket (
    id bigserial primary key not null,
    user_id bigint not null references users(id) on delete cascade,
    product_id bigint not null references products(id) on delete cascade,
    quantity int not null default 1 check (quantity > 0),

    unique (user_id, product_id)
);