package activity

import (
	"strings"

	"greenport/ent"
)

// Activity is the API shape of an activity: its columns, the related rows and a summary.
// The tables themselves are defined in ent/schema.
type Activity struct {
	*ent.Activity

	Organizer      *ent.Organizer      `json:"organizer,omitempty"`
	TargetGroup    *ent.TargetGroup    `json:"target_group,omitempty"`
	SubTargetGroup *ent.SubTargetGroup `json:"sub_target_group,omitempty"`
	Theme          *ent.Theme          `json:"theme,omitempty"`
	FormatType     *ent.FormatType     `json:"format_type,omitempty"`
	DurationBucket *ent.DurationBucket `json:"duration_bucket,omitempty"`

	// Summary is "target group - theme - duration", derived and never stored.
	Summary string `json:"summary"`
}

// view converts a row with loaded edges into the API shape.
func view(a *ent.Activity) Activity {
	e := a.Edges
	out := Activity{
		Activity:       a,
		Organizer:      e.Organizer,
		TargetGroup:    e.TargetGroup,
		SubTargetGroup: e.SubTargetGroup,
		Theme:          e.Theme,
		FormatType:     e.FormatType,
		DurationBucket: e.DurationBucket,
	}
	var parts []string
	if e.TargetGroup != nil {
		parts = append(parts, e.TargetGroup.Name)
	}
	if e.Theme != nil {
		parts = append(parts, e.Theme.Name)
	}
	if e.DurationBucket != nil {
		parts = append(parts, e.DurationBucket.Label)
	}
	out.Summary = strings.Join(parts, " - ")
	return out
}

func views(rows []*ent.Activity) []Activity {
	out := make([]Activity, len(rows))
	for i, a := range rows {
		out[i] = view(a)
	}
	return out
}
