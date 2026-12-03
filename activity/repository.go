package activity

import (
	"cmp"
	"context"
	"errors"
	"slices"

	"greenport/ent"
	"greenport/ent/activity"
	"greenport/ent/organizer"
	"greenport/ent/subtargetgroup"
)

// Repository is the ent-backed data access for activities.
type Repository struct {
	db *ent.Client
}

func NewRepository(db *ent.Client) *Repository {
	return &Repository{db: db}
}

// withRelations loads all related rows along with the activities.
func withRelations(q *ent.ActivityQuery) *ent.ActivityQuery {
	return q.
		WithOrganizer(func(o *ent.OrganizerQuery) { o.Where(organizer.DeletedAtIsNil()) }).
		WithTargetGroup().
		WithSubTargetGroup().
		WithTheme().
		WithFormatType().
		WithDurationBucket()
}

// List returns one page of activities plus the total number matching the filter.
func (r *Repository) List(ctx context.Context, f ListFilter) ([]Activity, int, error) {
	q := r.db.Activity.Query().Where(f.predicates("")...)
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	q = withRelations(q).Order(ent.Asc(activity.FieldTitle, activity.FieldID))
	if f.Limit > 0 {
		q.Limit(f.Limit).Offset(f.Offset)
	}
	rows, err := q.All(ctx)
	if err != nil {
		return nil, 0, err
	}
	return views(rows), total, nil
}

// GetByID returns a live activity; ent.IsNotFound reports whether there is none.
func (r *Repository) GetByID(ctx context.Context, id int64) (*Activity, error) {
	row, err := withRelations(r.db.Activity.Query()).
		Where(activity.ID(id), activity.DeletedAtIsNil()).
		Only(ctx)
	if err != nil {
		return nil, err
	}
	out := view(row)
	return &out, nil
}

// Related returns up to limit other activities for the same school level and language,
// ranked by how many other tags they share with act.
func (r *Repository) Related(ctx context.Context, act *Activity, limit int) ([]Activity, error) {
	rows, err := withRelations(r.db.Activity.Query()).
		Where(
			activity.DeletedAtIsNil(),
			activity.IDNEQ(act.ID),
			activity.TargetGroupID(act.TargetGroupID),
			activity.LanguageCode(act.LanguageCode),
		).
		Order(ent.Asc(activity.FieldTitle, activity.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	score := func(a *ent.Activity) (n int) {
		if a.SubTargetGroupID != nil && act.SubTargetGroupID != nil && *a.SubTargetGroupID == *act.SubTargetGroupID {
			n++
		}
		if a.ThemeID == act.ThemeID {
			n++
		}
		if a.FormatTypeID == act.FormatTypeID {
			n++
		}
		return n
	}
	// stable, so equal scores keep the title order
	slices.SortStableFunc(rows, func(a, b *ent.Activity) int { return cmp.Compare(score(b), score(a)) })
	return views(rows[:min(limit, len(rows))]), nil
}

// ErrUnknownReference means an input points at a lookup row that does not exist (or was soft-deleted).
var ErrUnknownReference = errors.New("unknown reference")

// checkRefs returns ErrUnknownReference when the input points at a missing lookup row.
// The tables have no foreign key constraints, so this is checked here.
func (r *Repository) checkRefs(ctx context.Context, in *ent.Activity) error {
	checks := []func() (bool, error){
		func() (bool, error) { return exists(r.db.TargetGroup.Get(ctx, in.TargetGroupID)) },
		func() (bool, error) { return exists(r.db.Theme.Get(ctx, in.ThemeID)) },
		func() (bool, error) { return exists(r.db.FormatType.Get(ctx, in.FormatTypeID)) },
	}
	if id := in.SubTargetGroupID; id != nil {
		checks = append(checks, func() (bool, error) {
			return r.db.SubTargetGroup.Query().Where(subtargetgroup.ID(*id)).Exist(ctx)
		})
	}
	if id := in.DurationBucketID; id != nil {
		checks = append(checks, func() (bool, error) { return exists(r.db.DurationBucket.Get(ctx, *id)) })
	}
	if id := in.OrganizerID; id != nil {
		checks = append(checks, func() (bool, error) {
			return r.db.Organizer.Query().Where(organizer.ID(*id), organizer.DeletedAtIsNil()).Exist(ctx)
		})
	}
	for _, check := range checks {
		if ok, err := check(); err != nil {
			return err
		} else if !ok {
			return ErrUnknownReference
		}
	}
	return nil
}

// exists turns the result of a Get into a yes or no.
func exists[T any](_ T, err error) (bool, error) {
	if ent.IsNotFound(err) {
		return false, nil
	}
	return err == nil, err
}

// Update overwrites the editable fields of activity in.ID and returns the stored result.
// It returns an ent not-found error when organizerID has no live activity with that id.
func (r *Repository) Update(ctx context.Context, in *ent.Activity, organizerID int64) (*Activity, error) {
	if err := r.checkRefs(ctx, in); err != nil {
		return nil, err
	}

	u := r.db.Activity.UpdateOneID(in.ID).
		Where(activity.DeletedAtIsNil(), activity.OrganizerID(organizerID)).
		SetTitle(in.Title).
		SetDescription(in.Description).
		SetLanguageCode(in.LanguageCode).
		SetTargetGroupID(in.TargetGroupID).
		SetThemeID(in.ThemeID).
		SetFormatTypeID(in.FormatTypeID)

	// optional fields: a missing value clears the column
	setOptional(in.Requirements, u.SetRequirements, u.ClearRequirements)
	setOptional(in.Prerequisites, u.SetPrerequisites, u.ClearPrerequisites)
	setOptional(in.URL, u.SetURL, u.ClearURL)
	setOptional(in.ContactPerson, u.SetContactPerson, u.ClearContactPerson)
	setOptional(in.ContactEmail, u.SetContactEmail, u.ClearContactEmail)
	setOptional(in.OrganizerID, u.SetOrganizerID, u.ClearOrganizer)
	setOptional(in.SubTargetGroupID, u.SetSubTargetGroupID, u.ClearSubTargetGroup)
	setOptional(in.DurationBucketID, u.SetDurationBucketID, u.ClearDurationBucket)

	if err := u.Exec(ctx); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, in.ID)
}

func setOptional[T any](v *T, set func(T) *ent.ActivityUpdateOne, clear func() *ent.ActivityUpdateOne) {
	if v == nil {
		clear()
	} else {
		set(*v)
	}
}
