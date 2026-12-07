package model

import (
	"context"
	"fmt"
	"iter"
	"maps"
	"reflect"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/pagination"
)

// core holds the non-generic query state and logic so [Builder] methods compile
// only thin type wrappers per model type.
type core struct {
	schema *schema
	// conn is the connection from On, or nil for the connection of the
	// ctx that runs the query.
	conn    *db.DB
	query   *db.Query
	loading loading
	// unioned reports whether the query has a union, whose order names the
	// columns without the table.
	unioned bool
}

// Builder constructs and executes queries that return models of type T. Like
// [db.Query], every clause method returns a new Builder without mutating the
// receiver, so a query can be stored and reused safely.
//
// Column names passed to clauses are validated against T's struct fields; an
// unknown column panics with the list of valid columns. After a join, qualify
// columns from other tables with their table name (such as "users.name");
// unqualified names are checked against T.
//
// Queries run on the database connection carried by ctx, joining any active
// transaction. Call [Builder.On] to target a specific connection instead.
// Model queries select all columns of T's table by default; use
// [Builder.Select] to project columns for a subquery, or start with [db.Table]
// for grouped aggregates.
type Builder[T any] core

// Query starts a new [Builder] for model type T:
//
//	posts, err := model.Query[Post]().Where("votes", ">", 100).Get(ctx)
//
// Query panics if T is not a struct with an ID field, or if T is a join-row
// wrapper type (read those through [Related] or [Builder.With] instead).
func Query[T any]() *Builder[T] {
	b := query[T]()
	if b.schema.join != nil {
		panic(fmt.Sprintf("model: %s holds a %s with its join row, so it's read through the relationship that joins them, with model.Related[%[1]s] or With", reflect.TypeFor[T](), b.schema.name))
	}

	return b
}

// query starts a query on T's table, which may be an element type's.
func query[T any]() *Builder[T] {
	s := schemaOf[T]()

	return &Builder[T]{schema: s, query: db.Table(s.table).Select(s.table + ".*")}
}

// On returns a copy of the builder that runs its query and loads eager
// relationships on conn instead of the connection carried by ctx.
func (b *Builder[T]) On(conn *db.DB) *Builder[T] {
	return (*Builder[T])((*core)(b).on(conn))
}

func (c *core) on(conn *db.DB) *core {
	copied := *c
	copied.conn = conn

	return &copied
}

// context returns the context the builder's queries run with: ctx, on the
// connection from On when it has one.
func (c *core) context(ctx context.Context) context.Context {
	if c.conn == nil {
		return ctx
	}

	return c.conn.Context(ctx)
}

func (c *core) with(q *db.Query) *core {
	copied := *c
	copied.query = q

	return &copied
}

// Where adds a WHERE condition, such as Where("votes", ">", 100), as
// [db.Query.Where] does. For a field tagged db:",embed", Where compares every
// column the embedded struct spans with "=" (for example, Where("total", "=",
// price) matches both total_amount and total_currency).
func (b *Builder[T]) Where(column, operator string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).where(column, operator, value))
}

func (c *core) where(column, operator string, value any) *core {
	if e, ok := c.schema.embedded(column); ok {
		return c.with(c.query.WhereGroup(e.equals(c.schema, operator, value)))
	}

	return c.with(c.query.Where(c.schema.column(column), operator, value))
}

// OrWhere adds a WHERE condition joined to preceding conditions with OR.
func (b *Builder[T]) OrWhere(column, operator string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).orWhere(column, operator, value))
}

func (c *core) orWhere(column, operator string, value any) *core {
	if e, ok := c.schema.embedded(column); ok {
		return c.with(c.query.OrWhereGroup(e.equals(c.schema, operator, value)))
	}

	return c.with(c.query.OrWhere(c.schema.column(column), operator, value))
}

// WhereEq adds an AND equality condition (column = value), as in [Builder.Where].
func (b *Builder[T]) WhereEq(column string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).where(column, "=", value))
}

// WhereNe adds an AND inequality condition (column != value), as in [Builder.Where].
func (b *Builder[T]) WhereNe(column string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).where(column, "!=", value))
}

// WhereGt adds an AND greater-than condition (column > value), as in [Builder.Where].
func (b *Builder[T]) WhereGt(column string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).where(column, ">", value))
}

// WhereGe adds an AND greater-than-or-equal condition (column >= value), as in
// [Builder.Where].
func (b *Builder[T]) WhereGe(column string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).where(column, ">=", value))
}

// WhereLt adds an AND less-than condition (column < value), as in [Builder.Where].
func (b *Builder[T]) WhereLt(column string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).where(column, "<", value))
}

// WhereLe adds an AND less-than-or-equal condition (column <= value), as in
// [Builder.Where].
func (b *Builder[T]) WhereLe(column string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).where(column, "<=", value))
}

// OrWhereEq adds an OR equality condition (column = value), as in [Builder.OrWhere].
func (b *Builder[T]) OrWhereEq(column string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).orWhere(column, "=", value))
}

// OrWhereNe adds an OR inequality condition (column != value), as in [Builder.OrWhere].
func (b *Builder[T]) OrWhereNe(column string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).orWhere(column, "!=", value))
}

