package provider

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/perkolatte/terraform-provider-orbi/internal/orbi"
)

var (
	_ resource.Resource                = &deviceAccessResource{}
	_ resource.ResourceWithConfigure   = &deviceAccessResource{}
	_ resource.ResourceWithImportState = &deviceAccessResource{}
)

var macPattern = regexp.MustCompile(`^([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}$`)

func NewDeviceAccessResource() resource.Resource {
	return &deviceAccessResource{}
}

type deviceAccessResource struct {
	client *orbi.Client
}

type deviceAccessModel struct {
	ID     types.String `tfsdk:"id"`
	MAC    types.String `tfsdk:"mac"`
	Access types.String `tfsdk:"access"`
}

func (r *deviceAccessResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_device_access"
}

func (r *deviceAccessResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Allow or block one client on the mesh by MAC address, via the Orbi access-control " +
			"API (SetBlockDeviceByMAC). A `block` only takes effect while access control is enabled globally — " +
			"manage that with `orbi_access_control`. Blocking a connected device disconnects it. Destroying this " +
			"resource sets the device back to `allow`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The device MAC, uppercased (same as `mac`).",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"mac": schema.StringAttribute{
				Required: true,
				MarkdownDescription: "Client MAC address, `AA:BB:CC:DD:EE:FF`. Changing it replaces the resource. " +
					"Find MACs with the `orbi_devices` data source.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"access": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Either `allow` or `block`.",
			},
		},
	}
}

func (r *deviceAccessResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// normalizeInputs normalizes and validates a plan's mac/access, reporting
// attribute errors onto diags. It returns the canonical MAC (uppercase) and
// access ("Allow"/"Block") and whether both were valid.
func normalizeInputs(m deviceAccessModel, diags interface {
	AddAttributeError(path.Path, string, string)
}) (mac, access string, ok bool) {
	mac = strings.ToUpper(strings.TrimSpace(m.MAC.ValueString()))
	if !macPattern.MatchString(mac) {
		diags.AddAttributeError(path.Root("mac"), "Invalid MAC address",
			fmt.Sprintf("%q is not a valid MAC address (expected AA:BB:CC:DD:EE:FF).", m.MAC.ValueString()))
	}
	access, accessOK := orbi.NormalizeAccess(m.Access.ValueString())
	if !accessOK {
		diags.AddAttributeError(path.Root("access"), "Invalid access value",
			fmt.Sprintf("%q is not valid; use \"allow\" or \"block\".", m.Access.ValueString()))
	}
	return mac, access, macPattern.MatchString(mac) && accessOK
}

func (r *deviceAccessResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan deviceAccessModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	mac, access, ok := normalizeInputs(plan, &resp.Diagnostics)
	if !ok {
		return
	}
	if err := r.client.SetDeviceAccess(ctx, mac, access); err != nil {
		resp.Diagnostics.AddError("Unable to set device access", err.Error())
		return
	}
	plan.ID = types.StringValue(mac)
	plan.MAC = types.StringValue(mac)
	plan.Access = types.StringValue(accessToTF(access))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *deviceAccessResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state deviceAccessModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	mac := strings.ToUpper(strings.TrimSpace(state.MAC.ValueString()))
	access, found, err := r.client.GetDeviceAccess(ctx, mac)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read device access", err.Error())
		return
	}
	if !found {
		// The device isn't currently in the attached list (offline or never
		// seen). We can't confirm its state, so leave it as-is rather than
		// dropping the resource — a blocked device often won't appear at all.
		resp.Diagnostics.AddWarning(
			"Device not currently visible",
			fmt.Sprintf("MAC %s is not in the attached-device list; keeping the last-known access state. "+
				"It may be offline or blocked-and-disconnected.", mac))
		return
	}
	state.ID = types.StringValue(mac)
	state.MAC = types.StringValue(mac)
	state.Access = types.StringValue(accessToTF(access))
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *deviceAccessResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan deviceAccessModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	mac, access, ok := normalizeInputs(plan, &resp.Diagnostics)
	if !ok {
		return
	}
	if err := r.client.SetDeviceAccess(ctx, mac, access); err != nil {
		resp.Diagnostics.AddError("Unable to update device access", err.Error())
		return
	}
	plan.ID = types.StringValue(mac)
	plan.MAC = types.StringValue(mac)
	plan.Access = types.StringValue(accessToTF(access))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *deviceAccessResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state deviceAccessModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	mac := strings.ToUpper(strings.TrimSpace(state.MAC.ValueString()))
	// Un-manage by restoring access; leaving a device blocked after the
	// resource is gone would be a surprising side effect.
	if err := r.client.SetDeviceAccess(ctx, mac, orbi.AccessAllow); err != nil {
		resp.Diagnostics.AddError("Unable to restore device access on destroy", err.Error())
	}
}

func (r *deviceAccessResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	mac := strings.ToUpper(strings.TrimSpace(req.ID))
	if !macPattern.MatchString(mac) {
		resp.Diagnostics.AddError("Invalid import ID",
			fmt.Sprintf("%q is not a valid MAC address (expected AA:BB:CC:DD:EE:FF).", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), mac)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("mac"), mac)...)
}

// accessToTF maps the API spelling back to the lowercase config value.
func accessToTF(apiVal string) string {
	if apiVal == orbi.AccessBlock {
		return "block"
	}
	return "allow"
}
