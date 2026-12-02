package sqlstore

import "gowebuiystu/app/model"

type BasketItemRepository struct {
	store *Store
}

type BasketItemView struct {
	Product_id int     `json:"product_id"`
	Quantity   int     `json:"quantity"`
	Name       string  `json:"name"`
	Price      float64 `json:"price"`
}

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

func (r *BasketItemRepository) GetAllBasketItems(user_id int) ([]*BasketItemView, error) {
	rows, err := r.store.db.Query(`
		SELECT basket.product_id, basket.quantity, products.name, products.price 
		FROM basket JOIN products ON basket.product_id = products.id
		WHERE user_id = $1`, user_id)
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