// OrWhereGt adds an OR greater-than condition (column > value), as in [Builder.OrWhere].
func (b *Builder[T]) OrWhereGt(column string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).orWhere(column, ">", value))
}

// OrWhereGe adds an OR greater-than-or-equal condition (column >= value), as in
// [Builder.OrWhere].
func (b *Builder[T]) OrWhereGe(column string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).orWhere(column, ">=", value))
}

// OrWhereLt adds an OR less-than condition (column < value), as in [Builder.OrWhere].
func (b *Builder[T]) OrWhereLt(column string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).orWhere(column, "<", value))
}

// OrWhereLe adds an OR less-than-or-equal condition (column <= value), as in
// [Builder.OrWhere].
func (b *Builder[T]) OrWhereLe(column string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).orWhere(column, "<=", value))
}

// WhereGroup wraps the conditions built by group in parentheses and joins them
// with AND.
func (b *Builder[T]) WhereGroup(group func(*Builder[T]) *Builder[T]) *Builder[T] {
	return (*Builder[T])((*core)(b).whereGroup(func(c *core) *core {
		return (*core)(group((*Builder[T])(c)))
	}))
}

// OrWhereGroup wraps the conditions built by group in parentheses and joins
// them with OR.
func (b *Builder[T]) OrWhereGroup(group func(*Builder[T]) *Builder[T]) *Builder[T] {
	return (*Builder[T])((*core)(b).orWhereGroup(func(c *core) *core {
		return (*core)(group((*Builder[T])(c)))
	}))
}

func (c *core) whereGroup(group func(*core) *core) *core {
	return c.with(c.query.WhereGroup(c.inner(group)))
}

func (c *core) orWhereGroup(group func(*core) *core) *core {
	return c.with(c.query.OrWhereGroup(c.inner(group)))
}

func (c *core) inner(group func(*core) *core) func(*db.Query) *db.Query {
	return func(q *db.Query) *db.Query {
		return group(c.with(q)).query
	}
}

// WhereIn constrains column to match any element of values (a slice or a
// [*db.Query] subquery). An empty slice matches no rows.
func (b *Builder[T]) WhereIn(column string, values any) *Builder[T] {
	return (*Builder[T])((*core)(b).whereIn(column, values))
}

func (c *core) whereIn(column string, values any) *core {
	return c.with(c.query.WhereIn(c.schema.column(column), values))
}

// WhereNotIn constrains column to exclude all elements of values (a slice or a
// [*db.Query] subquery).
func (b *Builder[T]) WhereNotIn(column string, values any) *Builder[T] {
	return (*Builder[T])((*core)(b).whereNotIn(column, values))
}

func (c *core) whereNotIn(column string, values any) *core {
	return c.with(c.query.WhereNotIn(c.schema.column(column), values))
}

// WhereNull constrains column to NULL values.
func (b *Builder[T]) WhereNull(column string) *Builder[T] {
	return (*Builder[T])((*core)(b).whereNull(column))
}

func (c *core) whereNull(column string) *core {
	return c.with(c.query.WhereNull(c.schema.column(column)))
}

// WhereNotNull constrains column to non-NULL values.
func (b *Builder[T]) WhereNotNull(column string) *Builder[T] {
	return (*Builder[T])((*core)(b).whereNotNull(column))
}

func (c *core) whereNotNull(column string) *core {
	return c.with(c.query.WhereNotNull(c.schema.column(column)))
}

// WhereBetween constrains column to values in the inclusive range [low, high].
func (b *Builder[T]) WhereBetween(column string, low, high any) *Builder[T] {
	return (*Builder[T])((*core)(b).whereBetween(column, low, high))
}

func (c *core) whereBetween(column string, low, high any) *core {
	return c.with(c.query.WhereBetween(c.schema.column(column), low, high))
}

// WhereColumn compares two columns directly, such as
// WhereColumn("updated_at", ">", "created_at").
func (b *Builder[T]) WhereColumn(first, operator, second string) *Builder[T] {
	return (*Builder[T])((*core)(b).whereColumn(first, operator, second))
}

func (c *core) whereColumn(first, operator, second string) *core {
	return c.with(c.query.WhereColumn(c.schema.column(first), operator, c.schema.column(second)))
}

// WhereDate compares the date portion of a date or timestamp column, such as
// WhereDate("created_at", "=", "2026-10-31"), as described by
// [db.Query.WhereDate].
func (b *Builder[T]) WhereDate(column, operator string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).whereDate(column, operator, value))
}

func (c *core) whereDate(column, operator string, value any) *core {
	return c.with(c.query.WhereDate(c.schema.column(column), operator, value))
}

// WhereTime compares the time-of-day portion of a date or timestamp column,
// such as WhereTime("created_at", ">=", "17:00:00").
func (b *Builder[T]) WhereTime(column, operator string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).whereTime(column, operator, value))
}

func (c *core) whereTime(column, operator string, value any) *core {
	return c.with(c.query.WhereTime(c.schema.column(column), operator, value))
}

