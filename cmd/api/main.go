package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/pardeep0161/tenant-iam/internal/auth"
	"github.com/pardeep0161/tenant-iam/internal/cache"
	"github.com/pardeep0161/tenant-iam/internal/config"
	"github.com/pardeep0161/tenant-iam/internal/database"
	"github.com/pardeep0161/tenant-iam/internal/handler"
	"github.com/pardeep0161/tenant-iam/internal/middleware"
	"github.com/pardeep0161/tenant-iam/internal/repository"
	"github.com/pardeep0161/tenant-iam/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("database startup failed: %v", err)
	}

	// Core infrastructure components
	tokenMgr := auth.NewTokenManager(cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	permCache := cache.NewPermissionCache(cfg.PermCacheTTL)

	// Repositories
	authRepo := repository.NewAuthRepository(db)
	auditRepo := repository.NewAuditRepository(db)

	// Services
	authSvc := service.NewAuthService(authRepo, auditRepo, tokenMgr, permCache)

	// Middlewares & Handlers
	authMW := middleware.NewAuthMiddleware(tokenMgr, authRepo, permCache)
	authHandler := handler.NewAuthHandler(authSvc)

	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		sqlDB, err := db.DB()
		if err != nil || sqlDB.Ping() != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "unhealthy"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		// Public auth endpoints
		r.Post("/auth/login", authHandler.Login)
		r.Post("/auth/refresh", authHandler.Refresh)

		// Protected endpoints (require valid JWT)
		r.Group(func(r chi.Router) {
			r.Use(authMW.Authenticate)
			r.Post("/auth/logout", authHandler.Logout)
			r.Get("/auth/me", authHandler.Me)
		})
	})

	log.Printf("server listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
