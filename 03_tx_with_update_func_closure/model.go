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

func (c *Discounts) Amount() float32 {
	return c.amount
}

func NewUser(id int, email string, points int, discounts *Discounts) *User {
	return &User{
		id:        id,
		email:     email,
		points:    points,
		discounts: discounts,
	}
}

func NewDiscounts(discount int, amount float32) *Discounts {
	return &Discounts{
		nextOrderDiscount: discount,
		amount:            amount,
	}
}

type DiscountRepository interface {
	AddDiscount(ctx context.Context, userId int, point int, updateFn func(user *User) (bool, error)) error
}

type DiscountUsecase interface {
	AddDiscount(ctx context.Context, userId int, points int) error
}
