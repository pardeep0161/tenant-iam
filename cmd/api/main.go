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
	userRepo := repository.NewUserRepository(db)
	rbacRepo := repository.NewRBACRepository(db)

	// Services
	authSvc := service.NewAuthService(authRepo, auditRepo, tokenMgr, permCache)
	userSvc := service.NewUserService(userRepo, auditRepo, permCache)
	rbacSvc := service.NewRBACService(rbacRepo, auditRepo, permCache)

	// Middlewares & Handlers
	authMW := middleware.NewAuthMiddleware(tokenMgr, authRepo, permCache)
	authHandler := handler.NewAuthHandler(authSvc)
	userHandler := handler.NewUserHandler(userSvc)
	rbacHandler := handler.NewRBACHandler(rbacSvc)
	auditHandler := handler.NewAuditHandler(auditRepo)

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

			// Tenant-scoped User Management
			r.With(authMW.RequirePermission("user:read")).Get("/users", userHandler.List)
			r.With(authMW.RequirePermission("user:read")).Get("/users/{id}", userHandler.Get)
			r.With(authMW.RequirePermission("user:create")).Post("/users", userHandler.Create)
			r.With(authMW.RequirePermission("user:update")).Patch("/users/{id}", userHandler.Update)
			r.With(authMW.RequirePermission("user:delete")).Delete("/users/{id}", userHandler.Delete)

			// RBAC Permissions & Roles
			r.With(authMW.RequirePermission("role:read")).Get("/permissions", rbacHandler.ListPermissions)
			r.With(authMW.RequirePermission("role:read")).Get("/roles", rbacHandler.ListRoles)
			r.With(authMW.RequirePermission("role:create")).Post("/roles", rbacHandler.CreateRole)
			r.With(authMW.RequirePermission("role:assign")).Post("/users/{id}/roles/{roleId}", rbacHandler.AssignRole)
			r.With(authMW.RequirePermission("role:assign")).Delete("/users/{id}/roles/{roleId}", rbacHandler.RevokeRole)

			// Tenant-scoped Audit Logs
			r.With(authMW.RequirePermission("audit:read")).Get("/audit-logs", auditHandler.List)
		})
	})

	log.Printf("server listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
