package resources

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/terraform-provider-duo/internal/client"
)

var _ resource.Resource = &UserGroupAssociationResource{}

type UserGroupAssociationResource struct {
	client *client.Client
}

type UserGroupAssociationResourceModel struct {
	ID      types.String `tfsdk:"id"`
	UserID  types.String `tfsdk:"user_id"`
	GroupID types.String `tfsdk:"group_id"`
}

func NewUserGroupAssociationResource() resource.Resource {
	return &UserGroupAssociationResource{}
}

func (r *UserGroupAssociationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user_group_association"
}

func (r *UserGroupAssociationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Associates a Duo user with a group.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Composite ID (user_id/group_id).",
			},
			"user_id": schema.StringAttribute{
				Required:    true,
				Description: "The user ID.",
			},
			"group_id": schema.StringAttribute{
				Required:    true,
				Description: "The group ID.",
			},
		},
	}
}

func (r *UserGroupAssociationResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *UserGroupAssociationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan UserGroupAssociationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	userID := plan.UserID.ValueString()
	groupID := plan.GroupID.ValueString()

	if err := r.client.AssociateUserGroup(ctx, userID, groupID); err != nil {
		resp.Diagnostics.AddError("Error associating user with group", err.Error())
		return
	}

	plan.ID = types.StringValue(userID + "/" + groupID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *UserGroupAssociationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state UserGroupAssociationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	userID := state.UserID.ValueString()
	groupID := state.GroupID.ValueString()

	groups, err := r.client.GetUserGroups(ctx, userID)
	if err != nil {
		resp.Diagnostics.AddError("Error reading user groups", err.Error())
		return
	}

	found := false
	for _, g := range groups {
		if g.GroupID == groupID {
			found = true
			break
		}
	}

	if !found {
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *UserGroupAssociationResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Update not supported", "User-group associations cannot be updated. Delete and recreate instead.")
}

func (r *UserGroupAssociationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state UserGroupAssociationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DisassociateUserGroup(ctx, state.UserID.ValueString(), state.GroupID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error disassociating user from group", err.Error())
	}
}


