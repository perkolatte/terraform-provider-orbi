package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/perkolatte/terraform-provider-orbi/internal/orbi"
)

var (
	_ resource.Resource                = &accessControlResource{}
	_ resource.ResourceWithConfigure   = &accessControlResource{}
	_ resource.ResourceWithImportState = &accessControlResource{}
)

func NewAccessControlResource() resource.Resource {
	return &accessControlResource{}
}

type accessControlResource struct {
	client *orbi.Client
}

type accessControlModel struct {
	ID      types.String `tfsdk:"id"`
	Enabled types.Bool   `tfsdk:"enabled"`
}

func (r *accessControlResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_access_control"
}

func (r *accessControlResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The global device access-control switch (SetBlockDeviceEnable). This is a singleton " +
			"for the whole router; `orbi_device_access` blocks are inert while it is disabled. Destroying this " +
			"resource turns access control off.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Always `access_control` (this is a router-wide singleton).",
			},
			"enabled": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether device access control is enabled router-wide.",
			},
		},
	}
}

func (r *accessControlResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*orbi.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("expected *orbi.Client, got %T", req.ProviderData))
		return
	}
	r.client = client
}

func (r *accessControlResource) apply(ctx context.Context, enabled bool) error {
	return r.client.SetAccessControlEnabled(ctx, enabled)
}

func (r *accessControlResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan accessControlModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.apply(ctx, plan.Enabled.ValueBool()); err != nil {
		resp.Diagnostics.AddError("Unable to set access control", err.Error())
		return
	}
	plan.ID = types.StringValue("access_control")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *accessControlResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state accessControlModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	enabled, err := r.client.GetAccessControlEnabled(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read access control", err.Error())
		return
	}
	state.ID = types.StringValue("access_control")
	state.Enabled = types.BoolValue(enabled)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *accessControlResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan accessControlModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.apply(ctx, plan.Enabled.ValueBool()); err != nil {
		resp.Diagnostics.AddError("Unable to update access control", err.Error())
		return
	}
	plan.ID = types.StringValue("access_control")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *accessControlResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Turning management off disables the feature router-wide.
	if err := r.apply(ctx, false); err != nil {
		resp.Diagnostics.AddError("Unable to disable access control on destroy", err.Error())
	}
}

func (r *accessControlResource) ImportState(ctx context.Context, _ resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), "access_control")...)
}
