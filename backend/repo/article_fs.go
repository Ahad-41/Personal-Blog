package repo

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"personal-blog/domain"
	"sort"
	"strings"
	"sync"
)

type fsRepository struct {
	dir string
	mu  sync.RWMutex
}

func NewFileSystemArticleRepository(dir string) (*fsRepository, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	return &fsRepository{dir: dir}, nil
}

func (r *fsRepository) Create(ctx context.Context, art *domain.Article) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.save(art)
}

func (r *fsRepository) GetByID(ctx context.Context, id string) (*domain.Article, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.load(id)
}

func (r *fsRepository) Update(ctx context.Context, id string, art *domain.Article) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Ensure exists
	if _, err := r.load(id); err != nil {
		return err
	}
	art.ID = id // enforce ID consistency
	return r.save(art)
}

func (r *fsRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	path := filepath.Join(r.dir, id+".json")
	if err := os.Remove(path); err != nil {
		if os.IsNotExist(err) {
			return errors.New("article not found")
		}
		return err
	}
	return nil
}

func (r *fsRepository) List(ctx context.Context) ([]*domain.Article, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	entries, err := os.ReadDir(r.dir)
	if err != nil {
		return nil, err
	}

	var articles []*domain.Article
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".json") {
			id := strings.TrimSuffix(entry.Name(), ".json")
			art, err := r.load(id)
			if err == nil {
				articles = append(articles, art)
			}
		}
	}
	
	// Sort by published_at DESC
	sort.Slice(articles, func(i, j int) bool {
		return articles[i].PublishedAt.After(articles[j].PublishedAt)
	})

	return articles, nil
}

func (r *fsRepository) save(art *domain.Article) error {
	path := filepath.Join(r.dir, art.ID+".json")
	data, err := json.MarshalIndent(art, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func (r *fsRepository) load(id string) (*domain.Article, error) {
	path := filepath.Join(r.dir, id+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, errors.New("article not found")
		}
		return nil, err
	}

	var art domain.Article
	if err := json.Unmarshal(data, &art); err != nil {
		return nil, err
	}
	return &art, nil
}
