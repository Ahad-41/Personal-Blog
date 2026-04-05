package article

import (
	"context"
	"personal-blog/domain"
)

type Repository interface {
	Create(ctx context.Context, art *domain.Article) error
	GetByID(ctx context.Context, id string) (*domain.Article, error)
	Update(ctx context.Context, id string, art *domain.Article) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]*domain.Article, error)
}

type Service interface {
	CreateArticle(ctx context.Context, title, content string, publishedAt string) (*domain.Article, error)
	GetArticle(ctx context.Context, id string) (*domain.Article, error)
	UpdateArticle(ctx context.Context, id, title, content string, publishedAt string) (*domain.Article, error)
	DeleteArticle(ctx context.Context, id string) error
	ListArticles(ctx context.Context) ([]*domain.Article, error)
}
