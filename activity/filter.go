package activity

import (
	"greenport/ent/activity"
	"greenport/ent/predicate"
)

type ListFilter struct {
	TargetGroupIDs    []int64
	ThemeIDs          []int64
	FormatTypeIDs     []int64
	DurationBucketIDs []int64
	OrganizerIDs      []int64
	Search            string

	Limit  int
	Offset int
}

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
		out = append(out, activity.Or(activity.TitleContains(f.Search), activity.DescriptionContains(f.Search)))
	}

	return out
}
