package app

import (
	"log"
	"net/http"

	"article-service/config"
	"article-service/internal/handler"
	"article-service/internal/repository"
	"article-service/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

// NewApp wires up all dependencies and returns the HTTP router.
func NewApp() http.Handler {
	cfg := config.Load()

	db, err := sqlx.Connect("mysql", cfg.DSN())
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	repo := repository.NewArticleRepository(db)
	svc := service.NewArticleService(repo)
	h := handler.NewArticleHandler(svc)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "https://*.vercel.app"},
		AllowedMethods:   []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Post("/article/", h.Create)
	r.Get("/article/{limit}/{offset}", h.List)
	r.Get("/article/{id}", h.GetByID)
	r.Patch("/article/{id}", h.Update)
	r.Delete("/article/{id}", h.Delete)

	r.Get("/publishedArticle/{limit}/{offset}", h.ListByStatus("Publish"))
	r.Get("/trashedArticle/{limit}/{offset}", h.ListByStatus("Trash"))
	r.Get("/draftedArticle/{limit}/{offset}", h.ListByStatus("Draft"))

	return r
}
