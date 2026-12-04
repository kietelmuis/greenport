package db

import (
	"strings"
	"time"

	"gorm.io/gorm"
)

type Organizer struct {
	ID        int64          `json:"id"`
	Name      string         `json:"name" gorm:"not null;uniqueIndex"`
	Website   *string        `json:"website,omitempty"`
	CreatedAt time.Time      `json:"created_at" gorm:"not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"not null;default:CURRENT_TIMESTAMP"`
	DeletedAt gorm.DeletedAt `json:"-"`
}

type TargetGroup struct {
	ID   int64  `json:"id"`
	Name string `json:"name" gorm:"not null;uniqueIndex"`
}

type SubTargetGroup struct {
	ID            int64  `json:"id"`
	TargetGroupID *int64 `json:"target_group_id,omitempty"`
	Name          string `json:"name" gorm:"not null;uniqueIndex"`
}

type Theme struct {
	ID   int64  `json:"id"`
	Name string `json:"name" gorm:"not null;uniqueIndex"`
}

type FormatType struct {
	ID   int64  `json:"id"`
	Name string `json:"name" gorm:"not null;uniqueIndex"`
}

type DurationBucket struct {
	ID         int64  `json:"id"`
	Label      string `json:"label" gorm:"not null;uniqueIndex"`
	MinMinutes *int   `json:"min_minutes,omitempty"`
	MaxMinutes *int   `json:"max_minutes,omitempty"`
}

type Activity struct {
	ID            int64   `json:"id"`
	CardCode      string  `json:"card_code" gorm:"not null;uniqueIndex"`
	Title         string  `json:"title" gorm:"not null"`
	Description   string  `json:"description" gorm:"not null"`
	Requirements  *string `json:"requirements,omitempty"`
	Prerequisites *string `json:"prerequisites,omitempty"`
	LanguageCode  string  `json:"language_code" gorm:"not null;default:nl"`
	URL           *string `json:"url,omitempty"`
	ContactPerson *string `json:"contact_person,omitempty"`
	ContactEmail  *string `json:"contact_email,omitempty"`

	OrganizerID      *int64 `json:"organizer_id,omitempty"`
	TargetGroupID    int64  `json:"target_group_id" gorm:"not null"`
	SubTargetGroupID *int64 `json:"sub_target_group_id,omitempty"`
	ThemeID          int64  `json:"theme_id" gorm:"not null"`
	FormatTypeID     int64  `json:"format_type_id" gorm:"not null"`
	DurationBucketID *int64 `json:"duration_bucket_id,omitempty"`

	Organizer      *Organizer      `json:"organizer,omitempty"`
	TargetGroup    *TargetGroup    `json:"target_group,omitempty"`
	SubTargetGroup *SubTargetGroup `json:"sub_target_group,omitempty"`
	Theme          *Theme          `json:"theme,omitempty"`
	FormatType     *FormatType     `json:"format_type,omitempty"`
	DurationBucket *DurationBucket `json:"duration_bucket,omitempty"`

	// Summary is filled after loading, it is not a column.
	Summary string `json:"summary" gorm:"-"`

	CreatedAt time.Time      `json:"created_at" gorm:"not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"not null;default:CURRENT_TIMESTAMP"`
	DeletedAt gorm.DeletedAt `json:"-"`
}

func (activity *Activity) AfterFind(*gorm.DB) error {
	var summaryParts []string

	if activity.TargetGroup != nil {
		summaryParts = append(summaryParts, activity.TargetGroup.Name)
	}

	if activity.Theme != nil {
		summaryParts = append(summaryParts, activity.Theme.Name)
	}

	if activity.DurationBucket != nil {
		summaryParts = append(summaryParts, activity.DurationBucket.Label)
	}

	activity.Summary = strings.Join(summaryParts, " - ")

	return nil
}

type PageEditor struct {
	ID           int64
	Email        string    `gorm:"not null;uniqueIndex"`
	PasswordHash string    `gorm:"not null"`
	OrganizerID  int64     `gorm:"not null"`
	CreatedAt    time.Time `gorm:"not null;default:CURRENT_TIMESTAMP"`
}

type Session struct {
	TokenHash string    `gorm:"primaryKey"`
	EditorID  int64     `gorm:"not null"`
	ExpiresAt time.Time `gorm:"not null"`
}
