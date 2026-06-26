package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tpreviero/terraform-provider-googlehome/internal/foyer"
)

// Ensure the implementation satisfies the provider.Provider interface.
var _ provider.Provider = &googleHomeProvider{}

type googleHomeProvider struct {
	version string
}

// New returns a provider factory for the given build version.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &googleHomeProvider{version: version}
	}
}

// providerModel maps the provider configuration block.
type providerModel struct {
	AuthToken types.String `tfsdk:"auth_token"`
	HouseID   types.String `tfsdk:"house_id"`
	BaseURL   types.String `tfsdk:"base_url"`
}

func (p *googleHomeProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "googlehome"
	resp.Version = p.version
}

func (p *googleHomeProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage Google Home automations through the (undocumented) Foyer API. " +
			"Credentials are a bearer token harvested from a signed-in home.google.com session and a house (structure) id.",
		Attributes: map[string]schema.Attribute{
			"auth_token": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "Google bearer token for the Foyer API. Falls back to the `GOOGLE_AUTH_TOKEN` environment variable. These tokens are short-lived (~1h).",
			},
			"house_id": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Google Home structure (house) id. Falls back to the `HOUSE_ID` environment variable.",
			},
			"base_url": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Override the Foyer API base URL. Defaults to the public Foyer endpoint. Mainly useful for testing.",
			},
		},
	}
}

func (p *googleHomeProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	authToken := os.Getenv("GOOGLE_AUTH_TOKEN")
	if !config.AuthToken.IsNull() {
		authToken = config.AuthToken.ValueString()
	}

	houseID := os.Getenv("HOUSE_ID")
	if !config.HouseID.IsNull() {
		houseID = config.HouseID.ValueString()
	}

	if authToken == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("auth_token"),
			"Missing Google auth token",
			"Set the provider `auth_token` attribute or the GOOGLE_AUTH_TOKEN environment variable.",
		)
	}
	if houseID == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("house_id"),
			"Missing Google Home house id",
			"Set the provider `house_id` attribute or the HOUSE_ID environment variable.",
		)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	client := foyer.NewClient(authToken, houseID, config.BaseURL.ValueString())
	resp.ResourceData = client
	resp.DataSourceData = client
}

func (p *googleHomeProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewAutomationResource,
	}
}

func (p *googleHomeProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}
