package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"article-service/internal/model"
	"article-service/internal/repository"
	"article-service/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

// ArticleHandler handles HTTP requests for the article resource.
type ArticleHandler struct {
	svc      service.ArticleService
	validate *validator.Validate
}

// NewArticleHandler creates a new ArticleHandler.
func NewArticleHandler(svc service.ArticleService) *ArticleHandler {
	return &ArticleHandler{
		svc:      svc,
		validate: validator.New(),
	}
}

// Create handles POST /article/
func (h *ArticleHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateArticleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		jsonError(w, http.StatusBadRequest, validationMsg(err))
		return
	}

	article, err := h.svc.Create(r.Context(), &req)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	jsonOK(w, http.StatusCreated, article)
}

// List handles GET /article/{limit}/{offset}
func (h *ArticleHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, err := strconv.Atoi(chi.URLParam(r, "limit"))
	if err != nil || limit < 1 || limit > 100 {
		jsonError(w, http.StatusBadRequest, "limit must be an integer between 1 and 100")
		return
	}

	offset, err := strconv.Atoi(chi.URLParam(r, "offset"))
	if err != nil || offset < 0 {
		jsonError(w, http.StatusBadRequest, "offset must be a non-negative integer")
		return
	}

	result, err := h.svc.List(r.Context(), limit, offset)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	jsonOK(w, http.StatusOK, result)
}

// GetByID handles GET /article/{id}
func (h *ArticleHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id < 1 {
		jsonError(w, http.StatusBadRequest, "invalid article id")
		return
	}

	article, err := h.svc.GetByID(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		jsonError(w, http.StatusNotFound, "article not found")
		return
	}
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	jsonOK(w, http.StatusOK, article)
}

// Update handles PATCH /article/{id}
func (h *ArticleHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id < 1 {
		jsonError(w, http.StatusBadRequest, "invalid article id")
		return
	}

	var req model.UpdateArticleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		jsonError(w, http.StatusBadRequest, validationMsg(err))
		return
	}

	article, err := h.svc.Update(r.Context(), id, &req)
	if errors.Is(err, repository.ErrNotFound) {
		jsonError(w, http.StatusNotFound, "article not found")
		return
	}
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	jsonOK(w, http.StatusOK, article)
}

// ListByStatus handles GET /publishedArticle/{limit}/{offset}, /draftedArticle/{limit}/{offset}, /trashedArticle/{limit}/{offset}
func (h *ArticleHandler) ListByStatus(status string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, err := strconv.Atoi(chi.URLParam(r, "limit"))
		if err != nil || limit < 1 || limit > 100 {
			jsonError(w, http.StatusBadRequest, "limit must be an integer between 1 and 100")
			return
		}

		offset, err := strconv.Atoi(chi.URLParam(r, "offset"))
		if err != nil || offset < 0 {
			jsonError(w, http.StatusBadRequest, "offset must be a non-negative integer")
			return
		}

		result, err := h.svc.ListByStatus(r.Context(), status, limit, offset)
		if err != nil {
			jsonError(w, http.StatusInternalServerError, "internal server error")
			return
		}

		jsonOK(w, http.StatusOK, result)
	}
}

// Delete handles DELETE /article/{id}
func (h *ArticleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id < 1 {
		jsonError(w, http.StatusBadRequest, "invalid article id")
		return
	}

	if err := h.svc.Delete(r.Context(), id); errors.Is(err, repository.ErrNotFound) {
		jsonError(w, http.StatusNotFound, "article not found")
		return
	} else if err != nil {
		jsonError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	jsonOK(w, http.StatusOK, map[string]string{"message": "article deleted successfully"})
}
