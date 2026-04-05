package article

import (
	"context"
	"errors"
	"fmt"
	"personal-blog/domain"
	"strconv"
	"time"
)

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateArticle(ctx context.Context, title, content string, publishedAtStr string) (*domain.Article, error) {
	if title == "" || content == "" {
		return nil, errors.New("title and content are required")
	}

	publishedAt, err := parseDate(publishedAtStr)
	if err != nil {
		return nil, err
	}

	id := strconv.FormatInt(time.Now().UnixNano(), 10)

	art := &domain.Article{
		ID:          id,
		Title:       title,
		Content:     content,
		PublishedAt: publishedAt,
	}

	if err := s.repo.Create(ctx, art); err != nil {
		return nil, fmt.Errorf("failed to create article: %w", err)
	}

	return art, nil
}

func (s *service) GetArticle(ctx context.Context, id string) (*domain.Article, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *service) UpdateArticle(ctx context.Context, id, title, content string, publishedAtStr string) (*domain.Article, error) {
	if title == "" || content == "" {
		return nil, errors.New("title and content are required")
	}

	publishedAt, err := parseDate(publishedAtStr)
	if err != nil {
		return nil, err
	}

	art := &domain.Article{
		ID:          id,
		Title:       title,
		Content:     content,
		PublishedAt: publishedAt,
	}

	if err := s.repo.Update(ctx, id, art); err != nil {
		return nil, fmt.Errorf("failed to update article: %w", err)
	}

	return art, nil
}

func (s *service) DeleteArticle(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *service) ListArticles(ctx context.Context) ([]*domain.Article, error) {
	return s.repo.List(ctx)
}

func parseDate(dateStr string) (time.Time, error) {
	if dateStr == "" {
		return time.Now(), nil
	}
	// Try parsing standard YYYY-MM-DD
	t, err := time.Parse("2006-01-02", dateStr)
	if err == nil {
		return t, nil
	}
	// Try parsing RFC3339
	return time.Parse(time.RFC3339, dateStr)
}
