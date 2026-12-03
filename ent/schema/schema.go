// Package schema defines the database tables; run `go generate ./ent` after changing it.
package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// hideEdges keeps ent's "edges" object out of JSON; the API lays out relations itself.
func hideEdges() []schema.Annotation {
	return []schema.Annotation{edge.Annotation{StructTag: `json:"-"`}}
}

func id() ent.Field { return field.Int64("id") }

func optionalString(name string) ent.Field { return field.String(name).Optional().Nillable() }

// timestamp is filled by the database too, so that plain SQL inserts (test.sql) work.
func timestamp(name string) ent.Field {
	return field.Time(name).Default(now).Annotations(entsql.Default("CURRENT_TIMESTAMP"))
}

func now() time.Time { return time.Now().UTC() }

func deletedAt() ent.Field { return field.Time("deleted_at").Optional().Nillable() }

// hasMany is the "many" side of a lookup relation.
func hasMany(name string, t any) []ent.Edge { return []ent.Edge{edge.To(name, t)} }

// belongsTo is the "one" side, stored in the given foreign key field.
func belongsTo(name string, t any, ref, column string, required bool) ent.Edge {
	e := edge.From(name, t).Ref(ref).Field(column).Unique()
	if required {
		e.Required()
	}
	return e
}

// Organizer is an institute, school, company, or program.
type Organizer struct{ ent.Schema }

func (Organizer) Annotations() []schema.Annotation { return hideEdges() }

func (Organizer) Fields() []ent.Field {
	return []ent.Field{
		id(),
		field.String("name").Unique(),
		optionalString("website"),
		timestamp("created_at"),
		timestamp("updated_at"),
		deletedAt(),
	}
}

func (Organizer) Edges() []ent.Edge {
	return []ent.Edge{edge.To("activities", Activity.Type), edge.To("editors", PageEditor.Type)}
}

// TargetGroup is the primary educational level (CSV: Doelgroep).
type TargetGroup struct{ ent.Schema }

func (TargetGroup) Annotations() []schema.Annotation { return hideEdges() }
func (TargetGroup) Fields() []ent.Field              { return []ent.Field{id(), field.String("name").Unique()} }
func (TargetGroup) Edges() []ent.Edge {
	return []ent.Edge{edge.To("activities", Activity.Type), edge.To("sub_target_groups", SubTargetGroup.Type)}
}

// SubTargetGroup is a specific track or age bracket (CSV: subdoelgroep).
type SubTargetGroup struct{ ent.Schema }

func (SubTargetGroup) Annotations() []schema.Annotation { return hideEdges() }

func (SubTargetGroup) Fields() []ent.Field {
	return []ent.Field{id(), field.Int64("target_group_id").Optional().Nillable(), field.String("name").Unique()}
}

func (SubTargetGroup) Edges() []ent.Edge {
	return []ent.Edge{
		belongsTo("target_group", TargetGroup.Type, "sub_target_groups", "target_group_id", false),
		edge.To("activities", Activity.Type),
	}
}

// Theme is the subject domain (CSV: Thema).
type Theme struct{ ent.Schema }

func (Theme) Annotations() []schema.Annotation { return hideEdges() }
func (Theme) Fields() []ent.Field              { return []ent.Field{id(), field.String("name").Unique()} }
func (Theme) Edges() []ent.Edge                { return hasMany("activities", Activity.Type) }

// FormatType is the delivery method (CSV: toepassing).
type FormatType struct{ ent.Schema }

func (FormatType) Annotations() []schema.Annotation { return hideEdges() }
func (FormatType) Fields() []ent.Field              { return []ent.Field{id(), field.String("name").Unique()} }
func (FormatType) Edges() []ent.Edge                { return hasMany("activities", Activity.Type) }

// DurationBucket is a standardized time bracket (CSV: duur).
type DurationBucket struct{ ent.Schema }

func (DurationBucket) Annotations() []schema.Annotation { return hideEdges() }

func (DurationBucket) Fields() []ent.Field {
	return []ent.Field{
		id(),
		field.String("label").Unique(),
		field.Int("min_minutes").Optional().Nillable(),
		field.Int("max_minutes").Optional().Nillable(),
	}
}

func (DurationBucket) Edges() []ent.Edge { return hasMany("activities", Activity.Type) }

// Activity is a menu card entry from the inventory.
type Activity struct{ ent.Schema }

func (Activity) Annotations() []schema.Annotation { return hideEdges() }

func (Activity) Fields() []ent.Field {
	return []ent.Field{
		id(),
		field.String("card_code").Unique(),
		field.String("title"),
		field.Text("description"),
		field.Text("requirements").Optional().Nillable(),
		field.Text("prerequisites").Optional().Nillable(),
		field.String("language_code").Default("nl"),
		optionalString("url"),
		// public contact person at the organization (nil when private)
		optionalString("contact_person"),
		optionalString("contact_email"),
		field.Int64("organizer_id").Optional().Nillable(),
		field.Int64("target_group_id"),
		field.Int64("sub_target_group_id").Optional().Nillable(),
		field.Int64("theme_id"),
		field.Int64("format_type_id"),
		field.Int64("duration_bucket_id").Optional().Nillable(),
		timestamp("created_at"),
		field.Time("updated_at").Default(now).UpdateDefault(now).Annotations(entsql.Default("CURRENT_TIMESTAMP")),
		deletedAt(),
	}
}

func (Activity) Edges() []ent.Edge {
	return []ent.Edge{
		belongsTo("organizer", Organizer.Type, "activities", "organizer_id", false),
		belongsTo("target_group", TargetGroup.Type, "activities", "target_group_id", true),
		belongsTo("sub_target_group", SubTargetGroup.Type, "activities", "sub_target_group_id", false),
		belongsTo("theme", Theme.Type, "activities", "theme_id", true),
		belongsTo("format_type", FormatType.Type, "activities", "format_type_id", true),
		belongsTo("duration_bucket", DurationBucket.Type, "activities", "duration_bucket_id", false),
	}
}

// PageEditor can change the activities of one organizer.
type PageEditor struct{ ent.Schema }

func (PageEditor) Annotations() []schema.Annotation { return hideEdges() }

func (PageEditor) Fields() []ent.Field {
	return []ent.Field{
		id(),
		field.String("email").Unique(),
		field.String("password_hash").Sensitive(),
		field.Int64("organizer_id"),
		timestamp("created_at"),
	}
}

func (PageEditor) Edges() []ent.Edge {
	return []ent.Edge{
		belongsTo("organizer", Organizer.Type, "editors", "organizer_id", true),
		edge.To("sessions", Session.Type),
	}
}

// Session is a login. Only the hash of the token is stored.
type Session struct{ ent.Schema }

func (Session) Annotations() []schema.Annotation { return hideEdges() }

func (Session) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").StorageKey("token_hash"),
		field.Int64("editor_id"),
		field.Time("expires_at"),
	}
}

func (Session) Edges() []ent.Edge {
	return []ent.Edge{belongsTo("editor", PageEditor.Type, "sessions", "editor_id", true)}
}
