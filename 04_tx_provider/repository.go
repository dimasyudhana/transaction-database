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
			amount double precision not null,
			created_at timestamp not null default current_timestamp
		);

		create table if not exists audit_logs (
			id serial primary key,
			user_id int references users(id),
			action varchar(50) not null,
			created_at timestamp not null default current_timestamp
		);

		insert into users (email, points) values ('user@example.com', 100) on conflict (email) do nothing;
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

func NewUserRepository(tx *sql.Tx) UserRepository {
	return &userRepository{
		db: tx,
	}
}

func (r *userRepository) GetPoints(ctx context.Context, userId int) (int, error) {

	var points int

	if err := r.db.QueryRowContext(ctx, "select points from users where id = $1", userId).Scan(&points); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, errors.New("user not found")
		}
		return 0, err
	}

	return points, nil
}

// Get points with row locking for critical operations
func (r *userRepository) GetPointsWithLock(ctx context.Context, userId int) (int, error) {

	var points int

	if err := r.db.QueryRowContext(ctx, "select points from users where id = $1 for update", userId).Scan(&points); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, errors.New("user not found")
		}
		return 0, err
	}

	return points, nil
}

func (r *userRepository) TakePoints(ctx context.Context, userId int, points int) error {
	if points <= 0 {
		return errors.New("points must be greater than 0")
	}

	result, err := r.db.ExecContext(ctx,
		"update users set points = points - $1 where id = $2",
		points, userId)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("user not found or update failed")
	}

	return nil
}

// Safe atomic operation: only take points if user has sufficient balance
func (r *userRepository) TakePointsIfSufficient(ctx context.Context, userId int, points int) error {

	result, err := r.db.ExecContext(ctx, "update users set points = points - $1 where id = $2 and points >= $1", points, userId)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("insufficient points or user not found")
	}

	return nil
}

func (r *userRepository) TakePointsIfSufficientWithLock(ctx context.Context, userId int, points int) error {
	if points <= 0 {
		return errors.New("points must be greater than 0")
	}

	currentPoints, err := r.GetPointsWithLock(ctx, userId)
	if err != nil {
		return err
	}

	if currentPoints < points {
		return errors.New("insufficient points")
	}

	result, err := r.db.ExecContext(ctx, "update users set points = points - $1 where id = $2", points, userId)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("user not found or update failed")
	}

	return nil
}

type discountRepository struct {
	db db
}

func NewDiscountRepository(tx *sql.Tx) DiscountRepository {
	return &discountRepository{
		db: tx,
	}
}

func (r *discountRepository) AddDiscount(ctx context.Context, userId int, discount int, amount float32) error {

	if _, err := r.db.ExecContext(ctx, "insert into user_discounts (user_id, next_order_discount, amount) values ($1, $2, $3)", userId, discount, amount); err != nil {
		return err
	}

	return nil
}

type auditLogRepository struct {
	db db
}

func NewAuditLogRepository(tx *sql.Tx) AuditLogRepository {
	return &auditLogRepository{
		db: tx,
	}
}

func (r *auditLogRepository) SaveAuditLog(ctx context.Context, userId int, action string) error {

	if _, err := r.db.ExecContext(ctx, "insert into audit_logs (user_id, action) values ($1, $2)", userId, action); err != nil {
		return err
	}

	return nil
}
