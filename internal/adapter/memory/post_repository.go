package memory

import (
	"context"
	"sync"

	"post-it/internal/application"
	"post-it/internal/application/domain"
)

var _ application.PostRepository = (*PostRepository)(nil)

// PostRepository is an in-memory adapter for practicing the application layer.
// Its zero value is ready to use.
type PostRepository struct {
	mu    sync.Mutex
	posts map[string]domain.Post
}

func (r *PostRepository) Save(ctx context.Context, post domain.Post) (domain.Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return domain.Post{}, err
	}
	if r.posts == nil {
		r.posts = make(map[string]domain.Post)
	}
	r.posts[post.ID] = post
	return post, nil
}

func (r *PostRepository) DeleteByID(ctx context.Context, id string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return false, err
	}
	if _, exists := r.posts[id]; !exists {
		return false, nil
	}
	delete(r.posts, id)
	return true, nil
}
