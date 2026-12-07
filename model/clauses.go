package model

import (
	"context"
	"fmt"
	"iter"

	"go.laravel.com/db"
)

// RightJoin adds a RIGHT JOIN to table, as described by [db.Query.RightJoin].
func (b *Builder[T]) RightJoin(table, first, operator, second string) *Builder[T] {
	return (*Builder[T])((*core)(b).rightJoin(table, first, operator, second))
}

func (c *core) rightJoin(table, first, operator, second string) *core {
	return c.with(c.query.RightJoin(table, c.schema.column(first), operator, c.schema.column(second)))
}

// CrossJoin adds a CROSS JOIN with table.
func (b *Builder[T]) CrossJoin(table string) *Builder[T] {
	return (*Builder[T])((*core)(b).crossJoin(table))
}

func (c *core) crossJoin(table string) *core {
	return c.with(c.query.CrossJoin(table))
}

// JoinOn adds an INNER JOIN to table using the join conditions built by on, as
// described by [db.Query.JoinOn]. Column names inside on are not checked
// against T.
func (b *Builder[T]) JoinOn(table string, on func(q *db.Query) *db.Query) *Builder[T] {
	return (*Builder[T])((*core)(b).joinOn(table, on))
}

func (c *core) joinOn(table string, on func(q *db.Query) *db.Query) *core {
	return c.with(c.query.JoinOn(table, on))
}

// LeftJoinOn adds a LEFT JOIN to table using the join conditions built by on.
func (b *Builder[T]) LeftJoinOn(table string, on func(q *db.Query) *db.Query) *Builder[T] {
	return (*Builder[T])((*core)(b).leftJoinOn(table, on))
}

func (c *core) leftJoinOn(table string, on func(q *db.Query) *db.Query) *core {
	return c.with(c.query.LeftJoinOn(table, on))
}

// RightJoinOn adds a RIGHT JOIN to table using the join conditions built by on.
func (b *Builder[T]) RightJoinOn(table string, on func(q *db.Query) *db.Query) *Builder[T] {
	return (*Builder[T])((*core)(b).rightJoinOn(table, on))
}

func (c *core) rightJoinOn(table string, on func(q *db.Query) *db.Query) *core {
	return c.with(c.query.RightJoinOn(table, on))
}

// WhereExists keeps models for which sub returns at least one row, as
// described by [db.Query.WhereExists].
func (b *Builder[T]) WhereExists(sub *db.Query) *Builder[T] {
	return (*Builder[T])((*core)(b).whereExists(sub))
}

func (c *core) whereExists(sub *db.Query) *core {
	return c.with(c.query.WhereExists(sub))
}

// WhereNotExists keeps models for which sub returns no rows.
func (b *Builder[T]) WhereNotExists(sub *db.Query) *Builder[T] {
	return (*Builder[T])((*core)(b).whereNotExists(sub))
}

func (c *core) whereNotExists(sub *db.Query) *core {
	return c.with(c.query.WhereNotExists(sub))
}

// WhereSub compares the scalar value returned by sub against value using
// operator, as described by [db.Query.WhereSub].
func (b *Builder[T]) WhereSub(sub *db.Query, operator string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).whereSub(sub, operator, value))
}

func (c *core) whereSub(sub *db.Query, operator string, value any) *core {
	return c.with(c.query.WhereSub(sub, operator, value))
}

// WherePast keeps models whose column timestamp is before the application's
// current time.
func (b *Builder[T]) WherePast(column string) *Builder[T] {
	return (*Builder[T])((*core)(b).wherePast(column))
}

func (c *core) wherePast(column string) *core {
	return c.with(c.query.WherePast(c.schema.column(column)))
}

// WhereFuture keeps models whose column timestamp is after the application's
// current time.
func (b *Builder[T]) WhereFuture(column string) *Builder[T] {
	return (*Builder[T])((*core)(b).whereFuture(column))
}

func (c *core) whereFuture(column string) *core {
	return c.with(c.query.WhereFuture(c.schema.column(column)))
}

// WhereNowOrPast keeps models whose column timestamp is at or before the
// application's current time.
func (b *Builder[T]) WhereNowOrPast(column string) *Builder[T] {
	return (*Builder[T])((*core)(b).whereNowOrPast(column))
}

func (c *core) whereNowOrPast(column string) *core {
	return c.with(c.query.WhereNowOrPast(c.schema.column(column)))
}

// WhereNowOrFuture keeps models whose column timestamp is at or after the
// application's current time.
func (b *Builder[T]) WhereNowOrFuture(column string) *Builder[T] {
	return (*Builder[T])((*core)(b).whereNowOrFuture(column))
}

