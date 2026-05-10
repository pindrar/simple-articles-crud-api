package service

import (
	"context"

	"article-service/internal/model"
	"article-service/internal/repository"
)

// ArticleService defines business logic operations for articles.
type ArticleService interface {
	Create(ctx context.Context, req *model.CreateArticleRequest) (*model.Article, error)
	List(ctx context.Context, limit, offset int) (*model.ListResponse, error)
	ListByStatus(ctx context.Context, status string, limit, offset int) (*model.ListResponse, error)
	GetByID(ctx context.Context, id int) (*model.Article, error)
	Update(ctx context.Context, id int, req *model.UpdateArticleRequest) (*model.Article, error)
	Delete(ctx context.Context, id int) error
}

type articleService struct {
	repo repository.ArticleRepository
}

// NewArticleService creates a new ArticleService.
func NewArticleService(repo repository.ArticleRepository) ArticleService {
	return &articleService{repo: repo}
}

func (s *articleService) Create(ctx context.Context, req *model.CreateArticleRequest) (*model.Article, error) {
	return s.repo.Create(ctx, req)
}

func (s *articleService) List(ctx context.Context, limit, offset int) (*model.ListResponse, error) {
	articles, total, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	return &model.ListResponse{
		Limit:    limit,
		Offset:   offset,
		Total:    total,
		Articles: articles,
	}, nil
}

func (s *articleService) ListByStatus(ctx context.Context, status string, limit, offset int) (*model.ListResponse, error) {
	articles, total, err := s.repo.ListByStatus(ctx, status, limit, offset)
	if err != nil {
		return nil, err
	}

	return &model.ListResponse{
		Limit:    limit,
		Offset:   offset,
		Total:    total,
		Articles: articles,
	}, nil
}

func (s *articleService) GetByID(ctx context.Context, id int) (*model.Article, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *articleService) Update(ctx context.Context, id int, req *model.UpdateArticleRequest) (*model.Article, error) {
	return s.repo.Update(ctx, id, req)
}

func (s *articleService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}
