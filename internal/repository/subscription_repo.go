package repository

import (
	"database/sql"
	"fmt"

	"github.com/Skalette1/subscriptionService/internal/models"
)

type SubscriptionRepo struct {
	db *sql.DB
}

func (s *SubscriptionRepo) CreateSubscription(sub models.Subscription) (int, error) {
	var id int
	err := s.db.QueryRow(`
		INSERT INTO subscriptions (id, name, price, start_date)
		VALUES ($1, $2, $3)
		RETURNING id;
`, sub.Name, sub.Price, sub.StartDate).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("error creating subscription: %w", err)
	}
	return id, nil
}

func (s *SubscriptionRepo) GetSubscription(id int) (*models.Subscription, error) {
	var sub models.Subscription

	err := s.db.QueryRow(`
		SELECT * FROM subscriptions WHERE id = $1
		`, id).Scan(
		&sub.ID, &sub.Name, &sub.Price, &sub.StartDate, &sub.EndDate,
	)
	if err != nil {
		return nil, fmt.Errorf("error getting subscription: %w", err)
	}
	return &sub, nil
}

func (s *SubscriptionRepo) UpdateSubscription(sub models.Subscription) error {
	res, err := s.db.Exec(`
		UPDATE subscriptions
		SET name = $1, price = $2, start_date = $3
		WHERE id = $4
`, sub.Name, sub.Price, sub.StartDate, sub.ID)
	if err != nil {
		return fmt.Errorf("error updating subscription: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("no rows updated")
	}
	return nil
}

func (s *SubscriptionRepo) DeleteSubscription(id int) error {
	res, err := s.db.Exec(
		`DELETE FROM subscriptions WHERE id = $1; `, id)
	if err != nil {
		return fmt.Errorf("error deleting subscription: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("no rows deleted")
	}
	return nil
}
