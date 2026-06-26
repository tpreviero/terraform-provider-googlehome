package foyer

import (
	"fmt"
	"strings"
)

// RenderYAML turns an Automation into the Google Home script-DSL YAML that is stored
// in the Foyer `script_details.content` field. The output is a faithful port of the
// Kotlin generator (Yaml.kt) and is intentionally byte-for-byte compatible with the
// files under indahouse-google-home/ — no trailing newline, two-space metadata indent,
// four-space list indent.
func RenderYAML(a Automation) string {
	var b strings.Builder

	fmt.Fprintf(&b, "metadata:\n  name: %s\n  description: %s\nautomations:\n  starters:", a.Name, a.Description)
	for _, s := range a.Starters {
		b.WriteString(renderStarter(s))
	}
	b.WriteString("\n  actions:")
	for _, act := range a.Actions {
		b.WriteString(renderAction(act))
	}
	return b.String()
}

func renderStarter(s Starter) string {
	if s.Schedule != nil {
		var b strings.Builder
		fmt.Fprintf(&b, "\n    - type: time.schedule\n      at: %s\n      weekdays:", s.Schedule.At)
		for _, d := range s.Schedule.Weekdays {
			fmt.Fprintf(&b, "\n        - %s", d)
		}
		return b.String()
	}
	return fmt.Sprintf("\n    - type: assistant.event.OkGoogle\n      eventData: query\n      is: %q", s.OkGoogle)
}

func renderAction(a Action) string {
	if a.OnOff != nil {
		var b strings.Builder
		fmt.Fprintf(&b, "\n    - type: device.command.OnOff\n      on: %t\n      devices:\n        ", a.OnOff.On)
		for i, d := range a.OnOff.Devices {
			if i > 0 {
				b.WriteString("\n        ")
			}
			fmt.Fprintf(&b, "- %s", d)
		}
		return b.String()
	}
	return fmt.Sprintf("\n    - type: time.delay\n      for: %dsec", a.DelaySeconds)
}
