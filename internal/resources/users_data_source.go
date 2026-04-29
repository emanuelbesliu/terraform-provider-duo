package resources

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/terraform-provider-duo/internal/client"
)

var _ datasource.DataSource = &UsersDataSource{}

type UsersDataSource struct {
	client *client.Client
}

type UsersDataSourceModel struct {
	Users []UserDataSourceModel `tfsdk:"users"`
}

func NewUsersDataSource() datasource.DataSource {
	return &UsersDataSource{}
}

func (d *UsersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_users"
}

func (d *UsersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists all Duo users.",
		Attributes: map[string]schema.Attribute{
			"users": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of all Duo users.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":       schema.StringAttribute{Computed: true},
						"username": schema.StringAttribute{Computed: true},
						"email":    schema.StringAttribute{Computed: true},
						"realname": schema.StringAttribute{Computed: true},
						"status":   schema.StringAttribute{Computed: true},
						"notes":    schema.StringAttribute{Computed: true},
					},
				},
			},
		},
	}
}

func (d *UsersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *UsersDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	users, err := d.client.ListUsers(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error listing users", err.Error())
		return
	}

	var state UsersDataSourceModel
	for _, u := range users {
		state.Users = append(state.Users, UserDataSourceModel{
			ID:       types.StringValue(u.UserID),
			Username: types.StringValue(u.Username),
			Email:    types.StringValue(u.Email),
			RealName: types.StringValue(u.RealName),
			Status:   types.StringValue(u.Status),
			Notes:    types.StringValue(u.Notes),
		})
	}

	if state.Users == nil {
		state.Users = []UserDataSourceModel{}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}