// WhereYear compares the year of a date or timestamp column.
func (b *Builder[T]) WhereYear(column, operator string, year int) *Builder[T] {
	return (*Builder[T])((*core)(b).whereYear(column, operator, year))
}

func (c *core) whereYear(column, operator string, year int) *core {
	return c.with(c.query.WhereYear(c.schema.column(column), operator, year))
}

// WhereMonth compares the month of a date or timestamp column (1 for January
// through 12 for December).
func (b *Builder[T]) WhereMonth(column, operator string, month int) *Builder[T] {
	return (*Builder[T])((*core)(b).whereMonth(column, operator, month))
}

func (c *core) whereMonth(column, operator string, month int) *core {
	return c.with(c.query.WhereMonth(c.schema.column(column), operator, month))
}

// WhereDay compares the day of the month (1 through 31) of a date or timestamp
// column.
func (b *Builder[T]) WhereDay(column, operator string, day int) *Builder[T] {
	return (*Builder[T])((*core)(b).whereDay(column, operator, day))
}

func (c *core) whereDay(column, operator string, day int) *core {
	return c.with(c.query.WhereDay(c.schema.column(column), operator, day))
}

// WhereJSONContains constrains a JSON column or path to documents that contain
// value, as described by [db.Query.WhereJSONContains]:
//
//	model.Query[User]().WhereJSONContains("options->languages", "en")
func (b *Builder[T]) WhereJSONContains(column string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).whereJSONContains(column, value))
}

func (c *core) whereJSONContains(column string, value any) *core {
	return c.with(c.query.WhereJSONContains(c.schema.column(column), value))
}

// WhereJSONDoesntContain constrains a JSON column or path to documents that do
// not contain value.
func (b *Builder[T]) WhereJSONDoesntContain(column string, value any) *Builder[T] {
	return (*Builder[T])((*core)(b).whereJSONDoesntContain(column, value))
}

func (c *core) whereJSONDoesntContain(column string, value any) *core {
	return c.with(c.query.WhereJSONDoesntContain(c.schema.column(column), value))
}

// WhereJSONLength constrains the length of the JSON array at column or path,
// such as WhereJSONLength("options->languages", ">", 1).
func (b *Builder[T]) WhereJSONLength(column, operator string, length int) *Builder[T] {
	return (*Builder[T])((*core)(b).whereJSONLength(column, operator, length))
}

func (c *core) whereJSONLength(column, operator string, length int) *core {
	return c.with(c.query.WhereJSONLength(c.schema.column(column), operator, length))
}

// WhereFullText filters models using full-text search across search.Columns,
// as described by [db.Query.WhereFullText].
func (b *Builder[T]) WhereFullText(search db.FullText) *Builder[T] {
	return (*Builder[T])((*core)(b).whereFullText(search))
}

func (c *core) whereFullText(search db.FullText) *core {
	return c.with(c.query.WhereFullText(c.schema.search(search)))
}

// OrderByRelevance sorts matching models by full-text search relevance, best
// match first.
func (b *Builder[T]) OrderByRelevance(search db.FullText) *Builder[T] {
	return (*Builder[T])((*core)(b).orderByRelevance(search))
}

func (c *core) orderByRelevance(search db.FullText) *core {
	return c.with(c.query.OrderByRelevance(c.schema.search(search)))
}

// search checks the columns of a full-text search and qualifies them with
// the table.
func (s *schema) search(search db.FullText) db.FullText {
	columns := make([]string, len(search.Columns))
	for i, column := range search.Columns {
		columns[i] = s.column(column)
	}
	search.Columns = columns

	return search
}

// WhereVectorSimilarTo filters models whose vector column has a cosine
// similarity of at least minSimilarity to embedding and orders them most
// similar first, as described by [db.Query.WhereVectorSimilarTo].
func (b *Builder[T]) WhereVectorSimilarTo(column string, embedding db.Vector, minSimilarity float64) *Builder[T] {
	return (*Builder[T])((*core)(b).whereVectorSimilarTo(column, embedding, minSimilarity))
}

func (c *core) whereVectorSimilarTo(column string, embedding db.Vector, minSimilarity float64) *core {
	return c.with(c.query.WhereVectorSimilarTo(c.schema.column(column), embedding, minSimilarity))
}

// OrderByVectorDistance sorts models by cosine distance from embedding,
// nearest first.
func (b *Builder[T]) OrderByVectorDistance(column string, embedding db.Vector) *Builder[T] {
	return (*Builder[T])((*core)(b).orderByVectorDistance(column, embedding))
}

func (c *core) orderByVectorDistance(column string, embedding db.Vector) *core {
	return c.with(c.query.OrderByVectorDistance(c.schema.column(column), embedding))
}

// WhereRaw adds a raw SQL WHERE condition joined with AND. Column names inside
// sql are not checked against T.
func (b *Builder[T]) WhereRaw(sql string, args ...any) *Builder[T] {
	return (*Builder[T])((*core)(b).whereRaw(sql, args...))
}

func (c *core) whereRaw(sql string, args ...any) *core {
	return c.with(c.query.WhereRaw(sql, args...))
}

