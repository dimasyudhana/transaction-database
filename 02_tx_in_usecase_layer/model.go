package main

import (
	"context"
	"database/sql"
)

type UserRepository interface {
	GetPoints(ctx context.Context, tx *sql.Tx, userId int) (int, error)
	TakePoints(ctx context.Context, tx *sql.Tx, userId int, points int) error
}

type DiscountRepository interface {
	AddDiscount(ctx context.Context, tx *sql.Tx, userId int, discount int, amount float32) error
}

type AuditLogRepository interface {
	SaveAuditLog(ctx context.Context, tx *sql.Tx, userId int, action string) error
}

type DiscountUsecase interface {
	AddDiscount(ctx context.Context, userId int, points int) error
}