func (c *core) whereNowOrFuture(column string) *core {
	return c.with(c.query.WhereNowOrFuture(c.schema.column(column)))
}

// WhereToday keeps models whose column falls on today's UTC date.
func (b *Builder[T]) WhereToday(column string) *Builder[T] {
	return (*Builder[T])((*core)(b).whereToday(column))
}

func (c *core) whereToday(column string) *core {
	return c.with(c.query.WhereToday(c.schema.column(column)))
}

// WhereBeforeToday keeps models whose column falls before today's UTC date.
func (b *Builder[T]) WhereBeforeToday(column string) *Builder[T] {
	return (*Builder[T])((*core)(b).whereBeforeToday(column))
}

func (c *core) whereBeforeToday(column string) *core {
	return c.with(c.query.WhereBeforeToday(c.schema.column(column)))
}

// WhereAfterToday keeps models whose column falls after today's UTC date.
func (b *Builder[T]) WhereAfterToday(column string) *Builder[T] {
	return (*Builder[T])((*core)(b).whereAfterToday(column))
}

func (c *core) whereAfterToday(column string) *core {
	return c.with(c.query.WhereAfterToday(c.schema.column(column)))
}

// WhereTodayOrBefore keeps models whose column falls on or before today's UTC
// date.
func (b *Builder[T]) WhereTodayOrBefore(column string) *Builder[T] {
	return (*Builder[T])((*core)(b).whereTodayOrBefore(column))
}

func (c *core) whereTodayOrBefore(column string) *core {
	return c.with(c.query.WhereTodayOrBefore(c.schema.column(column)))
}

// WhereTodayOrAfter keeps models whose column falls on or after today's UTC
// date.
func (b *Builder[T]) WhereTodayOrAfter(column string) *Builder[T] {
	return (*Builder[T])((*core)(b).whereTodayOrAfter(column))
}

func (c *core) whereTodayOrAfter(column string) *core {
	return c.with(c.query.WhereTodayOrAfter(c.schema.column(column)))
}

// WhereJSONContainsKey keeps models whose JSON column contains the given key
// path, such as "options->language".
func (b *Builder[T]) WhereJSONContainsKey(column string) *Builder[T] {
	return (*Builder[T])((*core)(b).whereJSONContainsKey(column))
}

func (c *core) whereJSONContainsKey(column string) *core {
	return c.with(c.query.WhereJSONContainsKey(c.schema.column(column)))
}

// WhereJSONDoesntContainKey keeps models whose JSON column does not contain
// the given key path.
func (b *Builder[T]) WhereJSONDoesntContainKey(column string) *Builder[T] {
	return (*Builder[T])((*core)(b).whereJSONDoesntContainKey(column))
}

func (c *core) whereJSONDoesntContainKey(column string) *core {
	return c.with(c.query.WhereJSONDoesntContainKey(c.schema.column(column)))
}

// WhereDistinctFrom keeps models whose column differs from value using
// null-safe comparison (IS DISTINCT FROM), as described by
// [db.Query.WhereDistinctFrom].
func (b *Builder[T]) WhereDistinctFrom(column string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).whereDistinctFrom(column, value))
}

func (c *core) whereDistinctFrom(column string, value any) *core {
	return c.with(c.query.WhereDistinctFrom(c.schema.column(column), value))
}

// WhereNotDistinctFrom keeps models whose column equals value using null-safe
// comparison (IS NOT DISTINCT FROM).
func (b *Builder[T]) WhereNotDistinctFrom(column string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).whereNotDistinctFrom(column, value))
}

func (c *core) whereNotDistinctFrom(column string, value any) *core {
	return c.with(c.query.WhereNotDistinctFrom(c.schema.column(column), value))
}

// WhereLike keeps models whose column matches the SQL LIKE pattern, as
// described by [db.Query.WhereLike].
func (b *Builder[T]) WhereLike(column, pattern string, caseSensitive bool) *Builder[T] {
	return (*Builder[T])((*core)(b).whereLike(column, pattern, caseSensitive))
}

func (c *core) whereLike(column, pattern string, caseSensitive bool) *core {
	return c.with(c.query.WhereLike(c.schema.column(column), pattern, caseSensitive))
}

// OrWhereLike keeps models whose column matches the SQL LIKE pattern, joined
// with OR.
func (b *Builder[T]) OrWhereLike(column, pattern string, caseSensitive bool) *Builder[T] {
	return (*Builder[T])((*core)(b).orWhereLike(column, pattern, caseSensitive))
}

func (c *core) orWhereLike(column, pattern string, caseSensitive bool) *core {
	return c.with(c.query.OrWhereLike(c.schema.column(column), pattern, caseSensitive))
}