// OrWhereRaw adds a raw SQL WHERE condition joined with OR. Column names
// inside sql are not checked against T.
func (b *Builder[T]) OrWhereRaw(sql string, args ...any) *Builder[T] {
	return (*Builder[T])((*core)(b).orWhereRaw(sql, args...))
}

func (c *core) orWhereRaw(sql string, args ...any) *core {
	return c.with(c.query.OrWhereRaw(sql, args...))
}

// Join adds an INNER JOIN to table, such as
// Join("users", "users.id", "=", "user_id").
func (b *Builder[T]) Join(table, first, operator, second string) *Builder[T] {
	return (*Builder[T])((*core)(b).join(table, first, operator, second))
}

func (c *core) join(table, first, operator, second string) *core {
	return c.with(c.query.Join(table, c.schema.column(first), operator, c.schema.column(second)))
}

// LeftJoin adds a LEFT JOIN to table.
func (b *Builder[T]) LeftJoin(table, first, operator, second string) *Builder[T] {
	return (*Builder[T])((*core)(b).leftJoin(table, first, operator, second))
}

func (c *core) leftJoin(table, first, operator, second string) *core {
	return c.with(c.query.LeftJoin(table, c.schema.column(first), operator, c.schema.column(second)))
}

// Distinct returns each matching model at most once, which is useful when a
// join matches the same model row multiple times.
func (b *Builder[T]) Distinct() *Builder[T] {
	return (*Builder[T])((*core)(b).distinct())
}

func (c *core) distinct() *core {
	return c.with(c.query.Distinct())
}

// GroupBy groups rows by columns, typically paired with [Builder.Having] or
// [Builder.HavingRaw] when filtering on joined rows:
//
//	model.Query[Post]().
//		Join("comments", "comments.post_id", "=", "id").
//		GroupBy("id").
//		HavingRaw("count(*) > ?", 10)
func (b *Builder[T]) GroupBy(columns ...string) *Builder[T] {
	return (*Builder[T])((*core)(b).groupBy(columns...))
}

func (c *core) groupBy(columns ...string) *core {
	checked := make([]string, len(columns))
	for i, column := range columns {
		checked[i] = c.schema.column(column)
	}

	return c.with(c.query.GroupBy(checked...))
}

// HavingRaw adds a raw SQL HAVING condition on grouped rows. Column names
// inside sql are not checked against T.
func (b *Builder[T]) HavingRaw(sql string, args ...any) *Builder[T] {
	return (*Builder[T])((*core)(b).havingRaw(sql, args...))
}

func (c *core) havingRaw(sql string, args ...any) *core {
	return c.with(c.query.HavingRaw(sql, args...))
}

// Union combines this query with other and removes duplicate rows, as
// described by [db.Query.Union]. Ordering, limit, and offset apply to the
// combined result, so chain them after Union:
//
//	model.Query[Post]().Where("votes", ">", 100).Union(model.Query[Post]().Where("featured", "=", true)).Latest("id")
//
// Because UNION compares full rows, PostgreSQL requires jsonb rather than json
// columns on models used with Union.
func (b *Builder[T]) Union(other *Builder[T]) *Builder[T] {
	return (*Builder[T])((*core)(b).union((*core)(other)))
}

func (c *core) union(other *core) *core {
	copied := c.with(c.query.Union(other.query))
	copied.unioned = true

	return copied
}

// UnionAll combines this query with other while keeping duplicate rows.
func (b *Builder[T]) UnionAll(other *Builder[T]) *Builder[T] {
	return (*Builder[T])((*core)(b).unionAll((*core)(other)))
}

func (c *core) unionAll(other *core) *core {
	copied := c.with(c.query.UnionAll(other.query))
	copied.unioned = true

	return copied
}

// OrderBy sorts models by column in ascending order. Additional OrderBy calls
// break ties in earlier sort columns.
func (b *Builder[T]) OrderBy(column string) *Builder[T] {
	return (*Builder[T])((*core)(b).orderBy(column))
}

func (c *core) orderBy(column string) *core {
	return c.with(c.query.OrderBy(c.orderColumn(column)))
}

// OrderByDesc sorts models by column in descending order.
func (b *Builder[T]) OrderByDesc(column string) *Builder[T] {
	return (*Builder[T])((*core)(b).orderByDesc(column))
}

func (c *core) orderByDesc(column string) *core {
	return c.with(c.query.OrderByDesc(c.orderColumn(column)))
}

// OrderBySub sorts models in ascending order by a scalar subquery returning
// one column of one row, such as each user's most recent login:
//
//	lastLogin := db.Table("logins").SelectRaw("max(created_at)").WhereColumn("logins.user_id", "=", "users.id")
//	users, err := model.Query[User]().OrderBySub(lastLogin).Get(ctx)
func (b *Builder[T]) OrderBySub(sub *db.Query) *Builder[T] {
	return (*Builder[T])((*core)(b).orderBySub(sub))
}

func (c *core) orderBySub(sub *db.Query) *core {
	return c.with(c.query.OrderBySub(sub))
}

// OrderBySubDesc sorts models in descending order by a scalar subquery.
func (b *Builder[T]) OrderBySubDesc(sub *db.Query) *Builder[T] {
	return (*Builder[T])((*core)(b).orderBySubDesc(sub))
}

