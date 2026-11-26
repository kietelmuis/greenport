package activity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/uptrace/bun"
)

// ListFilter holds optional query filters and paging passed from the HTTP handler.
// Each ID list matches activities with any of its values; empty means no filter.
type ListFilter struct {
	TargetGroupIDs    []int64
	ThemeIDs          []int64
	FormatTypeIDs     []int64
	DurationBucketIDs []int64
	OrganizerIDs      []int64
	Search            string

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
	SubTargetGroups []FacetValue `json:"sub_target_groups"`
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
	// Related returns up to limit other activities for the same school level and language,
	// ranked by how many other tags they share with act.
	Related(ctx context.Context, act *Activity, limit int) ([]Activity, error)
	Create(ctx context.Context, act *Activity) error
	// Update overwrites the editable fields of an existing activity and returns it.
	// It returns sql.ErrNoRows when no live activity has that id, or when the activity belongs to another organizer than organizerID.
	Update(ctx context.Context, id int64, in ActivityInput, organizerID int64) (*Activity, error)
}

// ActivityInput holds the fields an editor may change. card_code and id are not editable.
type ActivityInput struct {
	Title            string  `json:"title"`
	Description      string  `json:"description"`
	Requirements     *string `json:"requirements"`
	Prerequisites    *string `json:"prerequisites"`
	LanguageCode     string  `json:"language_code"`
	URL              *string `json:"url"`
	ContactPerson    *string `json:"contact_person"`
	ContactEmail     *string `json:"contact_email"`
	OrganizerID      *int64  `json:"organizer_id"`
	TargetGroupID    int64   `json:"target_group_id"`
	SubTargetGroupID *int64  `json:"sub_target_group_id"`
	ThemeID          int64   `json:"theme_id"`
	FormatTypeID     int64   `json:"format_type_id"`
	DurationBucketID *int64  `json:"duration_bucket_id"`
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
		col  string
		vals []int64
	}{
		{"target_group_id", f.TargetGroupIDs},
		{"theme_id", f.ThemeIDs},
		{"format_type_id", f.FormatTypeIDs},
		{"duration_bucket_id", f.DurationBucketIDs},
		{"organizer_id", f.OrganizerIDs},
	} {
		if len(d.vals) > 0 && d.col != skip {
			out = append(out, cond{"act." + d.col + " IN (?)", []any{bun.In(d.vals)}})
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
	for i := range activities {
		activities[i].fillSummary()
	}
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
	if out.SubTargetGroups, err = r.facet(ctx, f, "sub_target_groups", "name", "sub_target_group_id", "", "lk.name"); err != nil {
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
	act.fillSummary()
	return act, nil
}

func (r *bunRepository) Related(ctx context.Context, act *Activity, limit int) ([]Activity, error) {
	// one point per shared tag; a NULL comparison falls to ELSE 0
	const score = `(CASE WHEN act.sub_target_group_id = ? THEN 1 ELSE 0 END
		+ CASE WHEN act.theme_id = ? THEN 1 ELSE 0 END
		+ CASE WHEN act.format_type_id = ? THEN 1 ELSE 0 END)`
	args := []any{act.SubTargetGroupID, act.ThemeID, act.FormatTypeID}

	var out []Activity
	err := r.db.NewSelect().
		Model(&out).
		Relation("Organizer").
		Relation("TargetGroup").
		Relation("SubTargetGroup").
		Relation("Theme").
		Relation("FormatType").
		Relation("DurationBucket").
		Where("act.id != ?", act.ID).
		// a recommendation must suit the same students: same school level, same language
		Where("act.target_group_id = ?", act.TargetGroupID).
		Where("act.language_code = ?", act.LanguageCode).
		OrderExpr(score+" DESC", args...).
		Order("act.title ASC", "act.id ASC").
		Limit(int64(limit)).
		Scan(ctx)
	return out, err
}

func (r *bunRepository) Create(ctx context.Context, act *Activity) error {
	_, err := r.db.NewInsert().Model(act).Exec(ctx)
	return err
}

// ErrUnknownReference means an input points at a lookup row that does not exist (or was soft-deleted).
var ErrUnknownReference = errors.New("unknown reference")

// checkRef returns ErrUnknownReference when no row with that id exists in table.
// live additionally requires the row to be not soft-deleted.
func (r *bunRepository) checkRef(ctx context.Context, table string, id int64, live bool) error {
	q := r.db.NewSelect().TableExpr(table).Where("id = ?", id)
	if live {
		q = q.Where("deleted_at IS NULL")
	}
	n, err := q.Count(ctx)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrUnknownReference
	}
	return nil
}

func (r *bunRepository) Update(ctx context.Context, id int64, in ActivityInput, organizerID int64) (*Activity, error) {
	// SQLite foreign keys are not enforced on this connection, so check references here.
	required := []struct {
		table string
		id    int64
	}{
		{"target_groups", in.TargetGroupID},
		{"themes", in.ThemeID},
		{"format_types", in.FormatTypeID},
	}
	for _, ref := range required {
		if err := r.checkRef(ctx, ref.table, ref.id, false); err != nil {
			return nil, err
		}
	}
	optional := []struct {
		table string
		id    *int64
		live  bool
	}{
		{"sub_target_groups", in.SubTargetGroupID, false},
		{"duration_buckets", in.DurationBucketID, false},
		{"organizers", in.OrganizerID, true},
	}
	for _, ref := range optional {
		if ref.id == nil {
			continue
		}
		if err := r.checkRef(ctx, ref.table, *ref.id, ref.live); err != nil {
			return nil, err
		}
	}

	act := &Activity{
		ID:               id,
		Title:            in.Title,
		Description:      in.Description,
		Requirements:     in.Requirements,
		Prerequisites:    in.Prerequisites,
		LanguageCode:     in.LanguageCode,
		URL:              in.URL,
		ContactPerson:    in.ContactPerson,
		ContactEmail:     in.ContactEmail,
		OrganizerID:      in.OrganizerID,
		TargetGroupID:    in.TargetGroupID,
		SubTargetGroupID: in.SubTargetGroupID,
		ThemeID:          in.ThemeID,
		FormatTypeID:     in.FormatTypeID,
		DurationBucketID: in.DurationBucketID,
		UpdatedAt:        time.Now().UTC(),
	}

	q := r.db.NewUpdate().
		Model(act).
		Column(
			"title", "description", "requirements", "prerequisites", "language_code",
			"url", "contact_person", "contact_email", "organizer_id",
			"target_group_id", "sub_target_group_id", "theme_id", "format_type_id",
			"duration_bucket_id", "updated_at",
		).
		WherePK().
		Where("deleted_at IS NULL").
		Where("organizer_id = ?", organizerID)
	res, err := q.Exec(ctx)
	if err != nil {
		return nil, err
	}
	if n, err := res.RowsAffected(); err != nil {
		return nil, err
	} else if n == 0 {
		return nil, sql.ErrNoRows
	}

	return r.GetByID(ctx, id)
}
