package category

import (
	"context"
	"strings"
	"unicode/utf8"

	"ieat-backend/internal/entity"
	"ieat-backend/internal/repo"
)

const MaxNameLength = 100

type UseCase struct{ repo repo.CategorieRepo }

func New(r repo.CategorieRepo) *UseCase {
	return &UseCase{repo: r}
}

func (uc *UseCase) Create(ctx context.Context, name string) (entity.Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return entity.Category{}, entity.ErrorCategoryNameRequire
	}
	if utf8.RuneCountInString(name) > MaxNameLength {
		return entity.Category{}, entity.ErrorCategoryNameToolong
	}

	r := entity.Category{Name: name}
	if err := uc.repo.Store(ctx, &r); err != nil {
		return entity.Category{}, err
	}
	return r, nil
}
