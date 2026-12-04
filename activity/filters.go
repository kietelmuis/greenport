package activity

import (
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
		key, column, name, order string
		model                    any
	}{
		{"target_groups", "target_group_id", "name", "name", &db.TargetGroup{}},
		{"sub_target_groups", "sub_target_group_id", "name", "name", &db.SubTargetGroup{}},
		{"themes", "theme_id", "name", "name", &db.Theme{}},
		{"format_types", "format_type_id", "name", "name", &db.FormatType{}},
		{"duration_buckets", "duration_bucket_id", "label", "min_minutes", &db.DurationBucket{}},
		{"organizers", "organizer_id", "name", "name", &db.Organizer{}},
	}

	options := map[string][]filterOption{}

	for _, category := range categories {
		choices := []filterOption{}
		if err := query.Model(category.model).Select("id, " + category.name + " AS name").Order(category.order).Scan(&choices).Error; err != nil {
			return nil, err
		}

		var counts []struct {
			ID    int64
			Count int
		}

		err := query.Model(&db.Activity{}).
			Scopes(filters.where(category.column)).
			Select(category.column + " AS id, COUNT(*) AS count").
			Where(category.column + " IS NOT NULL").
			Group(category.column).
			Scan(&counts).Error
		if err != nil {
			return nil, err
		}

		countByID := map[int64]int{}
		for _, count := range counts {
			countByID[count.ID] = count.Count
		}

		for i := range choices {
			choices[i].Count = countByID[choices[i].ID]
		}

		options[category.key] = choices
	}

	return options, nil
}