func (c *core) orderBySubDesc(sub *db.Query) *core {
	return c.with(c.query.OrderBySubDesc(sub))
}

// orderColumn checks a column an order names, and qualifies it with the
// table unless the query has a union, whose order applies to the rows of
// every query in it.
func (c *core) orderColumn(column string) string {
	qualified := c.schema.column(column)
	if !c.unioned {
		return qualified
	}

	return strings.TrimPrefix(qualified, c.schema.table+".")
}

// OrderByRaw sorts models by a raw SQL ORDER BY expression.
func (b *Builder[T]) OrderByRaw(sql string, args ...any) *Builder[T] {
	return (*Builder[T])((*core)(b).orderByRaw(sql, args...))
}

func (c *core) orderByRaw(sql string, args ...any) *core {
	return c.with(c.query.OrderByRaw(sql, args...))
}

// Latest sorts models by column in descending order (newest first).
func (b *Builder[T]) Latest(column string) *Builder[T] {
	return (*Builder[T])((*core)(b).orderByDesc(column))
}

// Oldest sorts models by column in ascending order (oldest first).
func (b *Builder[T]) Oldest(column string) *Builder[T] {
	return (*Builder[T])((*core)(b).orderBy(column))
}

// Limit restricts the query to at most n models.
func (b *Builder[T]) Limit(n int) *Builder[T] {
	return (*Builder[T])((*core)(b).limit(n))
}

func (c *core) limit(n int) *core {
	return c.with(c.query.Limit(n))
}

// Offset skips the first n matching models.
func (b *Builder[T]) Offset(n int) *Builder[T] {
	return (*Builder[T])((*core)(b).offset(n))
}

func (c *core) offset(n int) *core {
	return c.with(c.query.Offset(n))
}

// LimitPer applies [Builder.Limit] and [Builder.Offset] independently within
// each partition of column, as described by [db.Query.LimitPer]. For example,
// this fetches each user's three newest posts:
//
//	model.Query[Post]().WhereIn("user_id", ids).Latest("id").Limit(3).LimitPer("user_id")
func (b *Builder[T]) LimitPer(column string) *Builder[T] {
	return (*Builder[T])((*core)(b).limitPer(column))
}

func (c *core) limitPer(column string) *core {
	return c.with(c.query.LimitPer(c.schema.column(column)))
}

// LockForUpdate acquires an exclusive row lock (FOR UPDATE) on selected rows
// until the current transaction ends, as described by [db.Query.LockForUpdate].
func (b *Builder[T]) LockForUpdate() *Builder[T] {
	return (*Builder[T])((*core)(b).lockForUpdate())
}

func (c *core) lockForUpdate() *core {
	return c.with(c.query.LockForUpdate())
}

// SharedLock acquires a shared row lock on selected rows until the current
// transaction ends, preventing concurrent updates.
func (b *Builder[T]) SharedLock() *Builder[T] {
	return (*Builder[T])((*core)(b).sharedLock())
}

func (c *core) sharedLock() *core {
	return c.with(c.query.SharedLock())
}

// SkipLocked skips rows already locked by another transaction (SKIP LOCKED),
// allowing concurrent workers to claim distinct models.
func (b *Builder[T]) SkipLocked() *Builder[T] {
	return (*Builder[T])((*core)(b).skipLocked())
}

func (c *core) skipLocked() *core {
	return c.with(c.query.SkipLocked())
}

// NoWait causes the query to fail immediately if another transaction already
// holds a lock on a matching row (NOWAIT).
func (b *Builder[T]) NoWait() *Builder[T] {
	return (*Builder[T])((*core)(b).noWait())
}

func (c *core) noWait() *core {
	return c.with(c.query.NoWait())
}

// When applies fn to the builder if condition is true, and returns b unchanged
// otherwise. Use it for conditional filters based on user input.
func (b *Builder[T]) When(condition bool, fn func(*Builder[T]) *Builder[T]) *Builder[T] {
	if !condition {
		return b
	}

	return fn(b)
}

// Scope applies a reusable query function to the builder and wraps any WHERE
// conditions it adds in parentheses so an OrWhere inside the scope cannot
// widen outer conditions:
//
//	func Popular(q *model.Builder[Post]) *model.Builder[Post] {
//		return q.Where("votes", ">", 100).WhereNotNull("published_at")
//	}
//
//	posts, err := model.Query[Post]().Scope(Popular).Get(ctx)
func (b *Builder[T]) Scope(scope func(*Builder[T]) *Builder[T]) *Builder[T] {
	var scoped *Builder[T]
	q := (*core)(b).query.Scope(func(q *db.Query) *db.Query {
		scoped = scope((*Builder[T])((*core)(b).with(q)))
		return (*core)(scoped).query
	})

	return (*Builder[T])((*core)(scoped).with(q))
}

// QueryScope adapts a non-generic [*db.Query] scope for use with
// [Builder.Scope], allowing model types to declare scopes without
// referencing *model.Builder[T] in their method sets.
func QueryScope[T any](fn func(*db.Query) *db.Query) func(*Builder[T]) *Builder[T] {
	return func(b *Builder[T]) *Builder[T] {
		return (*Builder[T])((*core)(b).with(fn((*core)(b).query)))
	}
}

