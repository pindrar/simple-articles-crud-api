// api/index.go is the Vercel serverless function entry point.
// Package name must be "handler" per Vercel Go runtime requirements.
package handler

import (
	"net/http"
	"sync"

	"article-service/internal/app"
)

var (
	once      sync.Once
	appRouter http.Handler
)

// Handler is invoked by Vercel for every incoming request.
// The router and DB connection are initialised exactly once (cold start).
func Handler(w http.ResponseWriter, r *http.Request) {
	once.Do(func() {
		appRouter = app.NewApp()
	})
	appRouter.ServeHTTP(w, r)
}
