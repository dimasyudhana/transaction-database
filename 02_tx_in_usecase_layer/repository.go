package main

import (
	"context"
	"database/sql"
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
}

type userRepository struct {
	db db
}

func NewUserRepository(db db) *userRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) GetPoints(ctx context.Context, tx *sql.Tx, userId int) (int, error) {
	var points int
	err := r.db.QueryRowContext(ctx, "select points from users where id = $1", userId).Scan(&points)
	return points, err
}

func (r *userRepository) TakePoints(ctx context.Context, tx *sql.Tx, userId int, points int) error {
	_, err := r.db.ExecContext(ctx, "update users set points = points - $1 where id = $2", points, userId)
	return err
}

type discountRepository struct {
	db db
}

func NewDiscountRepository(db db) *discountRepository {
	return &discountRepository{
		db: db,
	}
}

func (r *discountRepository) AddDiscount(ctx context.Context, tx *sql.Tx, userId int, discount int, amount float32) error {
	_, err := r.db.ExecContext(ctx, "insert into user_discounts (user_id, next_order_discount, amount) values ($1, $2, $3)", userId, discount, amount)
	return err
}

type auditLogRepository struct {
	db db
}

func NewAuditLogRepository(db db) *auditLogRepository {
	return &auditLogRepository{
		db: db,
	}
}

func (r *auditLogRepository) SaveAuditLog(ctx context.Context, tx *sql.Tx, userId int, action string) error {
	_, err := r.db.ExecContext(ctx, "insert into audit_logs (user_id, action) values ($1, $2)", userId, action)
	return err
}
