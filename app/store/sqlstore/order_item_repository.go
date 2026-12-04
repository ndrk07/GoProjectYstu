package sqlstore

import (
	"database/sql"
	"gowebuiystu/app/model"
)

type OrderItemRepository struct {
	store *Store
}

type OrderItemView struct {
	Id         int     `json:"id"`
	Order_id   int     `json:"order_id"`
	Product_id int     `json:"product_id"`
	Quantity   int     `json:"quantity"`
	Price      float64 `json:"price"`
	Name       string  `json:"name"`
}

func (r *OrderItemRepository) GetOrderItemsById(order_id int) ([]*OrderItemView, error) {
	rows, err := r.store.db.Query(
		`SELECT order_items.id, order_items.order_id, order_items.product_id, order_items.quantity, order_items.price, products.name
		FROM order_items JOIN products ON order_items.product_id = products.id
		WHERE order_items.order_id = $1 ORDER BY products.id`,
		order_id,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*OrderItemView

	for rows.Next() {
		oi := &OrderItemView{}
		if err := rows.Scan(&oi.Id, &oi.Order_id, &oi.Product_id, &oi.Quantity, &oi.Price, &oi.Name); err != nil {
			return nil, err
		}
		items = append(items, oi)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

// create
func (r *OrderItemRepository) Create(oi *model.OrderItem) error {
	if err := oi.Validate(); err != nil {
		return err
	}

	return r.store.db.QueryRow(
		`INSERT INTO order_items (order_id, product_id, quantity, price) 
		VALUES ($1, $2, $3, $4) ON CONFLICT (order_id, product_id) 
		DO UPDATE SET quantity = order_items.quantity + EXCLUDED.quantity
		RETURNING id`,
		oi.Order_id,
		oi.Product_id,
		oi.Quantity,
		oi.Price,
	).Scan(&oi.Id)
}

// update
func (r *OrderItemRepository) Update(order_id, product_id, quantity int) error {
	line, err := r.store.db.Exec(
		"UPDATE order_items SET quantity = $1 WHERE order_id = $2 AND product_id = $3",
		quantity,
		order_id,
		product_id,
	)
	if err != nil {
		return err
	}

	linesUpdated, err := line.RowsAffected()
	if err != nil {
		return err
	}
	if linesUpdated == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// delete
func (r *OrderItemRepository) Delete(order_id, product_id int) error {
	line, err := r.store.db.Exec("DELETE FROM order_items WHERE order_id = $1 AND product_id = $2", order_id, product_id)
	if err != nil {
		return err
	}

	linesDelete, err := line.RowsAffected()
	if err != nil {
		return err
	}
	if linesDelete == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *OrderItemRepository) NewSum(order_id int) error {
	line, err := r.store.db.Exec(
		"UPDATE orders SET total_amount = COALESCE((SELECT SUM(quantity * price) FROM order_items WHERE order_id = $1), 0) WHERE id = $1",
		order_id,
	)
	if err != nil {
		return err
	}

	_, err = line.RowsAffected()
	if err != nil {
		return err
	}
	return nil
}
