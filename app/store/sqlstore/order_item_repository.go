package sqlstore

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
