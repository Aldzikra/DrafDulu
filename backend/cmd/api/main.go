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
	"drafdulu/backend/pkg/llm"
	"drafdulu/backend/pkg/middleware"
	"drafdulu/backend/internal/draft"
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

	repo := &repoStruct{}
	draftService := draft.NewService(repo, llmClient, cfg.LLMModel, time.Now, func() string { return "uji" })

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.Logging(slog.Default()))
	router.Use(middleware.CORS(cfg.AllowedOrigin))
	router.Use(middleware.BodyLimit(middleware.DefaultMaxBodyBytes))
	router.Use(middleware.NewRateLimit(30, time.Hour))

	draft.RegisterRoutes(router, draft.NewHandler(draftService))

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

type repoStruct struct{}

func (r *repoStruct) Save(ctx context.Context, draft draft.Draft) error {
	_ = ctx
	_ = draft
	return nil
}