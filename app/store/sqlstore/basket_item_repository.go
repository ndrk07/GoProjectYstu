package sqlstore

import (
	"database/sql"
	"gowebuiystu/app/model"
)

type BasketItemRepository struct {
	store *Store
}

type BasketItemView struct {
	Product_id int     `json:"product_id"`
	Quantity   int     `json:"quantity"`
	Name       string  `json:"name"`
	Price      float64 `json:"price"`
}

// create
func (r *BasketItemRepository) Create(b *model.BasketItem) error {
	if err := b.Validate(); err != nil {
		return err
	}

	return r.store.db.QueryRow(
		"INSERT INTO basket (user_id, product_id, quantity) VALUES ($1, $2, $3) ON CONFLICT (user_id, product_id) DO UPDATE SET quantity = basket.quantity + EXCLUDED.quantity RETURNING id",
		b.User_id,
		b.Product_id,
		b.Quantity,
	).Scan(&b.Id)
}

// read
func (r *BasketItemRepository) GetAllBasketItems(user_id int) ([]*BasketItemView, error) {
	rows, err := r.store.db.Query(`
		SELECT basket.product_id, basket.quantity, products.name, products.price 
		FROM basket JOIN products ON basket.product_id = products.id
		WHERE user_id = $1 ORDER BY basket.id`, user_id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*BasketItemView

	for rows.Next() {
		b := &BasketItemView{}
		if err := rows.Scan(&b.Product_id, &b.Quantity, &b.Name, &b.Price); err != nil {
			return nil, err
		}
		items = append(items, b)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

// update
func (r *BasketItemRepository) Update(user_id, product_id, quantity int) error {
	if quantity <= 0 {
		_, err := r.store.db.Exec("DELETE FROM basket WHERE user_id = $1 AND product_id = $2", user_id, product_id)
		if err != nil {
			return err
		}
	}

	line, err := r.store.db.Exec(
		"UPDATE basket SET quantity = $1 WHERE user_id = $2 AND product_id = $3",
		quantity,
		user_id,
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

func (r *BasketItemRepository) Delete(user_id, product_id int) error {
	line, err := r.store.db.Exec("DELETE FROM basket WHERE user_id = $1 AND product_id = $2", user_id, product_id)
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
