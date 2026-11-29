package sqlstore

import "gowebuiystu/app/model"

type ProductRepository struct {
	store *Store
}

func (r *ProductRepository) Create(p *model.Product) error {
	if err := p.Validate(); err != nil {
		return err
	}

	return r.store.db.QueryRow(
		"INSERT INTO products (name, quantity, price) VALUES ($1, $2, $3) RETURNING id",
		p.Name,
		p.Quantity,
		p.Price,
	).Scan(&p.ID)
}
