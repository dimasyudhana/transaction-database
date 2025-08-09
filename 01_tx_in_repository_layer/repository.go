package main

import (
	"context"
	"database/sql"
	"errors"
)

func MigrateDatabase(db *sql.DB) error {
	_, err := db.Exec(`
		create table if not exists users (
			id serial primary key,
			email text not null unique,
			points int not null default 0,
			created_at timestamp not null default current_timestamp
		);

		create table if not exists user_discounts (
			id serial primary key,
			user_id int references users(id),
			next_order_discount int not null default 0,
			amount double precision not null
		);

		create table if not exists audit_logs (
			id serial primary key,
			user_id int references users(id),
			action varchar(50) not null,
			created_at timestamp not null default current_timestamp
		);

		INSERT INTO users (email, points) VALUES ('user@example.com', 100) ON CONFLICT (email) DO NOTHING
	`)
	return err
}

type db interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
}

type discountRepository struct {
	db db
}

func NewDiscountRepository(db db) *discountRepository {
	return &discountRepository{
		db: db,
	}
}

func (r *discountRepository) withTransaction(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	err = fn(tx)
	if err == nil {
		return tx.Commit()
	}

	_err := tx.Rollback()
	if _err != nil {
		return errors.Join(err, _err)
	}

	return err
}

func (r *discountRepository) AddDiscount(ctx context.Context, userId int, points int) error {

	discountValue := points * 1000
	amount := float32(discountValue) / 1000

	return r.withTransaction(ctx, func(tx *sql.Tx) error {

		var currentPoints int

		if err := tx.QueryRowContext(ctx, "select points from users where id = $1", userId).Scan(&currentPoints); err != nil {
			return err
		}

		if currentPoints < points {
			return errors.New("insufficient points")
		}

		if _, err := tx.ExecContext(ctx, "update users set points = points - $1 where id = $2", points, userId); err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx, "insert into user_discounts (user_id, next_order_discount, amount) values ($1, $2, $3)", userId, discountValue, amount); err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx, "insert into audit_logs (user_id, action) values ($1, $2)", userId, "add_discount"); err != nil {
			return err
		}

		return nil
	})
}