// Select converts the builder into a [*db.Query] projecting only columns,
// suitable for use as a subquery in another query:
//
//	banned := model.Query[User]().Where("banned", "=", true).Select("id")
//	posts, err := model.Query[Post]().WhereIn("user_id", banned).Get(ctx)
//
// Column names are validated against T's struct fields.
func (b *Builder[T]) Select(columns ...string) *db.Query {
	return (*core)(b).selectColumns(columns...)
}

func (c *core) selectColumns(columns ...string) *db.Query {
	qualified := make([]string, len(columns))
	for i, column := range columns {
		qualified[i] = c.schema.column(column)
	}
	if !c.unioned {
		return c.query.Reselect(qualified...)
	}

	// Each query of a union reads every column, so the columns come from
	// the union's rows, which name them without the table.
	for i, column := range qualified {
		qualified[i] = strings.TrimPrefix(column, c.schema.table+".")
	}

	return db.TableSub(c.query, "laravel_union").Select(qualified...)
}

// ToSQL returns the generated SQL SELECT statement and its bound arguments for
// the connection carried by ctx.
func (b *Builder[T]) ToSQL(ctx context.Context) (string, []any, error) {
	return (*core)(b).toSQL(ctx)
}

func (c *core) toSQL(ctx context.Context) (string, []any, error) {
	return c.query.ToSQL(c.context(ctx))
}

// Get executes the query and returns all matching models along with any
// relationships requested via [Builder.With]. When no rows match, Get returns
// an empty non-nil slice so JSON encoding produces [].
func (b *Builder[T]) Get(ctx context.Context) ([]T, error) {
	models, err := (*core)(b).getAll(ctx)
	return models.Interface().([]T), err
}

func (c *core) getAll(ctx context.Context) (reflect.Value, error) {
	ctx = c.context(ctx)
	models, err := c.getSlice(ctx, c.query)
	if err != nil {
		return models, err
	}

	return models, c.loadValues(ctx, models)
}

// getSlice reads q's rows into a slice of c.schema.element without loading
// relationships. The rows of an element type scan with their join rows.
func (c *core) getSlice(ctx context.Context, q *db.Query) (reflect.Value, error) {
	sliceType := reflect.SliceOf(c.schema.element)
	models := reflect.MakeSlice(sliceType, 0, 0)
	if c.schema.join == nil {
		rowsPtr := reflect.New(sliceType)
		rowsPtr.Elem().Set(models)
		err := q.GetInto(ctx, rowsPtr.Interface())
		return rowsPtr.Elem(), err
	}

	rows := reflect.New(reflect.SliceOf(c.schema.rowType(c.schema.element))).Elem()
	if err := q.GetInto(ctx, rows.Addr().Interface()); err != nil {
		return models, err
	}
	for i := range rows.Len() {
		models = reflect.Append(models, c.schema.fromRow(rows.Index(i)))
	}

	return models, nil
}

// First executes the query and returns the first matching model. If no row
// matches, First returns [*db.NotFoundError], which maps to HTTP 404.
func (b *Builder[T]) First(ctx context.Context) (T, error) {
	v, err := (*core)(b).one(ctx, 1)
	var zero T
	if err != nil {
		return zero, err
	}

	return v.Interface().(T), nil
}

// Find returns the model whose primary key equals key. String keys are parsed
// into the ID field's Go type (so route parameters work directly), and
// unparseable strings return [*db.NotFoundError]. Non-string keys are bound
// directly.
func (b *Builder[T]) Find(ctx context.Context, key any) (T, error) {
	v, err := (*core)(b).find(ctx, key)
	var zero T
	if err != nil {
		return zero, err
	}

	return v.Interface().(T), nil
}

func (c *core) find(ctx context.Context, key any) (reflect.Value, error) {
	if text, ok := key.(string); ok {
		return c.findBy(ctx, c.schema.key, text)
	}

	return c.where(c.schema.key.Column, "=", key).one(ctx, 1)
}

// FindMany returns the models whose primary keys match keys, skipping any
// missing keys:
//
//	posts, err := model.Query[Post]().FindMany(ctx, form.PostIDs)
func (b *Builder[T]) FindMany(ctx context.Context, keys any) ([]T, error) {
	models, err := (*core)(b).whereIn((*core)(b).schema.key.Column, keys).getAll(ctx)
	return models.Interface().([]T), err
}

// Sole returns the single matching model. It returns [*db.NotFoundError] if no
// row matches, or [*db.MultipleRowsError] if more than one row matches.
func (b *Builder[T]) Sole(ctx context.Context) (T, error) {
	v, err := (*core)(b).one(ctx, 2)
	var zero T
	if err != nil {
		return zero, err
	}

	return v.Interface().(T), nil
}

