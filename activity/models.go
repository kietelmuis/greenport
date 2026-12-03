package activity

import (
	"strings"

	"greenport/ent"
)

type Activity struct {
	*ent.Activity

	Organizer      *ent.Organizer      `json:"organizer,omitempty"`
	TargetGroup    *ent.TargetGroup    `json:"target_group,omitempty"`
	SubTargetGroup *ent.SubTargetGroup `json:"sub_target_group,omitempty"`
	Theme          *ent.Theme          `json:"theme,omitempty"`
	FormatType     *ent.FormatType     `json:"format_type,omitempty"`
	DurationBucket *ent.DurationBucket `json:"duration_bucket,omitempty"`

	Summary string `json:"summary"`
}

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
