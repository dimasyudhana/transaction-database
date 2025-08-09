package main

import (
	"context"
)

type UserRepository interface {
	GetPoints(ctx context.Context, userId int) (int, error)
	GetPointsWithLock(ctx context.Context, userId int) (int, error)
	TakePoints(ctx context.Context, userId int, points int) error
	TakePointsIfSufficient(ctx context.Context, userId int, points int) error
	TakePointsIfSufficientWithLock(ctx context.Context, userId int, points int) error
}

type DiscountRepository interface {
	AddDiscount(ctx context.Context, userId int, discount int, amount float32) error
}

type AuditLogRepository interface {
	SaveAuditLog(ctx context.Context, userId int, action string) error
}

type DiscountUsecase interface {
	AddDiscount(ctx context.Context, userId int, points int) error
}
