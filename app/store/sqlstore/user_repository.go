package sqlstore

import "gowebuiystu/app/model"

type UserRepository struct {
	store *Store
}

func (r *UserRepository) Create(u *model.User) error {
	if err := u.Validate(); err != nil {
		return err
	}

	if err := u.BeforeCreate(); err != nil {
		return nil
	}

	return r.store.db.QueryRow(
		"INSERT INTO users (name, encrypted_password, role) VALUES ($1, $2, $3) RETURNING id",
		u.Name,
		u.EncryptedPassword,
		u.Role,
	).Scan(&u.ID)
}

func (r *UserRepository) FindByName(name string) (*model.User, error) {
	u := &model.User{}
	if err := r.store.db.QueryRow(
		"SELECT id, name, encrypted_password, role FROM users WHERE name = $1",
		name,
	).Scan(
		&u.ID,
		&u.Name,
		&u.EncryptedPassword,
		&u.Role,
	); err != nil {
		return nil, err
	}

	return u, nil
}

func (r *UserRepository) Find(id int) (*model.User, error) {
	u := &model.User{}
	if err := r.store.db.QueryRow(
		"SELECT id, name, encrypted_password, role FROM users WHERE id = $1",
		id,
	).Scan(
		&u.ID,
		&u.Name,
		&u.EncryptedPassword,
		&u.Role,
	); err != nil {
		return nil, err
	}

	return u, nil
}
