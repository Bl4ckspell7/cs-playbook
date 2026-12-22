package app

import (
	"context"

	"github.com/google/uuid"
)

// Person is an account as others see it.
type Person struct {
	Username    string
	DisplayName string
}

// People returns the people behind these account ids; an id nobody has is missing. The other modules
// name members and authors with it, and decide themselves who gets to see which name.
func (s *Service) People(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]Person, error) {
	if len(ids) == 0 {
		return map[uuid.UUID]Person{}, nil
	}
	return s.store.People(ctx, ids)
}