// one reads up to limit models, and returns the one that matched, with its
// relationships loaded. No match is a [*db.NotFoundError], and more than
// one is a [*db.MultipleRowsError].
func (c *core) one(ctx context.Context, limit int) (reflect.Value, error) {
	ctx = c.context(ctx)
	models, err := c.getSlice(ctx, c.query.Limit(limit))
	switch {
	case err != nil:
		return reflect.Value{}, err
	case models.Len() == 0:
		return reflect.Value{}, &db.NotFoundError{Table: c.schema.table}
	case models.Len() > 1:
		return reflect.Value{}, &db.MultipleRowsError{Table: c.schema.table}
	}
	m := models.Index(0)

	return m, c.load(ctx, []reflect.Value{m})
}

// Count returns the number of matching models.
func (b *Builder[T]) Count(ctx context.Context) (int, error) {
	return (*core)(b).count(ctx)
}

func (c *core) count(ctx context.Context) (int, error) {
	return c.query.Count(c.context(ctx))
}

// Exists reports whether at least one model matches the query.
func (b *Builder[T]) Exists(ctx context.Context) (bool, error) {
	return (*core)(b).exists(ctx)
}

func (c *core) exists(ctx context.Context) (bool, error) {
	return c.query.Exists(c.context(ctx))
}

// CountDistinct returns the number of distinct non-NULL values in column
// across matching models.
func (b *Builder[T]) CountDistinct(ctx context.Context, column string) (int, error) {
	return (*core)(b).countDistinct(ctx, column)
}

func (c *core) countDistinct(ctx context.Context, column string) (int, error) {
	return c.query.CountDistinct(c.context(ctx), c.schema.column(column))
}

// Sum returns the sum of column across matching models as V, returning 0 when
// no rows match:
//
//	votes, err := model.Query[Post]().Where("user_id", "=", user.ID).Sum[int64](ctx, "votes")
func (b *Builder[T]) Sum[V any](ctx context.Context, column string) (V, error) {
	c := (*core)(b)
	return c.query.Sum[V](c.context(ctx), c.schema.column(column))
}

// Avg returns the average of column across matching models as V. Use a pointer
// type such as *float64 when the query may match zero rows, in which case Avg
// returns nil.
func (b *Builder[T]) Avg[V any](ctx context.Context, column string) (V, error) {
	c := (*core)(b)
	return c.query.Avg[V](c.context(ctx), c.schema.column(column))
}

// Min returns the smallest value of column across matching models as V. Use a
// pointer type when the query may match zero rows, in which case Min returns
// nil.
func (b *Builder[T]) Min[V any](ctx context.Context, column string) (V, error) {
	c := (*core)(b)
	return c.query.Min[V](c.context(ctx), c.schema.column(column))
}

// Max returns the largest value of column across matching models as V. Use a
// pointer type when the query may match zero rows, in which case Max returns
// nil.
func (b *Builder[T]) Max[V any](ctx context.Context, column string) (V, error) {
	c := (*core)(b)
	return c.query.Max[V](c.context(ctx), c.schema.column(column))
}

// Value returns a single column from the first matching model as V without
// scanning the entire struct. If no row matches, Value returns
// [*db.NotFoundError]:
//
//	title, err := model.Query[Post]().Latest("votes").Value[string](ctx, "title")
func (b *Builder[T]) Value[V any](ctx context.Context, column string) (V, error) {
	c := (*core)(b)
	return c.query.Value[V](c.context(ctx), c.schema.column(column))
}

// Pluck returns a slice containing the value of column from every matching
// model:
//
//	titles, err := model.Query[Post]().OrderBy("title").Pluck[string](ctx, "title")
func (b *Builder[T]) Pluck[V any](ctx context.Context, column string) ([]V, error) {
	c := (*core)(b)
	return c.query.Pluck[V](c.context(ctx), c.schema.column(column))
}

// Chunk iterates over matching models in offset-paginated batches of size,
// loading any relationships requested via [Builder.With] for each batch. Rows
// tied in the query's ORDER BY are ordered by ID for deterministic pages, and
// the query's own limit and offset still apply.
//
// Because Chunk uses OFFSET, modifying or deleting matching rows during
// iteration can skip records; use [Builder.ChunkByID] when mutating rows in
// the loop.
func (b *Builder[T]) Chunk(ctx context.Context, size int) iter.Seq2[[]T, error] {
	return sliceSeq[T]((*core)(b).chunk(ctx, size))
}

// ChunkByID iterates over matching models in batches of size ordered by
// ascending primary key, as described by [db.Query.ChunkByID], loading any
// relationships requested via [Builder.With] for each batch. Unlike
// [Builder.Chunk], ChunkByID is safe when the loop updates or deletes the
// matched rows.
func (b *Builder[T]) ChunkByID(ctx context.Context, size int) iter.Seq2[[]T, error] {
	return sliceSeq[T]((*core)(b).chunkByID(ctx, size))
}

// LazyByID iterates over matching models one by one, fetching batches of size
// ordered by ascending primary key like [Builder.ChunkByID].
func (b *Builder[T]) LazyByID(ctx context.Context, size int) iter.Seq2[T, error] {
	return oneByOne(b.ChunkByID(ctx, size))
}

func (c *core) chunk(ctx context.Context, size int) iter.Seq2[reflect.Value, error] {
	ctx = c.context(ctx)
	ordered := c.orderBy(c.schema.key.Column)

	return ordered.loaded(ctx, ordered.query.ChunkRaw(ctx, size, ordered.getSlice))
}

