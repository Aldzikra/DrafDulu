package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"drafdulu/backend/config"
	"drafdulu/backend/pkg/database"
	"drafdulu/backend/pkg/llm"
	"drafdulu/backend/pkg/middleware"
	"drafdulu/backend/internal/auth"
	"drafdulu/backend/internal/draft"
	"drafdulu/backend/internal/feedback"
)

func main() {
	cfg := config.Load()

	llmClient, err := llm.NewClient(llm.Config{
		APIKey:  cfg.LLMAPIKey,
		BaseURL: cfg.LLMBaseURL,
		Model:   cfg.LLMModel,
		Timeout: 30 * time.Second,
	})
	if err != nil {
		log.Fatalf("gagal inisialisasi LLM: %v", err)
	}

	if len(cfg.JWTSecret) < 32 {
		log.Fatal("JWT_SECRET wajib diisi (minimal 32 karakter)")
	}
	db, err := database.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("gagal konek database: %v", err)
	}
	defer db.Close()
	authService := auth.NewService(auth.NewRepository(db), cfg.JWTSecret)

	draftRepo := &draftRepoStruct{}
	draftService := draft.NewService(draftRepo, llmClient, cfg.LLMModel, time.Now, func() string { return "uji" })

	feedbackRepo := &feedbackRepoStruct{}
	feedbackService := feedback.NewService(feedbackRepo)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.Logging(slog.Default()))
	router.Use(middleware.CORS(cfg.AllowedOrigin))
	router.Use(middleware.BodyLimit(middleware.DefaultMaxBodyBytes))
	router.Use(middleware.NewRateLimit(30, time.Hour))

	draft.RegisterRoutes(router, draft.NewHandler(draftService))
	feedback.RegisterRoutes(router, feedback.NewHandler(feedbackService))
	auth.RegisterRoutes(router, auth.NewHandler(authService))

	router.GET("/healthz", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("api listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("api: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("api shutdown: %v", err)
	}
}

type draftRepoStruct struct{}

func (r *draftRepoStruct) Save(ctx context.Context, d draft.Draft) error {
	_ = ctx
	_ = draft.Draft{}
	return nil
}

type feedbackRepoStruct struct{}

func (r *feedbackRepoStruct) Save(ctx context.Context, f feedback.Feedback) error {
	_ = ctx
	_ = feedback.Feedback{}
	return nil
}
