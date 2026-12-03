package models

import (
	"fmt"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
)

const (
	DefaultPageLimit = 100
	MaxPageLimit     = 1000
)

// Page represents offset-based pagination.
type Page struct {
	Limit  int
	Offset int
}

func DefaultPage() Page {
	return Page{
		Limit:  DefaultPageLimit,
		Offset: 0,
	}
}

func (page Page) Validate() error {
	if page.Limit <= 0 || page.Limit > MaxPageLimit {
		return fmt.Errorf(
			"%w: invalid pagination limit",
			authz.ErrInvalidInput,
		)
	}

	if page.Offset < 0 {
		return fmt.Errorf(
			"%w: invalid pagination offset",
			authz.ErrInvalidInput,
		)
	}

	return nil
}
