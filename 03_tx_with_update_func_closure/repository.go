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
			amount double not null default 0
		);

		create table if not exists audit_logs (
			id serial primary key,
			user_id int references users(id),
			action varchar(50) not null,
			created_at timestamp not null default current_timestamp
		);

		INSERT INTO users (email, points) VALUES ('user@example.com', 100) ON CONFLICT (email) DO NOTHING;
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

func (r *discountRepository) AddDiscount(ctx context.Context, userId int, points int, updateFn func(user *User) (bool, error)) error {
	return r.withTransaction(ctx, func(tx *sql.Tx) error {

		var email string
		var currentPoints int

		err := tx.QueryRowContext(ctx, "select email, points from users where id = $1 for update", userId).Scan(&email, &currentPoints)
		if err != nil {
			return err
		}

		var discount int
		var amount float32
		err = tx.QueryRowContext(ctx, "select next_order_discount, amount from user_discounts where user_id = $1 for update", userId).Scan(&discount, &amount)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				discount = 0
				amount = 0
			} else {
				return err
			}
		}

		user := NewUser(userId, email, currentPoints, NewDiscounts(discount, amount))

		updated, err := updateFn(user)
		if err != nil {
			return err
		}

		if !updated {
			return nil
		}

		if _, err := tx.ExecContext(ctx, "update users set email = $1, points = $2 where id = $3", user.Email(), user.Points(), user.ID()); err != nil {
			return err
		}

		_, err = tx.ExecContext(ctx, "insert into user_discounts (user_id, next_order_discount, amount) values ($1, $2, $3)", user.ID(), user.Discounts().NextOrderDiscount(), user.Discounts().Amount())
		if err != nil {
			return err
		}

		return nil
	})
}
