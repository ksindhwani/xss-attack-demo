package db

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ksindhwani/xss/backend/internal/auth"
	"github.com/ksindhwani/xss/backend/internal/config"
)

// Seed creates the demo admin + 3 users and a handful of UK hotels, but only
// the first time the app boots against a fresh database.
func Seed(ctx context.Context, pool *pgxpool.Pool, cfg config.Config) error {
	var hotelCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM hotels`).Scan(&hotelCount); err != nil {
		return err
	}
	if hotelCount == 0 {
		hotels := []struct {
			name, city, description, image string
		}{
			{"The Lonsdale Grand", "London", "A smart business hotel a short walk from King's Cross.", ""},
			{"Harbourview Inn", "Brighton", "Seafront rooms with a view of the pier.", ""},
			{"Cotswold Manor", "Bath", "A converted Georgian townhouse with a spa.", ""},
			{"Clyde Riverside Hotel", "Glasgow", "Modern rooms on the banks of the Clyde.", ""},
		}
		for _, h := range hotels {
			if _, err := pool.Exec(ctx,
				`INSERT INTO hotels (name, city, country, description, image_url) VALUES ($1, $2, 'United Kingdom', $3, $4)`,
				h.name, h.city, h.description, h.image); err != nil {
				return err
			}
		}
		log.Println("db: seeded hotels")
	}

	var userCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&userCount); err != nil {
		return err
	}
	if userCount == 0 {
		type seedUser struct {
			email, password, displayName, role string
		}
		users := []seedUser{
			{cfg.SeedAdminEmail, cfg.SeedAdminPass, "Admin", "admin"},
			{cfg.SeedUser1Email, cfg.SeedUser1Pass, "Alice", "user"},
			{cfg.SeedUser2Email, cfg.SeedUser2Pass, "Bob", "user"},
			{cfg.SeedUser3Email, cfg.SeedUser3Pass, "Carol", "user"},
		}
		for _, u := range users {
			hash, err := auth.HashPassword(u.password)
			if err != nil {
				return err
			}
			if _, err := pool.Exec(ctx,
				`INSERT INTO users (email, password_hash, role, display_name) VALUES ($1, $2, $3, $4)`,
				u.email, hash, u.role, u.displayName); err != nil {
				return err
			}
		}
		log.Println("db: seeded users (admin + 3 normal users)")
	}

	return nil
}
