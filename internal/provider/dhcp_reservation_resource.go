package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/perkolatte/terraform-provider-orbi/internal/orbi"
)

var (
	_ resource.Resource                = &dhcpReservationResource{}
	_ resource.ResourceWithConfigure   = &dhcpReservationResource{}
	_ resource.ResourceWithImportState = &dhcpReservationResource{}
)

type dhcpReservationResource struct {
	client *orbi.Client
}

func NewDHCPReservationResource() resource.Resource {
	return &dhcpReservationResource{}
}

type dhcpReservationResourceModel struct {
	ID   types.String `tfsdk:"id"`
	IP   types.String `tfsdk:"ip"`
	MAC  types.String `tfsdk:"mac"`
	Name types.String `tfsdk:"name"`
}

func (r *dhcpReservationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dhcp_reservation"
}

func (r *dhcpReservationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "A DHCP address reservation (static lease). Managed through the web admin UI " +
			"(the SOAP API does not expose reservations), so the provider must be configured with the admin " +
			"password. The `id` is the MAC address.\n\n" +
			"~> **Note** Adding a reservation uses a dedicated endpoint and does not disturb the rest of the " +
			"LAN configuration. Removing one submits the LAN form; the provider echoes the existing LAN " +
			"settings back unchanged. Either way the DHCP service restarts briefly, but Wi-Fi is unaffected.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The reservation's MAC address (same as `mac`).",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"mac": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Client MAC address, e.g. `AA:BB:CC:DD:EE:FF`. Changing it replaces the reservation.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"ip": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The IPv4 address to reserve for this client.",
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Device name shown in the router UI (max 32 characters).",
			},
		},
	}
}

func (r *dhcpReservationResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *dhcpReservationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan dhcpReservationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	res := orbi.Reservation{IP: plan.IP.ValueString(), MAC: plan.MAC.ValueString(), Name: plan.Name.ValueString()}
	if err := r.client.AddReservation(ctx, res); err != nil {
		resp.Diagnostics.AddError("Unable to add DHCP reservation", err.Error())
		return
	}
	got, diag := r.find(ctx, plan.MAC.ValueString())
	resp.Diagnostics.Append(diag...)
	if resp.Diagnostics.HasError() {
		return
	}
	if got == nil {
		resp.Diagnostics.AddError("Reservation not found after add",
			"The router reported no reservation for this MAC after adding it.")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, modelFrom(*got))...)
}

func (r *dhcpReservationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state dhcpReservationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	got, diag := r.find(ctx, state.MAC.ValueString())
	resp.Diagnostics.Append(diag...)
	if resp.Diagnostics.HasError() {
		return
	}
	if got == nil {
		resp.State.RemoveResource(ctx) // drifted away; let Terraform plan a recreate
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, modelFrom(*got))...)
}

// Update changes ip/name in place by removing and re-adding (the UI has no
// stable API for editing; MAC changes already force replacement).
func (r *dhcpReservationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan dhcpReservationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	mac := plan.MAC.ValueString()
	if err := r.client.DeleteReservation(ctx, mac); err != nil {
		resp.Diagnostics.AddError("Unable to update DHCP reservation", "removing the old entry failed: "+err.Error())
		return
	}
	res := orbi.Reservation{IP: plan.IP.ValueString(), MAC: mac, Name: plan.Name.ValueString()}
	if err := r.client.AddReservation(ctx, res); err != nil {
		resp.Diagnostics.AddError("Unable to update DHCP reservation",
			"the old entry was removed but adding the new one failed: "+err.Error())
		return
	}
	got, diag := r.find(ctx, mac)
	resp.Diagnostics.Append(diag...)
	if resp.Diagnostics.HasError() {
		return
	}
	if got == nil {
		resp.Diagnostics.AddError("Reservation not found after update",
			"The router reported no reservation for this MAC after re-adding it.")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, modelFrom(*got))...)
}

func (r *dhcpReservationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state dhcpReservationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteReservation(ctx, state.MAC.ValueString()); err != nil {
		resp.Diagnostics.AddError("Unable to delete DHCP reservation", err.Error())
	}
}

func (r *dhcpReservationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("mac"), req, resp)
}

// find returns the reservation matching mac (case-insensitive), or nil.
func (r *dhcpReservationResource) find(ctx context.Context, mac string) (*orbi.Reservation, diag.Diagnostics) {
	var diags diag.Diagnostics
	res, err := r.client.GetReservations(ctx)
	if err != nil {
		diags.AddError("Unable to read DHCP reservations", err.Error())
		return nil, diags
	}
	want := strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(mac, "-", ":"), " ", ""))
	for i := range res {
		if strings.EqualFold(res[i].MAC, want) {
			return &res[i], diags
		}
	}
	return nil, diags
}

func modelFrom(r orbi.Reservation) dhcpReservationResourceModel {
	return dhcpReservationResourceModel{
		ID:   types.StringValue(r.MAC),
		IP:   types.StringValue(r.IP),
		MAC:  types.StringValue(r.MAC),
		Name: types.StringValue(r.Name),
	}
}
