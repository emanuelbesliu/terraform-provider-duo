package resources

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/terraform-provider-duo/internal/client"
)

var _ datasource.DataSource = &GroupsDataSource{}

type GroupsDataSource struct {
	client *client.Client
}

type GroupsDataSourceModel struct {
	Groups []GroupDataSourceModel `tfsdk:"groups"`
}

func NewGroupsDataSource() datasource.DataSource {
	return &GroupsDataSource{}
}

func (d *GroupsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_groups"
}

func (d *GroupsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists all Duo groups.",
		Attributes: map[string]schema.Attribute{
			"groups": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of all Duo groups.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":          schema.StringAttribute{Computed: true},
						"name":        schema.StringAttribute{Computed: true},
						"description": schema.StringAttribute{Computed: true},
						"status":      schema.StringAttribute{Computed: true},
					},
				},
			},
		},
	}
}

func (d *GroupsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected DataSource Configure Type", fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData))
		return
	}
	d.client = c
}

func (d *GroupsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	groups, err := d.client.ListGroups(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error listing groups", err.Error())
		return
	}

	var state GroupsDataSourceModel
	for _, g := range groups {
		state.Groups = append(state.Groups, GroupDataSourceModel{
			ID:          types.StringValue(g.GroupID),
			Name:        types.StringValue(g.Name),
			Description: types.StringValue(g.Description),
			Status:      types.StringValue(g.Status),
		})
	}

	if state.Groups == nil {
		state.Groups = []GroupDataSourceModel{}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
