package main

import (
	"context"
	"errors"
)

type User struct {
	id        int
	email     string
	points    int
	discounts *Discounts
}

type Discounts struct {
	nextOrderDiscount int
	amount            float32
}

func (u *User) UsePointsAsDiscount(points int) error {
	if points <= 0 {
		return errors.New("points must be greater than 0")
	}

	if u.points < points {
		return errors.New("not enough points")
	}

	u.points -= points
	u.discounts.nextOrderDiscount += points

	return nil
}

func (u *User) ID() int {
	return u.id
}

func (u *User) Email() string {
	return u.email
}

func (u *User) Points() int {
	return u.points
}

func (u *User) Discounts() *Discounts {
	return u.discounts
}

func (c *Discounts) NextOrderDiscount() int {
	return c.nextOrderDiscount
}

func UnmarshalUser(id int, email string, points int, discounts *Discounts) *User {
	return &User{
		id:        id,
		email:     email,
		points:    points,
		discounts: discounts,
	}
}

func UnmarshalDiscounts(discount int, amount float32) *Discounts {
	return &Discounts{
		nextOrderDiscount: discount,
		amount:            amount,
	}
}

type UserRepository interface {
	GetPoints(ctx context.Context, userId int) (int, error)
	TakePoints(ctx context.Context, userId int, points int) error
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
