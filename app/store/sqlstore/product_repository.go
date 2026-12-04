package sqlstore

import (
	"database/sql"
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

func (r *ProductRepository) GetById(product_id int) (*model.Product, error) {
	p := &model.Product{}

	if err := r.store.db.QueryRow(
		"SELECT id, name, quantity, price FROM products WHERE id = $1",
		product_id,
	).Scan(
		&p.ID,
		&p.Name,
		&p.Quantity,
		&p.Price,
	); err != nil {
		return nil, err
	}

	return p, nil
}

func (r *ProductRepository) GetAllProducts() ([]*model.Product, error) {
	rows, err := r.store.db.Query("SELECT id, name, quantity, price FROM products ORDER BY id")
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

func (r *ProductRepository) Update(p *model.Product) error {
	if err := p.Validate(); err != nil {
		return err
	}

	line, err := r.store.db.Exec(
		"UPDATE products SET name = $1, quantity = $2, price = $3 WHERE id = $4",
		p.Name, p.Quantity, p.Price, p.ID,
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

func (r *ProductRepository) Delete(product_id int) error {
	line, err := r.store.db.Exec("DELETE FROM products WHERE id = $1", product_id)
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
