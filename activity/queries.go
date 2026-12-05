package activity

import (
	"errors"
	"slices"
	"strings"

	"greenport/db"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type searchFilters struct {
	ids    map[string][]int64 // column name -> allowed values
	search string
}

// where adds the filter conditions to a query, leaving out the column named by skip.
// Values within a column are alternatives; different columns must all match.
func (filters searchFilters) where(skip string) func(*gorm.DB) *gorm.DB {
	return func(query *gorm.DB) *gorm.DB {
		for column, ids := range filters.ids {
			if len(ids) > 0 && column != skip {
				query = query.Where(map[string]any{column: ids})
			}
		}

		if filters.search != "" {
			// Keep activities whose title or description contains the search text.
			pattern := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(filters.search) + "%"
			query = query.Where(`title LIKE ? ESCAPE '\' OR description LIKE ? ESCAPE '\'`, pattern, pattern)
		}

		return query
	}
}

// withRelations also loads the linked rows, such as the theme and organizer.
func withRelations(query *gorm.DB) *gorm.DB {
	return query.Preload(clause.Associations)
}

// list returns one page of matching activities sorted by title,
// and the number of matches across all pages.
func list(query *gorm.DB, filters searchFilters, limit, offset int) ([]db.Activity, int64, error) {
	var total int64
	if err := query.Model(&db.Activity{}).Scopes(filters.where("")).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	items := []db.Activity{}
	err := query.Scopes(withRelations, filters.where("")).
		Order("title, id").
		Limit(limit).
		Offset(offset).
		Find(&items).Error

	return items, total, err
}

// get returns one activity, or gorm.ErrRecordNotFound.
func get(query *gorm.DB, id int64) (db.Activity, error) {
	var activity db.Activity
	err := query.Scopes(withRelations).Take(&activity, id).Error

	return activity, err
}

// related returns activities for the same target group and language, most shared tags first.
func related(query *gorm.DB, activity db.Activity, limit int) ([]db.Activity, error) {
	items := []db.Activity{}
	err := query.Scopes(withRelations).
		Where(map[string]any{
			"target_group_id": activity.TargetGroupID,
			"language_code":   activity.LanguageCode,
		}).
		Not(map[string]any{"id": activity.ID}).
		Order("title, id").
		Find(&items).Error

	slices.SortStableFunc(items, func(first, second db.Activity) int {
		return sharedTags(activity, second) - sharedTags(activity, first)
	})

	return items[:min(limit, len(items))], err
}

// sharedTags counts the sub target group, theme and format type two activities have in common.
func sharedTags(first, second db.Activity) int {
	count := 0

	if first.SubTargetGroupID != nil && second.SubTargetGroupID != nil && *first.SubTargetGroupID == *second.SubTargetGroupID {
		count++
	}

	if first.ThemeID == second.ThemeID {
		count++
	}

	if first.FormatTypeID == second.FormatTypeID {
		count++
	}

	return count
}

var errUnknownReference = errors.New("unknown reference")

// checkReferences makes sure every linked ID exists, because the database does not enforce it.
func checkReferences(query *gorm.DB, activity db.Activity) error {
	references := []struct {
		model any
		id    *int64
	}{
		{&db.TargetGroup{}, &activity.TargetGroupID},
		{&db.Theme{}, &activity.ThemeID},
		{&db.FormatType{}, &activity.FormatTypeID},
		{&db.SubTargetGroup{}, activity.SubTargetGroupID},
		{&db.DurationBucket{}, activity.DurationBucketID},
	}

	for _, reference := range references {
		if reference.id == nil {
			continue
		}

		var count int64
		if err := query.Model(reference.model).Where(map[string]any{"id": *reference.id}).Count(&count).Error; err != nil {
			return err
		}

		if count == 0 {
			return errUnknownReference
		}
	}

	return nil
}

// update saves the editable fields of an activity owned by organizerID.
// It returns gorm.ErrRecordNotFound if there is no such activity for that organizer.
func update(query *gorm.DB, activity db.Activity, organizerID int64) error {
	if err := checkReferences(query, activity); err != nil {
		return err
	}

	result := query.Model(&db.Activity{}).
		Where(map[string]any{"id": activity.ID, "organizer_id": organizerID}).
		Select(
			"title", "description", "requirements", "prerequisites", "language_code",
			"url", "contact_person", "contact_email", "organizer_id", "target_group_id",
			"sub_target_group_id", "theme_id", "format_type_id", "duration_bucket_id", "updated_at",
		).
		Omit(clause.Associations).
		Updates(&activity)

	if result.Error == nil && result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return result.Error
}
