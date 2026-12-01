package sqlstore

import "gowebuiystu/app/model"

type BasketItemRepository struct {
	store *Store
}

func (r *BasketItemRepository) Create(b *model.BasketItem) error {
	if err := b.Validate(); err != nil {
		return err
	}

	return r.store.db.QueryRow(
		"INSERT INTO basket (user_id, product_id, quantity) VALUES ($1, $2, $3) ON CONFLICT (product_id) DO UPDATE SET quantity = basket.quantity + 1 RETURNING id",
		b.User_id,
		b.Product_id,
		b.Quantity,
	).Scan(&b.Id)
}
