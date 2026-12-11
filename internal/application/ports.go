package application

import (
	"context"

	"post-it/internal/application/domain"
)

type PostRepository interface {
	Save(ctx context.Context, post domain.Post) (domain.Post, error)
	// DeleteByID reports whether a post was removed.
	DeleteByID(ctx context.Context, id string) (deleted bool, err error)
}

type UserRepository interface {
	// FindByEmail reports whether the email matched a user.
	FindByEmail(ctx context.Context, email string) (user domain.User, found bool, err error)
	// Create inserts a user only if the email is unused and reports whether it did so.
	Create(ctx context.Context, user domain.User) (created bool, err error)
}

// PostEventPublisher is the outgoing port for committed post changes.
type PostEventPublisher interface {
	PostCreated(ctx context.Context, post domain.Post) error
	PostUpdated(ctx context.Context, post domain.Post) error
	PostDeleted(ctx context.Context, id string) error
}
