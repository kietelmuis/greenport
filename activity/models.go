package activity

import (
	"strings"
	"time"

	"github.com/uptrace/bun"
)

// Organizer represents an institute, school, company, or program.
type Organizer struct {
	bun.BaseModel `bun:"table:organizers,alias:org"`

	ID        int64      `bun:"id,pk,autoincrement" json:"id"`
	Name      string     `bun:"name,notnull,unique" json:"name"`
	Website   *string    `bun:"website" json:"website,omitempty"`
	CreatedAt time.Time  `bun:"created_at,nullzero,notnull,default:current_timestamp" json:"created_at"`
	UpdatedAt time.Time  `bun:"updated_at,nullzero,notnull,default:current_timestamp" json:"updated_at"`
	DeletedAt *time.Time `bun:"deleted_at,soft_delete,nullzero" json:"deleted_at,omitempty"`
}

// TargetGroup represents the primary educational level (CSV: Doelgroep).
type TargetGroup struct {
	bun.BaseModel `bun:"table:target_groups,alias:tg"`

	ID   int64  `bun:"id,pk,autoincrement" json:"id"`
	Name string `bun:"name,notnull,unique" json:"name"`
}

// SubTargetGroup represents a specific track or age bracket (CSV: subdoelgroep).
type SubTargetGroup struct {
	bun.BaseModel `bun:"table:sub_target_groups,alias:stg"`

	ID            int64        `bun:"id,pk,autoincrement" json:"id"`
	TargetGroupID *int64       `bun:"target_group_id" json:"target_group_id,omitempty"`
	TargetGroup   *TargetGroup `bun:"rel:belongs-to,join:target_group_id=id" json:"target_group,omitempty"`
	Name          string       `bun:"name,notnull,unique" json:"name"`
}

// Theme represents the subject domain (CSV: Thema).
type Theme struct {
	bun.BaseModel `bun:"table:themes,alias:th"`

	ID   int64  `bun:"id,pk,autoincrement" json:"id"`
	Name string `bun:"name,notnull,unique" json:"name"`
}

// FormatType represents the delivery method (CSV: toepassing).
type FormatType struct {
	bun.BaseModel `bun:"table:format_types,alias:ft"`

	ID   int64  `bun:"id,pk,autoincrement" json:"id"`
	Name string `bun:"name,notnull,unique" json:"name"`
}

// DurationBucket represents standardized time brackets (CSV: duur).
type DurationBucket struct {
	bun.BaseModel `bun:"table:duration_buckets,alias:db"`

	ID         int64  `bun:"id,pk,autoincrement" json:"id"`
	Label      string `bun:"label,notnull,unique" json:"label"`
	MinMinutes *int   `bun:"min_minutes" json:"min_minutes,omitempty"`
	MaxMinutes *int   `bun:"max_minutes" json:"max_minutes,omitempty"`
}

// fillSummary sets Summary to "target group - theme - duration" from the loaded relations.
func (a *Activity) fillSummary() {
	var parts []string
	if a.TargetGroup != nil {
		parts = append(parts, a.TargetGroup.Name)
	}
	if a.Theme != nil {
		parts = append(parts, a.Theme.Name)
	}
	if a.DurationBucket != nil {
		parts = append(parts, a.DurationBucket.Label)
	}
	a.Summary = strings.Join(parts, " - ")
}

// Activity represents a normalized menu card entry from the inventory.
type Activity struct {
	bun.BaseModel `bun:"table:activities,alias:act"`

	ID            int64   `bun:"id,pk,autoincrement" json:"id"`
	CardCode      string  `bun:"card_code,notnull,unique" json:"card_code"`
	Title         string  `bun:"title,notnull" json:"title"`
	Description   string  `bun:"description,type:text,notnull" json:"description"`
	Requirements  *string `bun:"requirements,type:text" json:"requirements,omitempty"`
	Prerequisites *string `bun:"prerequisites,type:text" json:"prerequisites,omitempty"`
	LanguageCode  string  `bun:"language_code,notnull,default:'nl'" json:"language_code"`
	URL           *string `bun:"url" json:"url,omitempty"`

	// Optional public contact person at the organization (nil when private)
	ContactPerson *string `bun:"contact_person" json:"contact_person,omitempty"`
	ContactEmail  *string `bun:"contact_email" json:"contact_email,omitempty"`

	// Foreign Keys & Relations
	OrganizerID *int64     `bun:"organizer_id" json:"organizer_id,omitempty"`
	Organizer   *Organizer `bun:"rel:belongs-to,join:organizer_id=id" json:"organizer,omitempty"`

	TargetGroupID int64        `bun:"target_group_id,notnull" json:"target_group_id"`
	TargetGroup   *TargetGroup `bun:"rel:belongs-to,join:target_group_id=id" json:"target_group,omitempty"`

	SubTargetGroupID *int64          `bun:"sub_target_group_id" json:"sub_target_group_id,omitempty"`
	SubTargetGroup   *SubTargetGroup `bun:"rel:belongs-to,join:sub_target_group_id=id" json:"sub_target_group,omitempty"`

	ThemeID int64  `bun:"theme_id,notnull" json:"theme_id"`
	Theme   *Theme `bun:"rel:belongs-to,join:theme_id=id" json:"theme,omitempty"`

	FormatTypeID int64       `bun:"format_type_id,notnull" json:"format_type_id"`
	FormatType   *FormatType `bun:"rel:belongs-to,join:format_type_id=id" json:"format_type,omitempty"`

	DurationBucketID *int64          `bun:"duration_bucket_id" json:"duration_bucket_id,omitempty"`
	DurationBucket   *DurationBucket `bun:"rel:belongs-to,join:duration_bucket_id=id" json:"duration_bucket,omitempty"`

	// Summary is derived from the related rows by fillSummary, never stored.
	Summary string `bun:"-" json:"summary"`

	CreatedAt time.Time  `bun:"created_at,nullzero,notnull,default:current_timestamp" json:"created_at"`
	UpdatedAt time.Time  `bun:"updated_at,nullzero,notnull,default:current_timestamp" json:"updated_at"`
	DeletedAt *time.Time `bun:"deleted_at,soft_delete,nullzero" json:"deleted_at,omitempty"`
}
