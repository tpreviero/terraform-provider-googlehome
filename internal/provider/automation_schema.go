package provider

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tpreviero/terraform-provider-googlehome/internal/foyer"
)

// --- Terraform state/config model ---

type automationModel struct {
	ID          types.String   `tfsdk:"id"`
	Name        types.String   `tfsdk:"name"`
	Description types.String   `tfsdk:"description"`
	Enabled     types.Bool     `tfsdk:"enabled"`
	Starters    []starterModel `tfsdk:"starter"`
	Actions     []actionModel  `tfsdk:"action"`
}

type starterModel struct {
	OkGoogle types.String   `tfsdk:"ok_google"`
	Schedule *scheduleModel `tfsdk:"schedule"`
}

type scheduleModel struct {
	At       types.String `tfsdk:"at"`
	Weekdays types.List   `tfsdk:"weekdays"`
}

type actionModel struct {
	Delay types.String `tfsdk:"delay"`
	OnOff *onOffModel  `tfsdk:"on_off"`
}

type onOffModel struct {
	On      types.Bool `tfsdk:"on"`
	Devices types.List `tfsdk:"devices"`
}

// --- Schema ---

func (r *automationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "A Google Home automation (script-DSL based). Starters and actions are modeled as typed blocks " +
			"and rendered into the script YAML stored by the Foyer API.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Foyer automation id (assigned by Google on creation).",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Automation name (shown as `metadata.name`).",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Automation description (`metadata.description`).",
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the automation is enabled. Defaults to true.",
			},
		},
		Blocks: map[string]schema.Block{
			"starter": schema.ListNestedBlock{
				MarkdownDescription: "Automation starters. Each block must set exactly one of `ok_google` or `schedule`.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"ok_google": schema.StringAttribute{
							Optional:            true,
							MarkdownDescription: "Voice query that triggers the automation (`assistant.event.OkGoogle`).",
						},
						"schedule": schema.SingleNestedAttribute{
							Optional:            true,
							MarkdownDescription: "Time-schedule starter (`time.schedule`).",
							Attributes: map[string]schema.Attribute{
								"at": schema.StringAttribute{
									Required:            true,
									MarkdownDescription: "Trigger time as `HH:MM` (24h).",
								},
								"weekdays": schema.ListAttribute{
									Required:            true,
									ElementType:         types.StringType,
									MarkdownDescription: "Days the schedule fires: MON TUE WED THU FRI SAT SUN.",
								},
							},
						},
					},
				},
			},
			"action": schema.ListNestedBlock{
				MarkdownDescription: "Ordered automation actions. Each block must set exactly one of `on_off` or `delay`.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"delay": schema.StringAttribute{
							Optional:            true,
							MarkdownDescription: "Delay before the next action, as a Go duration (e.g. `20s`). Renders to `time.delay`.",
						},
						"on_off": schema.SingleNestedAttribute{
							Optional:            true,
							MarkdownDescription: "Turn devices on or off (`device.command.OnOff`).",
							Attributes: map[string]schema.Attribute{
								"on": schema.BoolAttribute{
									Required:            true,
									MarkdownDescription: "Target state: true = on, false = off.",
								},
								"devices": schema.ListAttribute{
									Required:            true,
									ElementType:         types.StringType,
									MarkdownDescription: "Device names to command.",
								},
							},
						},
					},
				},
			},
		},
	}
}

func (r *automationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// --- Conversion to the foyer model ---

func (m automationModel) toFoyer(ctx context.Context) (foyer.Automation, diag.Diagnostics) {
	var diags diag.Diagnostics

	a := foyer.Automation{
		ID:          m.ID.ValueString(),
		Name:        m.Name.ValueString(),
		Description: m.Description.ValueString(),
		Enabled:     m.Enabled.ValueBool(),
	}

	for i, s := range m.Starters {
		hasOk := !s.OkGoogle.IsNull() && !s.OkGoogle.IsUnknown()
		hasSchedule := s.Schedule != nil && !s.Schedule.At.IsNull()
		if hasOk == hasSchedule {
			diags.AddAttributeError(
				path.Root("starter").AtListIndex(i),
				"Invalid starter",
				"Each starter block must set exactly one of `ok_google` or `schedule`.",
			)
			continue
		}
		if hasOk {
			a.Starters = append(a.Starters, foyer.Starter{OkGoogle: s.OkGoogle.ValueString()})
			continue
		}
		var weekdays []string
		diags.Append(s.Schedule.Weekdays.ElementsAs(ctx, &weekdays, false)...)
		a.Starters = append(a.Starters, foyer.Starter{
			Schedule: &foyer.Schedule{At: s.Schedule.At.ValueString(), Weekdays: weekdays},
		})
	}

	for i, act := range m.Actions {
		hasDelay := !act.Delay.IsNull() && !act.Delay.IsUnknown()
		hasOnOff := act.OnOff != nil && !act.OnOff.On.IsNull()
		if hasDelay == hasOnOff {
			diags.AddAttributeError(
				path.Root("action").AtListIndex(i),
				"Invalid action",
				"Each action block must set exactly one of `on_off` or `delay`.",
			)
			continue
		}
		if hasDelay {
			d, err := time.ParseDuration(act.Delay.ValueString())
			if err != nil {
				diags.AddAttributeError(
					path.Root("action").AtListIndex(i).AtName("delay"),
					"Invalid delay duration",
					fmt.Sprintf("Could not parse %q as a duration: %s", act.Delay.ValueString(), err),
				)
				continue
			}
			a.Actions = append(a.Actions, foyer.Action{DelaySeconds: int64(d.Seconds())})
			continue
		}
		var devices []string
		diags.Append(act.OnOff.Devices.ElementsAs(ctx, &devices, false)...)
		a.Actions = append(a.Actions, foyer.Action{
			OnOff: &foyer.OnOff{On: act.OnOff.On.ValueBool(), Devices: devices},
		})
	}

	return a, diags
}

func stringValue(s string) types.String { return types.StringValue(s) }
