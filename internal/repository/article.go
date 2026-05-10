package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"article-service/internal/model"

	"github.com/jmoiron/sqlx"
)

// ErrNotFound is returned when an article does not exist.
var ErrNotFound = errors.New("article not found")

// ArticleRepository defines data access operations for articles.
type ArticleRepository interface {
	Create(ctx context.Context, req *model.CreateArticleRequest) (*model.Article, error)
	List(ctx context.Context, limit, offset int) ([]model.Article, int, error)
	ListByStatus(ctx context.Context, status string, limit, offset int) ([]model.Article, int, error)
	GetByID(ctx context.Context, id int) (*model.Article, error)
	Update(ctx context.Context, id int, req *model.UpdateArticleRequest) (*model.Article, error)
	Delete(ctx context.Context, id int) error
}

type articleRepository struct {
	db *sqlx.DB
}

// NewArticleRepository creates a new ArticleRepository backed by the given DB.
func NewArticleRepository(db *sqlx.DB) ArticleRepository {
	return &articleRepository{db: db}
}

func (r *articleRepository) Create(ctx context.Context, req *model.CreateArticleRequest) (*model.Article, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO posts (title, content, category, status) VALUES (?, ?, ?, ?)`,
		req.Title, req.Content, req.Category, req.Status,
	)
	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	return r.GetByID(ctx, int(id))
}

func (r *articleRepository) List(ctx context.Context, limit, offset int) ([]model.Article, int, error) {
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM posts`).Scan(&total); err != nil {
		return nil, 0, err
	}

	var articles []model.Article
	err := r.db.SelectContext(ctx, &articles,
		`SELECT id, title, content, category, created_date, updated_date, status
		 FROM posts ORDER BY id DESC LIMIT ? OFFSET ?`,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}

	if articles == nil {
		articles = []model.Article{}
	}

	return articles, total, nil
}

func (r *articleRepository) ListByStatus(ctx context.Context, status string, limit, offset int) ([]model.Article, int, error) {
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM posts WHERE status = ?`, status).Scan(&total); err != nil {
		return nil, 0, err
	}

	var articles []model.Article
	err := r.db.SelectContext(ctx, &articles,
		`SELECT id, title, content, category, created_date, updated_date, status
		 FROM posts WHERE status = ? ORDER BY id DESC LIMIT ? OFFSET ?`,
		status, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}

	if articles == nil {
		articles = []model.Article{}
	}

	return articles, total, nil
}

func (r *articleRepository) GetByID(ctx context.Context, id int) (*model.Article, error) {
	var article model.Article
	err := r.db.GetContext(ctx, &article,
		`SELECT id, title, content, category, created_date, updated_date, status
		 FROM posts WHERE id = ?`,
		id,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &article, err
}

func (r *articleRepository) Update(ctx context.Context, id int, req *model.UpdateArticleRequest) (*model.Article, error) {
	// Verify the article exists first.
	if _, err := r.GetByID(ctx, id); err != nil {
		return nil, err
	}

	setClauses := []string{}
	args := []any{}

	if req.Title != nil {
		setClauses = append(setClauses, "title = ?")
		args = append(args, *req.Title)
	}
	if req.Content != nil {
		setClauses = append(setClauses, "content = ?")
		args = append(args, *req.Content)
	}
	if req.Category != nil {
		setClauses = append(setClauses, "category = ?")
		args = append(args, *req.Category)
	}
	if req.Status != nil {
		setClauses = append(setClauses, "status = ?")
		args = append(args, *req.Status)
	}

	// No fields provided — return current state unchanged.
	if len(setClauses) == 0 {
		return r.GetByID(ctx, id)
	}

	query := "UPDATE posts SET " + strings.Join(setClauses, ", ") + " WHERE id = ?"
	args = append(args, id)

	if _, err := r.db.ExecContext(ctx, query, args...); err != nil {
		return nil, err
	}

	return r.GetByID(ctx, id)
}

func (r *articleRepository) Delete(ctx context.Context, id int) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM posts WHERE id = ?`, id)
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}

	return nil
}
