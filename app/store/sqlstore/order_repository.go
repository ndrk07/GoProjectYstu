package sqlstore

import (
	"database/sql"
	"errors"
	"gowebuiystu/app/model"
)

type OrderRepository struct {
	store *Store
}

type OrderView struct {
	Id           int     `json:"id"`
	User_id      int     `json:"user_id"`
	Username     string  `json:"username"`
	Status       string  `json:"status"`
	Total_amount float64 `json:"total_amount"`
}

func (r *OrderRepository) Create(user_id int) (*model.Order, error) {
	transaction, err := r.store.db.Begin()
	if err != nil {
		return nil, err
	}
	defer transaction.Rollback()

	rows, err := transaction.Query(
		`SELECT basket.product_id, basket.quantity, products.price
		FROM basket JOIN products ON basket.product_id = products.id
		WHERE basket.user_id = $1`, user_id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []model.OrderItem
	var totalAmount float64

	for rows.Next() {
		var item model.OrderItem
		if err := rows.Scan(&item.Product_id, &item.Quantity, &item.Price); err != nil {
			return nil, err
		}
		totalAmount += item.Price * float64(item.Quantity)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return nil, errors.New("Basket is empty")
	}

	order := &model.Order{
		User_id:      user_id,
		Status:       "new",
		Total_amount: totalAmount,
	}

	err = transaction.QueryRow("INSERT INTO orders (user_id, status, total_amount) VALUES ($1, $2, $3) RETURNING id",
		order.User_id,
		order.Status,
		order.Total_amount).Scan(&order.Id)
	if err != nil {
		return nil, err
	}

	noi, err := transaction.Prepare("INSERT INTO order_items (order_id, product_id, quantity, price) VALUES ($1, $2, $3, $4)")
	if err != nil {
		return nil, err
	}
	defer noi.Close()

	for i := range items {
		items[i].Order_id = order.Id
		_, err := noi.Exec(order.Id, items[i].Product_id, items[i].Quantity, items[i].Price)
		if err != nil {
			return nil, err
		}
	}

	_, err = transaction.Exec("DELETE FROM basket WHERE user_id = $1", user_id)
	if err != nil {
		return nil, err
	}

	if err := transaction.Commit(); err != nil {
		return nil, err
	}

	return order, nil
}

// order by id
func (r *OrderRepository) GetOrderById(user_id int) ([]*model.Order, error) {
	rows, err := r.store.db.Query(
		"SELECT id, user_id, status, total_amount FROM orders WHERE user_id = $1 ORDER BY id",
		user_id,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]*model.Order, 0)

	for rows.Next() {
		o := &model.Order{}
		if err := rows.Scan(&o.Id, &o.User_id, &o.Status, &o.Total_amount); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return orders, nil
}

// all orders
func (r *OrderRepository) GetOrders() ([]*OrderView, error) {
	rows, err := r.store.db.Query(
		`SELECT orders.id, users.id, users.name, orders.status, orders.total_amount 
		FROM orders JOIN users ON orders.user_id = users.id 
		ORDER BY orders.id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]*OrderView, 0)

	for rows.Next() {
		o := &OrderView{}
		if err := rows.Scan(&o.Id, &o.User_id, &o.Username, &o.Status, &o.Total_amount); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return orders, nil
}

// order update
func (r *OrderRepository) UpdateStatus(order_id int, status string) error {
	line, err := r.store.db.Exec(
		"UPDATE orders SET status = $1 WHERE id = $2",
		status, order_id,
	)
	if err != nil {
		return err
	}

	updateLines, err := line.RowsAffected()
	if err != nil {
		return err
	}
	if updateLines == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// order delete
func (r *OrderRepository) Delete(order_id int) error {
	line, err := r.store.db.Exec("DELETE FROM orders WHERE id = $1", order_id)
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
