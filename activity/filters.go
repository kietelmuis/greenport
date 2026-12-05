package activity

import (
	"cmp"

	"greenport/db"

	"gorm.io/gorm"
)

type filterOption struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// filterOptions lists every filter option with the number of activities it would match,
// given the other active filters.
func filterOptions(query *gorm.DB, filters searchFilters) (map[string][]filterOption, error) {
	categories := []struct {
		key, column, order string
		model              any
	}{
		{"target_groups", "target_group_id", "name", &db.TargetGroup{}},
		{"sub_target_groups", "sub_target_group_id", "name", &db.SubTargetGroup{}},
		{"themes", "theme_id", "name", &db.Theme{}},
		{"format_types", "format_type_id", "name", &db.FormatType{}},
		{"duration_buckets", "duration_bucket_id", "min_minutes", &db.DurationBucket{}},
		{"organizers", "organizer_id", "name", &db.Organizer{}},
	}

	options := map[string][]filterOption{}

	for _, category := range categories {
		// Duration buckets have a label where the other categories have a name.
		var rows []struct {
			ID          int64
			Name, Label string
		}

		if err := query.Model(category.model).Order(category.order).Scan(&rows).Error; err != nil {
			return nil, err
		}

		var matches []int64

		err := query.Model(&db.Activity{}).
			Scopes(filters.where(category.column)).
			Not(map[string]any{category.column: nil}).
			Pluck(category.column, &matches).Error
		if err != nil {
			return nil, err
		}

		countByID := map[int64]int{}
		for _, id := range matches {
			countByID[id]++
		}

		choices := []filterOption{}
		for _, row := range rows {
			choices = append(choices, filterOption{ID: row.ID, Name: cmp.Or(row.Name, row.Label), Count: countByID[row.ID]})
		}

		options[category.key] = choices
	}

	return options, nil
}
