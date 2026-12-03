package activity

import (
	"greenport/ent/activity"
	"greenport/ent/predicate"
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

// predicates selects the live activities matching the filter. skip names a column to
// leave out, which is how facet counts ignore their own dimension.
func (f ListFilter) predicates(skip string) []predicate.Activity {
	out := []predicate.Activity{activity.DeletedAtIsNil()}
	add := func(column string, ids []int64, in func(...int64) predicate.Activity) {
		if len(ids) > 0 && column != skip {
			out = append(out, in(ids...))
		}
	}
	add(activity.FieldTargetGroupID, f.TargetGroupIDs, activity.TargetGroupIDIn)
	add(activity.FieldThemeID, f.ThemeIDs, activity.ThemeIDIn)
	add(activity.FieldFormatTypeID, f.FormatTypeIDs, activity.FormatTypeIDIn)
	add(activity.FieldDurationBucketID, f.DurationBucketIDs, activity.DurationBucketIDIn)
	add(activity.FieldOrganizerID, f.OrganizerIDs, activity.OrganizerIDIn)
	if f.Search != "" {
		// LIKE, which SQLite matches case-insensitively for ASCII
		out = append(out, activity.Or(activity.TitleContains(f.Search), activity.DescriptionContains(f.Search)))
	}
	return out
}
