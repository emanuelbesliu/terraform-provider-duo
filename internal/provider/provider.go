package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/terraform-provider-duo/internal/client"
	"github.com/terraform-provider-duo/internal/resources"
)

var _ provider.Provider = &DuoProvider{}

type DuoProvider struct{}

type DuoProviderModel struct {
	APIHostname    types.String `tfsdk:"api_hostname"`
	IntegrationKey types.String `tfsdk:"integration_key"`
	SecretKey      types.String `tfsdk:"secret_key"`
}

func New() provider.Provider {
	return &DuoProvider{}
}

func (p *DuoProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "duo"
}

func (p *DuoProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Terraform provider for managing Duo Admin API resources.",
		Attributes: map[string]schema.Attribute{
			"api_hostname": schema.StringAttribute{
				Description: "Duo API hostname (e.g. api-XXXXXXXX.duosecurity.com). Can also be set via DUO_API_HOSTNAME environment variable.",
				Optional:    true,
			},
			"integration_key": schema.StringAttribute{
				Description: "Duo Admin API integration key. Can also be set via DUO_INTEGRATION_KEY environment variable.",
				Optional:    true,
			},
			"secret_key": schema.StringAttribute{
				Description: "Duo Admin API secret key. Can also be set via DUO_SECRET_KEY environment variable.",
				Optional:    true,
				Sensitive:   true,
			},
		},
	}
}

func (p *DuoProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config DuoProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiHostname := stringValueOrEnv(config.APIHostname, "DUO_API_HOSTNAME")
	integrationKey := stringValueOrEnv(config.IntegrationKey, "DUO_INTEGRATION_KEY")
	secretKey := stringValueOrEnv(config.SecretKey, "DUO_SECRET_KEY")

	if apiHostname == "" {
		resp.Diagnostics.AddError("Missing API Hostname", "api_hostname must be set in provider config or DUO_API_HOSTNAME environment variable")
		return
	}
	if integrationKey == "" {
		resp.Diagnostics.AddError("Missing Integration Key", "integration_key must be set in provider config or DUO_INTEGRATION_KEY environment variable")
		return
	}
	if secretKey == "" {
		resp.Diagnostics.AddError("Missing Secret Key", "secret_key must be set in provider config or DUO_SECRET_KEY environment variable")
		return
	}

	c := client.NewClient(apiHostname, integrationKey, secretKey)
	resp.DataSourceData = c
	resp.ResourceData = c
}

func (p *DuoProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		resources.NewUserResource,
		resources.NewGroupResource,
		resources.NewAdminResource,
		resources.NewIntegrationResource,
		resources.NewUserGroupAssociationResource,
	}
}

func (p *DuoProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		resources.NewUserDataSource,
		resources.NewGroupDataSource,
		resources.NewUsersDataSource,
		resources.NewGroupsDataSource,
	}
}

func stringValueOrEnv(val types.String, envKey string) string {
	if !val.IsNull() && !val.IsUnknown() {
		return val.ValueString()
	}
	return os.Getenv(envKey)
}
