CREATE TABLE orders (
    id bigserial primary key not null,
    user_id bigint not null references users(id) on delete cascade,
    status varchar not null default 'new',
    total_amount numeric(10, 2) not null
);

CREATE TABLE order_items (
    id bigserial primary key not null,
    order_id bigint not null references orders(id) on delete cascade,
    product_id bigint not null references products(id) on delete cascade,
    quantity int not null default 1 check (quantity > 0),
    price numeric(10, 2) not null
);