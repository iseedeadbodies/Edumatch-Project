// Точка входа API EduMatch: собирает зависимости (repositories → services → handlers)
// и регистрирует маршруты.
package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/edumatch/backend/internal/config"
	"github.com/edumatch/backend/internal/db"
	"github.com/edumatch/backend/internal/domain"
	"github.com/edumatch/backend/internal/handlers"
	"github.com/edumatch/backend/internal/httpx"
	"github.com/edumatch/backend/internal/middleware"
	"github.com/edumatch/backend/internal/models"
	"github.com/edumatch/backend/internal/repositories"
	"github.com/edumatch/backend/internal/services"
	"github.com/edumatch/backend/migrations"
	"github.com/gin-gonic/gin"
)

const shutdownTimeout = 10 * time.Second

func main() {
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if cfg.MigrateOnStart {
		if err := db.Migrate(ctx, pool, migrations.FS); err != nil {
			log.Fatalf("миграции: %v", err)
		}
	}

	// слой данных
	userRepo := repositories.NewUserRepository(pool)
	projectRepo := repositories.NewProjectRepository(pool)
	teamRepo := repositories.NewTeamRepository(pool)
	messageRepo := repositories.NewMessageRepository(pool)
	invitationRepo := repositories.NewInvitationRepository(pool)
	reviewRepo := repositories.NewReviewRepository(pool)

	// бизнес-логика
	authSvc := services.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTTTL)
	userSvc := services.NewUserService(userRepo, userRepo, userRepo, cfg.Matching.MaxLevel, cfg.Limits.UsersListLimit)
	projectSvc := services.NewProjectService(projectRepo, userRepo, teamRepo, cfg.Matching.MaxLevel)
	matchingSvc := services.NewMatchingService(projectSvc, userRepo, userRepo, invitationRepo, cfg.Matching)
	invitationSvc := services.NewInvitationService(invitationRepo, projectRepo, teamRepo, userRepo)
	reviewSvc := services.NewReviewService(reviewRepo, projectSvc, userRepo, cfg.Review, cfg.Matching.MaxLevel)
	projectSvc.Subscribe(invitationSvc)

	// HTTP
	authH := handlers.NewAuthHandler(authSvc)
	userH := handlers.NewUserHandler(userSvc)
	adminH := handlers.NewAdminHandler(userSvc)
	projectH := handlers.NewProjectHandler(projectSvc, cfg.Limits.ProjectsPageSize)
	teamH := handlers.NewTeamHandler(matchingSvc, invitationSvc, reviewSvc)
	chatH := handlers.NewChatHandler(messageRepo, teamRepo, cfg.JWTSecret, cfg.Limits.ChatHistoryLimit, cfg.Limits.ChatMaxLength)

	httpx.UseJSONFieldNames()
	router := gin.Default()
	router.Use(middleware.CORS(cfg.AllowedOrigins), middleware.UUIDParams("skillId"))
	router.GET("/health", func(c *gin.Context) {
		if err := pool.Ping(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.GET("/ws/projects/:id", chatH.WS)

	api := router.Group("/api/v1")
	api.POST("/auth/register", authH.Register)
	api.POST("/auth/login", authH.Login)

	authed := api.Group("", middleware.AuthRequired(cfg.JWTSecret))
	authorOrAdmin := middleware.RequireRole(models.RoleAuthor, models.RoleAdmin)
	studentOnly := middleware.RequireRole(models.RoleStudent)
	adminOnly := middleware.RequireRole(models.RoleAdmin)

	authed.GET("/users/me", userH.Me)
	authed.PUT("/users/me", userH.UpdateMe)
	authed.PUT("/users/me/notifications", userH.SetNotifications)
	authed.PUT("/users/me/skills", studentOnly, userH.SaveSkill)
	authed.DELETE("/users/me/skills/:skillId", studentOnly, userH.DeleteSkill)
	authed.POST("/users/me/portfolio", studentOnly, userH.AddPortfolio)
	authed.PUT("/users/me/portfolio/:itemId", studentOnly, userH.UpdatePortfolio)
	authed.DELETE("/users/me/portfolio/:itemId", studentOnly, userH.DeletePortfolio)
	authed.GET("/users", userH.List)
	authed.GET("/users/:id", userH.Get)
	authed.GET("/skills", userH.Skills)

	authed.GET("/projects", projectH.List)
	authed.POST("/projects", authorOrAdmin, projectH.Create)
	authed.GET("/projects/:id", projectH.Get)
	authed.PUT("/projects/:id", authorOrAdmin, projectH.Update)
	authed.DELETE("/projects/:id", authorOrAdmin, projectH.Delete)
	authed.POST("/projects/:id/status", authorOrAdmin, projectH.ChangeStatus)
	authed.POST("/projects/:id/roles", authorOrAdmin, projectH.CreateRole)
	authed.PUT("/projects/:id/roles/:roleId", authorOrAdmin, projectH.UpdateRole)
	authed.DELETE("/projects/:id/roles/:roleId", authorOrAdmin, projectH.DeleteRole)
	authed.GET("/projects/:id/messages", chatH.History)

	authed.GET("/projects/:id/candidates", authorOrAdmin, teamH.Candidates)
	authed.GET("/projects/:id/team-variants", authorOrAdmin, teamH.Variants)
	authed.GET("/projects/:id/invitations", authorOrAdmin, teamH.ProjectInvitations)
	authed.POST("/projects/:id/invitations", authorOrAdmin, teamH.Invite)
	authed.POST("/projects/:id/applications", studentOnly, teamH.Apply)
	authed.DELETE("/projects/:id/team/:userId", authorOrAdmin, teamH.RemoveMember)
	authed.GET("/projects/:id/reviews", teamH.Reviews)
	authed.POST("/projects/:id/reviews", teamH.SubmitReview)
	authed.GET("/invitations/me", teamH.MyInvitations)
	authed.POST("/invitations/:invId/accept", teamH.Respond(domain.ActionAccept))
	authed.POST("/invitations/:invId/decline", teamH.Respond(domain.ActionDecline))
	authed.POST("/invitations/:invId/cancel", teamH.Respond(domain.ActionCancel))

	admin := authed.Group("/admin", adminOnly)
	admin.GET("/users", adminH.Users)
	admin.PUT("/users/:id/role", adminH.ChangeRole)
	admin.GET("/skill-verifications", adminH.PendingVerifications)
	admin.POST("/skill-verifications/:userId/:skillId/approve", adminH.ApproveSkill)
	admin.POST("/skill-verifications/:userId/:skillId/reject", adminH.RejectSkill)

	srv := &http.Server{Addr: ":" + cfg.Port, Handler: router, ReadHeaderTimeout: shutdownTimeout}
	go func() {
		log.Printf("EduMatch API слушает порт %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("ошибка запуска сервера: %v", err)
		}
	}()
	<-ctx.Done()
	log.Println("остановка сервера...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
