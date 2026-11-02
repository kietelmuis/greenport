package activity

import (
	"context"

	"github.com/uptrace/bun"
)

// ListFilter holds optional query filters passed from the HTTP handler.
type ListFilter struct {
	TargetGroupID *int64
	ThemeID       *int64
	FormatTypeID  *int64
	OrganizerID   *int64
	Search        string
}

// Repository defines the data access contract for activities.
type Repository interface {
	List(ctx context.Context, filter ListFilter) ([]Activity, error)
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

func (r *bunRepository) List(ctx context.Context, f ListFilter) ([]Activity, error) {
	var activities []Activity

	q := r.db.NewSelect().
		Model(&activities).
		Relation("Organizer").
		Relation("TargetGroup").
		Relation("SubTargetGroup").
		Relation("Theme").
		Relation("FormatType").
		Relation("DurationBucket").
		Order("act.title ASC")

	if f.TargetGroupID != nil {
		q = q.Where("act.target_group_id = ?", *f.TargetGroupID)
	}
	if f.ThemeID != nil {
		q = q.Where("act.theme_id = ?", *f.ThemeID)
	}
	if f.FormatTypeID != nil {
		q = q.Where("act.format_type_id = ?", *f.FormatTypeID)
	}
	if f.OrganizerID != nil {
		q = q.Where("act.organizer_id = ?", *f.OrganizerID)
	}
	if f.Search != "" {
		pattern := "%" + f.Search + "%"
		q = q.Where("(act.title ILIKE ? OR act.description ILIKE ?)", pattern, pattern)
	}

	err := q.Scan(ctx)
	return activities, err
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
