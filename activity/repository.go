package activity

import (
	"context"
	"fmt"
	"strings"

	"github.com/uptrace/bun"
)

// ListFilter holds optional query filters and paging passed from the HTTP handler.
type ListFilter struct {
	TargetGroupID    *int64
	ThemeID          *int64
	FormatTypeID     *int64
	DurationBucketID *int64
	OrganizerID      *int64
	Search           string

	// Limit/Offset apply to List only (0 limit = no limit). Facets ignore them.
	Limit  int
	Offset int
}

// Facets holds, per filter dimension, every possible value with the number of
// activities it would match given the *other* active filters.
type Facets struct {
	TargetGroups    []FacetValue `json:"target_groups"`
	Themes          []FacetValue `json:"themes"`
	FormatTypes     []FacetValue `json:"format_types"`
	DurationBuckets []FacetValue `json:"duration_buckets"`
	Organizers      []FacetValue `json:"organizers"`
}

type FacetValue struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// Repository defines the data access contract for activities.
type Repository interface {
	// List returns one page of activities plus the total number matching the filter.
	List(ctx context.Context, filter ListFilter) ([]Activity, int, error)
	Facets(ctx context.Context, filter ListFilter) (*Facets, error)
	GetByID(ctx context.Context, id int64) (*Activity, error)
	Create(ctx context.Context, act *Activity) error
}

// bunRepository is the concrete Bun ORM implementation of Repository.
type bunRepository struct {
	db *bun.DB
}

// NewRepository returns a Bun-backed Repository.
func NewRepository(db *bun.DB) Repository {
	return &bunRepository{db: db}
}

// cond is one WHERE fragment on the activities table (alias "act").
type cond struct {
	sql  string
	args []any
}

// conditions turns the filter into WHERE fragments. skip names an activity column
// (e.g. "theme_id") to leave out, which is how facet counts ignore their own dimension.
func (f ListFilter) conditions(skip string) []cond {
	var out []cond
	for _, d := range []struct {
		col string
		val *int64
	}{
		{"target_group_id", f.TargetGroupID},
		{"theme_id", f.ThemeID},
		{"format_type_id", f.FormatTypeID},
		{"duration_bucket_id", f.DurationBucketID},
		{"organizer_id", f.OrganizerID},
	} {
		if d.val != nil && d.col != skip {
			out = append(out, cond{"act." + d.col + " = ?", []any{*d.val}})
		}
	}
	if f.Search != "" {
		// SQLite LIKE is case-insensitive for ASCII; escape the wildcards in user input.
		esc := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(f.Search)
		p := "%" + esc + "%"
		out = append(out, cond{`(act.title LIKE ? ESCAPE '\' OR act.description LIKE ? ESCAPE '\')`, []any{p, p}})
	}
	return out
}

func (r *bunRepository) List(ctx context.Context, f ListFilter) ([]Activity, int, error) {
	var activities []Activity

	q := r.db.NewSelect().
		Model(&activities).
		Relation("Organizer").
		Relation("TargetGroup").
		Relation("SubTargetGroup").
		Relation("Theme").
		Relation("FormatType").
		Relation("DurationBucket").
		Order("act.title ASC", "act.id ASC")

	for _, c := range f.conditions("") {
		q = q.Where(c.sql, c.args...)
	}
	if f.Limit > 0 {
		q = q.Limit(int64(f.Limit)).Offset(int64(f.Offset))
	}

	total, err := q.ScanAndCount(ctx)
	return activities, int(total), err
}

func (r *bunRepository) Facets(ctx context.Context, f ListFilter) (*Facets, error) {
	var (
		out Facets
		err error
	)
	// table, label column, activity FK column, extra lookup WHERE, ORDER BY
	if out.TargetGroups, err = r.facet(ctx, f, "target_groups", "name", "target_group_id", "", "lk.name"); err != nil {
		return nil, err
	}
	if out.Themes, err = r.facet(ctx, f, "themes", "name", "theme_id", "", "lk.name"); err != nil {
		return nil, err
	}
	if out.FormatTypes, err = r.facet(ctx, f, "format_types", "name", "format_type_id", "", "lk.name"); err != nil {
		return nil, err
	}
	if out.DurationBuckets, err = r.facet(ctx, f, "duration_buckets", "label", "duration_bucket_id", "", "lk.min_minutes"); err != nil {
		return nil, err
	}
	if out.Organizers, err = r.facet(ctx, f, "organizers", "name", "organizer_id", "lk.deleted_at IS NULL", "lk.name"); err != nil {
		return nil, err
	}
	return &out, nil
}

// facet counts activities per lookup value, applying every filter except its own.
// All identifiers come from the constant call sites above; user input only enters as bound args.
func (r *bunRepository) facet(ctx context.Context, f ListFilter, table, labelCol, fk, lookupWhere, orderBy string) ([]FacetValue, error) {
	on := "act." + fk + " = lk.id AND act.deleted_at IS NULL"
	var args []any
	for _, c := range f.conditions(fk) {
		on += " AND " + c.sql
		args = append(args, c.args...)
	}
	where := ""
	if lookupWhere != "" {
		where = "WHERE " + lookupWhere
	}
	query := fmt.Sprintf(
		"SELECT lk.id AS id, lk.%s AS name, COUNT(act.id) AS count FROM %s AS lk LEFT JOIN activities AS act ON %s %s GROUP BY lk.id ORDER BY %s",
		labelCol, table, on, where, orderBy,
	)

	var out []FacetValue
	if err := r.db.NewRaw(query, args...).Scan(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *bunRepository) GetByID(ctx context.Context, id int64) (*Activity, error) {
	act := new(Activity)

	err := r.db.NewSelect().
		Model(act).
		Relation("Organizer").
		Relation("TargetGroup").
		Relation("SubTargetGroup").
		Relation("Theme").
		Relation("FormatType").
		Relation("DurationBucket").
		Where("act.id = ?", id).
		Scan(ctx)

	if err != nil {
		return nil, err
	}
	return act, nil
}

func (r *bunRepository) Create(ctx context.Context, act *Activity) error {
	_, err := r.db.NewInsert().Model(act).Exec(ctx)
	return err
}
