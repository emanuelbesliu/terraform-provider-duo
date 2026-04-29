package resources

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/terraform-provider-duo/internal/client"
)

var (
	_ resource.Resource                = &AdminResource{}
	_ resource.ResourceWithImportState = &AdminResource{}
)

type AdminResource struct {
	client *client.Client
}

type AdminResourceModel struct {
	ID    types.String `tfsdk:"id"`
	Name  types.String `tfsdk:"name"`
	Email types.String `tfsdk:"email"`
	Phone types.String `tfsdk:"phone"`
	Role  types.String `tfsdk:"role"`
}

func NewAdminResource() resource.Resource {
	return &AdminResource{}
}

func (r *AdminResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_admin"
}

func (r *AdminResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Duo administrator.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The admin ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The admin's name.",
			},
			"email": schema.StringAttribute{
				Required:    true,
				Description: "The admin's email address.",
			},
			"phone": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The admin's phone number.",
			},
			"role": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The admin's role (Owner, Administrator, Application Manager, User Manager, Help Desk, Billing, Phishing Manager, Read-only).",
			},
		},
	}
}

func (r *AdminResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *AdminResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AdminResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params := url.Values{
		"name":  {plan.Name.ValueString()},
		"email": {plan.Email.ValueString()},
	}
	setOptionalParam(params, "phone", plan.Phone)
	setOptionalParam(params, "role", plan.Role)

	admin, err := r.client.CreateAdmin(ctx, params)
	if err != nil {
		resp.Diagnostics.AddError("Error creating admin", err.Error())
		return
	}

	mapAdminToState(admin, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *AdminResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AdminResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	admin, err := r.client.GetAdmin(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading admin", err.Error())
		return
	}

	mapAdminToState(admin, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *AdminResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AdminResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state AdminResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params := url.Values{
		"name":  {plan.Name.ValueString()},
		"email": {plan.Email.ValueString()},
	}
	setOptionalParam(params, "phone", plan.Phone)
	setOptionalParam(params, "role", plan.Role)

	admin, err := r.client.UpdateAdmin(ctx, state.ID.ValueString(), params)
	if err != nil {
		resp.Diagnostics.AddError("Error updating admin", err.Error())
		return
	}

	mapAdminToState(admin, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *AdminResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AdminResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteAdmin(ctx, state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting admin", err.Error())
	}
}

func (r *AdminResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func mapAdminToState(admin *client.Admin, state *AdminResourceModel) {
	state.ID = types.StringValue(admin.AdminID)
	state.Name = types.StringValue(admin.Name)
	state.Email = types.StringValue(admin.Email)
	state.Phone = types.StringValue(admin.Phone)
	state.Role = types.StringValue(admin.Role)
}
