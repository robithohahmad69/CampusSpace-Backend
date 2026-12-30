package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/Arvvvii/CampusSpace-Backend/app/repository"
	"github.com/Arvvvii/CampusSpace-Backend/app/service"
	"github.com/Arvvvii/CampusSpace-Backend/config"
	"github.com/Arvvvii/CampusSpace-Backend/database"
	"github.com/Arvvvii/CampusSpace-Backend/route"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	db, err := database.NewPostgresDB(cfg.Database)
	if err != nil {
		return fmt.Errorf("failed to connect to postgresql: %w", err)
	}
	defer db.Close()

	// Jalankan migrasi SQL otomatis kecuali AUTO_MIGRATE=false
	if !strings.EqualFold(strings.TrimSpace(os.Getenv("AUTO_MIGRATE")), "false") {
		migrateCtx, cancelMigrate := context.WithTimeout(context.Background(), 30*time.Second)
		err = database.RunMigrations(migrateCtx, db, "migrations")
		cancelMigrate()
		if err != nil {
			return fmt.Errorf("failed to run database migrations: %w", err)
		}
	}

	roomRepo := repository.NewRoomRepository(db)
	userRepo := repository.NewUserRepository(db)
	approverRoomRepo := repository.NewApproverRoomRepository(db)
	bookingRepo := repository.NewBookingRepository(db)

	authService, err := service.NewAuthService(userRepo, cfg.JWT.Secret, time.Duration(cfg.JWT.TTLHours)*time.Hour)
	if err != nil {
		return fmt.Errorf("failed to initialize auth service: %w", err)
	}
	userService := service.NewUserService(userRepo, roomRepo, approverRoomRepo)
	roomService := service.NewRoomService(roomRepo)
	bookingService := service.NewBookingService(bookingRepo, userRepo, roomRepo)

	app := fiber.New(fiber.Config{
		AppName: cfg.App.Name,
	})

	route.RegisterRoutes(
		app,
		userRepo,
		authService,
		userService,
		roomService,
		bookingService,
		cfg.JWT.Secret,
		cfg.CORS.AllowedOrigins,
	)

	// Siapkan context untuk graceful shutdown dan background cleanup
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go startIdempotencyCleanup(ctx, db, time.Hour)

	addr := fmt.Sprintf(":%d", cfg.App.Port)
	serverErrCh := make(chan error, 1)
	go func() {
		log.Printf("CampusSpace Backend listening on %s", addr)
		if err := app.Listen(addr); err != nil {
			serverErrCh <- err
		}
		close(serverErrCh)
	}()

	select {
	case err := <-serverErrCh:
		if err != nil {
			return fmt.Errorf("server stopped with error: %w", err)
		}
	case <-ctx.Done():
		log.Println("Shutdown signal received, shutting down server gracefully...")
		if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
			return fmt.Errorf("graceful shutdown failed: %w", err)
		}
		log.Println("Server stopped cleanly")
	}

	return nil
}

// startIdempotencyCleanup menghapus baris idempotency_keys yang sudah kedaluwarsa secara berkala.
func startIdempotencyCleanup(ctx context.Context, db *sql.DB, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cleanupCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			res, err := db.ExecContext(cleanupCtx, `DELETE FROM idempotency_keys WHERE expires_at < NOW()`)
			cancel()
			if err != nil {
				log.Printf("idempotency cleanup error: %v", err)
				continue
			}
			if affected, err := res.RowsAffected(); err == nil && affected > 0 {
				log.Printf("Cleaned up %d expired idempotency key(s)", affected)
			}
		}
	}
}
