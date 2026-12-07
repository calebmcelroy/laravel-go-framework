package model

import (
	"context"

	"go.laravel.com/pagination"
)

// Paginate counts all matching models and loads the requested page into a
// [*pagination.Paginator], including any relationships requested via
// [Builder.With]:
//
//	posts, err := model.Query[Post]().Latest("id").Paginate(r, r.Page(15))
func (b *Builder[T]) Paginate(ctx context.Context, page pagination.Page) (*pagination.Paginator[T], error) {
	items, total, err := (*core)(b).paginate(ctx, page)
	if err != nil {
		return nil, err
	}

	return pagination.New(items.Interface().([]T), total, page), nil
}

// SimplePaginate loads the requested page into a
// [*pagination.SimplePaginator], fetching one extra row instead of running a
// count query to determine whether another page follows.
func (b *Builder[T]) SimplePaginate(ctx context.Context, page pagination.Page) (*pagination.SimplePaginator[T], error) {
	items, err := (*core)(b).simplePaginate(ctx, page)
	if err != nil {
		return nil, err
	}

	return pagination.NewSimple(items.Interface().([]T), page), nil
}

// CursorPaginate loads the page of models after or before page.Cursor into a
// [*pagination.CursorPaginator]. If the query has no explicit ordering, it
// orders by primary key:
//
//	posts, err := model.Query[Post]().Latest("created_at").Latest("id").CursorPaginate(r, r.Page(15))
func (b *Builder[T]) CursorPaginate(ctx context.Context, page pagination.Page) (*pagination.CursorPaginator[T], error) {
	items, resolvedPage, previous, next, err := (*core)(b).cursorPaginate(ctx, page)
	if err != nil {
		return nil, err
	}

	return pagination.NewCursor(items.Interface().([]T), resolvedPage, previous, next), nil
}