// WhereNotLike keeps models whose column does not match the SQL LIKE pattern.
func (b *Builder[T]) WhereNotLike(column, pattern string, caseSensitive bool) *Builder[T] {
	return (*Builder[T])((*core)(b).whereNotLike(column, pattern, caseSensitive))
}

func (c *core) whereNotLike(column, pattern string, caseSensitive bool) *core {
	return c.with(c.query.WhereNotLike(c.schema.column(column), pattern, caseSensitive))
}

// OrWhereNotLike keeps models whose column does not match the SQL LIKE pattern,
// joined with OR.
func (b *Builder[T]) OrWhereNotLike(column, pattern string, caseSensitive bool) *Builder[T] {
	return (*Builder[T])((*core)(b).orWhereNotLike(column, pattern, caseSensitive))
}

func (c *core) orWhereNotLike(column, pattern string, caseSensitive bool) *core {
	return c.with(c.query.OrWhereNotLike(c.schema.column(column), pattern, caseSensitive))
}

// Having adds a HAVING condition on grouped rows, as described by
// [db.Query.Having].
func (b *Builder[T]) Having(column, operator string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).having(column, operator, value))
}

func (c *core) having(column, operator string, value any) *core {
	return c.with(c.query.Having(column, operator, value))
}

// OrHaving adds a HAVING condition on grouped rows joined with OR.
func (b *Builder[T]) OrHaving(column, operator string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).orHaving(column, operator, value))
}

func (c *core) orHaving(column, operator string, value any) *core {
	return c.with(c.query.OrHaving(column, operator, value))
}

// InOrderOf sorts models by column matching the order of values, placing rows
// whose column value is not listed last.
func (b *Builder[T]) InOrderOf(column string, values ...any) *Builder[T] {
	return (*Builder[T])((*core)(b).inOrderOf(column, values...))
}

func (c *core) inOrderOf(column string, values ...any) *core {
	return c.with(c.query.InOrderOf(c.orderColumn(column), values...))
}

// InRandomOrder sorts matching models in random order.
func (b *Builder[T]) InRandomOrder() *Builder[T] {
	return (*Builder[T])((*core)(b).inRandomOrder())
}

func (c *core) inRandomOrder() *core {
	return c.with(c.query.InRandomOrder())
}

// OrderByDirection sorts models by column in the given [db.Direction], such as
// one parsed with [db.ParseDirection].
func (b *Builder[T]) OrderByDirection(column string, direction db.Direction) *Builder[T] {
	return (*Builder[T])((*core)(b).orderByDirection(column, direction))
}

func (c *core) orderByDirection(column string, direction db.Direction) *core {
	return c.with(c.query.OrderByDirection(c.orderColumn(column), direction))
}

// Reorder clears any previously added ORDER BY clauses so subsequent ordering
// calls start fresh.
func (b *Builder[T]) Reorder() *Builder[T] {
	return (*Builder[T])((*core)(b).reorder())
}

func (c *core) reorder() *core {
	return c.with(c.query.Reorder())
}

// ForPage sets OFFSET and LIMIT for a 1-based page number of size perPage.
func (b *Builder[T]) ForPage(page, perPage int) *Builder[T] {
	return (*Builder[T])((*core)(b).forPage(page, perPage))
}

func (c *core) forPage(page, perPage int) *core {
	return c.with(c.query.ForPage(page, perPage))
}

// ChunkByIDDesc iterates over matching models in batches of size ordered by
// descending primary key, loading any relationships requested via
// [Builder.With] for each batch.
func (b *Builder[T]) ChunkByIDDesc(ctx context.Context, size int) iter.Seq2[[]T, error] {
	return sliceSeq[T]((*core)(b).chunkByIDDesc(ctx, size))
}

// LazyByIDDesc iterates over matching models one by one, fetching batches of
// size ordered by descending primary key like [Builder.ChunkByIDDesc].
func (b *Builder[T]) LazyByIDDesc(ctx context.Context, size int) iter.Seq2[T, error] {
	return oneByOne(b.ChunkByIDDesc(ctx, size))
}

// Cursor executes a single streaming query and yields matching models one by
// one without eager loading relationships. Cursor returns an error for
// join-row wrapper types; use [Builder.LazyByID] for those.
func (b *Builder[T]) Cursor(ctx context.Context) iter.Seq2[T, error] {
	c := (*core)(b)
	if c.schema.join != nil {
		return func(yield func(T, error) bool) {
			var zero T
			yield(zero, fmt.Errorf("model: Cursor can't read the join-row columns of %T; use LazyByID", zero))
		}
	}

	return c.query.Cursor[T](c.context(ctx))
}
