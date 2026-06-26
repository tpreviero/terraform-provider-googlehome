package foyer

// Automation is the provider-internal representation of a Google Home automation,
// independent of Terraform types. The encoder turns it into the script-DSL YAML
// that Google's Foyer API stores in the `script_details.content` field.
type Automation struct {
	ID          string
	Name        string
	Description string
	Enabled     bool
	Starters    []Starter
	Actions     []Action
}

// Starter is one entry under `automations.starters`. Exactly one of the fields is set.
type Starter struct {
	// OkGoogle is an `assistant.event.OkGoogle` voice-query starter (the spoken phrase).
	OkGoogle string
	// Schedule is a `time.schedule` starter. Non-nil when this is a scheduled starter.
	Schedule *Schedule
}

// Schedule models a `time.schedule` starter.
type Schedule struct {
	// At is the trigger time as "HH:MM" (24h), e.g. "22:30".
	At string
	// Weekdays are three-letter uppercase day codes: MON TUE WED THU FRI SAT SUN.
	Weekdays []string
}

// Action is one entry under `automations.actions`. Exactly one of the fields is set.
type Action struct {
	// OnOff is a `device.command.OnOff` action. Non-nil when this is an on/off command.
	OnOff *OnOff
	// DelaySeconds is a `time.delay` action, in whole seconds. Used when OnOff is nil.
	DelaySeconds int64
}

// OnOff models a `device.command.OnOff` action.
type OnOff struct {
	On      bool
	Devices []string
}
