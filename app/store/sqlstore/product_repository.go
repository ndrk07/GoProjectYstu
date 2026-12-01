package sqlstore

import (
	"gowebuiystu/app/model"
)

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

func (r *ProductRepository) GetAllProducts() ([]*model.Product, error) {
	rows, err := r.store.db.Query("SELECT id, name, quantity, price FROM products")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []*model.Product

	for rows.Next() {
		p := &model.Product{}
		if err := rows.Scan(&p.ID, &p.Name, &p.Quantity, &p.Price); err != nil {
			return nil, err
		}
		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}