func (c *core) chunkByID(ctx context.Context, size int) iter.Seq2[reflect.Value, error] {
	ctx = c.context(ctx)

	return c.loaded(ctx, c.query.ChunkByIDRaw(ctx, size, c.schema.key.Column, false, c.schema.element, c.getSlice))
}

func (c *core) chunkByIDDesc(ctx context.Context, size int) iter.Seq2[reflect.Value, error] {
	ctx = c.context(ctx)

	return c.loaded(ctx, c.query.ChunkByIDRaw(ctx, size, c.schema.key.Column, true, c.schema.element, c.getSlice))
}

// loaded yields each page of pages with the relationships that With names
// loaded into it.
func (c *core) loaded(ctx context.Context, pages iter.Seq2[reflect.Value, error]) iter.Seq2[reflect.Value, error] {
	return func(yield func(reflect.Value, error) bool) {
		for models, err := range pages {
			if err == nil {
				err = c.loadValues(ctx, models)
			}
			if !yield(models, err) || err != nil {
				return
			}
		}
	}
}

func sliceSeq[T any](pages iter.Seq2[reflect.Value, error]) iter.Seq2[[]T, error] {
	return func(yield func([]T, error) bool) {
		for models, err := range pages {
			if err != nil {
				yield(nil, err)
				return
			}
			if !yield(models.Interface().([]T), nil) {
				return
			}
		}
	}
}

// oneByOne yields the models of each page of pages, one at a time.
func oneByOne[T any](pages iter.Seq2[[]T, error]) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for models, err := range pages {
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			for _, m := range models {
				if !yield(m, nil) {
					return
				}
			}
		}
	}
}

func (c *core) paginate(ctx context.Context, page pagination.Page) (reflect.Value, int, error) {
	return c.query.PaginateRaw(c.context(ctx), page, c.schema.element, c.page)
}

func (c *core) simplePaginate(ctx context.Context, page pagination.Page) (reflect.Value, error) {
	return c.query.SimplePaginateRaw(c.context(ctx), page, c.page)
}

func (c *core) cursorPaginate(ctx context.Context, page pagination.Page) (reflect.Value, pagination.Page, pagination.Cursor, pagination.Cursor, error) {
	return c.query.CursorPaginateRaw(c.context(ctx), page, c.schema.element, c.page)
}

func (c *core) page(ctx context.Context, q *db.Query) (reflect.Value, error) {
	return c.with(q).getAll(ctx)
}

// Update updates values on every matching row directly in the database without
// loading models, running hooks, or dispatching events, and returns the number
// of affected rows. If T has an UpdatedAt field and values does not include
// updated_at, Update sets updated_at automatically.
func (b *Builder[T]) Update(ctx context.Context, values db.Values) (int64, error) {
	return (*core)(b).update(ctx, values)
}

func (c *core) update(ctx context.Context, values db.Values) (int64, error) {
	ctx = c.context(ctx)
	values = resolveValues(values)
	if len(values) == 0 {
		return 0, nil
	}
	values, err := c.schema.encrypting(c.schema.touched(ctx, values))
	if err != nil {
		return 0, err
	}

	return c.query.Update(ctx, values)
}

// Increment atomically adds by to column on every matching row directly in the
// database and returns the number of affected rows:
//
//	model.Query[Post]().Where("user_id", "=", user.ID).Increment(ctx, "votes", 1)
//
// Like [Builder.Update], Increment updates updated_at automatically when T has
// an UpdatedAt field and does not run hooks or dispatch events.
func (b *Builder[T]) Increment(ctx context.Context, column string, by int64) (int64, error) {
	return (*core)(b).increment(ctx, column, by)
}

// Decrement atomically subtracts by from column on every matching row directly
// in the database and returns the number of affected rows.
func (b *Builder[T]) Decrement(ctx context.Context, column string, by int64) (int64, error) {
	return (*core)(b).increment(ctx, column, -by)
}

func (c *core) increment(ctx context.Context, column string, by int64) (int64, error) {
	return c.update(ctx, db.Values{column: adding(c.context(ctx), column, by)})
}

// Delete removes every matching row directly in the database without loading
// models, running hooks, or dispatching events, and returns the number of
// deleted rows.
func (b *Builder[T]) Delete(ctx context.Context) (int64, error) {
	return (*core)(b).delete(ctx)
}

func (c *core) delete(ctx context.Context) (int64, error) {
	return c.query.Delete(c.context(ctx))
}

// touched checks the columns of values and returns them with updated_at
// set, when the model has it and values doesn't. An embedded value sets
// the columns it spans.
func (s *schema) touched(ctx context.Context, values db.Values) db.Values {
	values = s.expand(values)
	for column := range values {
		s.field(jsonColumn(column))
	}
	if s.updatedAt == nil {
		return values
	}
	if _, ok := values[s.updatedAt.Column]; ok {
		return values
	}

	touched := maps.Clone(values)
	touched[s.updatedAt.Column] = stampTime(ctx)

	return touched
}
