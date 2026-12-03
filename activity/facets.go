package activity

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"greenport/ent"
	"greenport/ent/activity"
	"greenport/ent/durationbucket"
	"greenport/ent/formattype"
	"greenport/ent/organizer"
	"greenport/ent/predicate"
	"greenport/ent/subtargetgroup"
	"greenport/ent/targetgroup"
	"greenport/ent/theme"
)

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

func (r *Repository) Facets(ctx context.Context, f ListFilter) (*Facets, error) {
	targetGroups, err := r.db.TargetGroup.Query().Order(ent.Asc(targetgroup.FieldName)).All(ctx)
	if err != nil {
		return nil, err
	}
	themes, err := r.db.Theme.Query().Order(ent.Asc(theme.FieldName)).All(ctx)
	if err != nil {
		return nil, err
	}
	formatTypes, err := r.db.FormatType.Query().Order(ent.Asc(formattype.FieldName)).All(ctx)
	if err != nil {
		return nil, err
	}
	durations, err := r.db.DurationBucket.Query().Order(ent.Asc(durationbucket.FieldMinMinutes)).All(ctx)
	if err != nil {
		return nil, err
	}
	organizers, err := r.db.Organizer.Query().Where(organizer.DeletedAtIsNil()).Order(ent.Asc(organizer.FieldName)).All(ctx)
	if err != nil {
		return nil, err
	}
	subTargetGroups, err := r.db.SubTargetGroup.Query().Order(ent.Asc(subtargetgroup.FieldName)).All(ctx)
	if err != nil {
		return nil, err
	}

	out := &Facets{
		TargetGroups:    facetValues(targetGroups, func(v *ent.TargetGroup) (int64, string) { return v.ID, v.Name }),
		Themes:          facetValues(themes, func(v *ent.Theme) (int64, string) { return v.ID, v.Name }),
		FormatTypes:     facetValues(formatTypes, func(v *ent.FormatType) (int64, string) { return v.ID, v.Name }),
		DurationBuckets: facetValues(durations, func(v *ent.DurationBucket) (int64, string) { return v.ID, v.Label }),
		Organizers:      facetValues(organizers, func(v *ent.Organizer) (int64, string) { return v.ID, v.Name }),
		SubTargetGroups: facetValues(subTargetGroups, func(v *ent.SubTargetGroup) (int64, string) { return v.ID, v.Name }),
	}
	for column, values := range map[string][]FacetValue{
		activity.FieldTargetGroupID:    out.TargetGroups,
		activity.FieldThemeID:          out.Themes,
		activity.FieldFormatTypeID:     out.FormatTypes,
		activity.FieldDurationBucketID: out.DurationBuckets,
		activity.FieldOrganizerID:      out.Organizers,
		activity.FieldSubTargetGroupID: out.SubTargetGroups,
	} {
		if err := r.count(ctx, f, column, values); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func facetValues[T any](rows []T, idName func(T) (int64, string)) []FacetValue {
	out := make([]FacetValue, len(rows))
	for i, row := range rows {
		out[i].ID, out[i].Name = idName(row)
	}
	return out
}

// count fills in how many activities have each value in column, applying every filter except its own.
func (r *Repository) count(ctx context.Context, f ListFilter, column string, values []FacetValue) error {
	var ids []int64
	err := r.db.Activity.Query().
		Where(f.predicates(column)...).
		Where(predicate.Activity(sql.FieldNotNull(column))).
		Select(column).
		Scan(ctx, &ids)
	if err != nil {
		return err
	}
	counts := make(map[int64]int)
	for _, id := range ids {
		counts[id]++
	}
	for i := range values {
		values[i].Count = counts[values[i].ID]
	}
	return nil
}
