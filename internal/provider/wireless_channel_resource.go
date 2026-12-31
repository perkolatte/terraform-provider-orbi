package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/perkolatte/terraform-provider-orbi/internal/orbi"
)

// wireless_channel is a SCAFFOLD. It is deliberately NOT registered in
// provider.Resources() yet: setting a channel is a Wi-Fi-affecting write whose
// SOAP action (orbi.SetChannel) has not been confirmed against this firmware.
// Register it (and add an acceptance test) only after verifying SetChannel in a
// maintenance window. Channel is the only main-radio setting the SOAP API can
// write at all — SSID and security are read-only over SOAP.

var (
	_ resource.Resource                = &wirelessChannelResource{}
	_ resource.ResourceWithConfigure   = &wirelessChannelResource{}
	_ resource.ResourceWithImportState = &wirelessChannelResource{}
)

type wirelessChannelResource struct {
	client *orbi.Client
}

func NewWirelessChannelResource() resource.Resource {
	return &wirelessChannelResource{}
}

type wirelessChannelResourceModel struct {
	Band    types.String `tfsdk:"band"`
	Channel types.String `tfsdk:"channel"`
}

func (r *wirelessChannelResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_wireless_channel"
}

func (r *wirelessChannelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Sets a radio's channel. **Changing a channel briefly interrupts Wi-Fi on that " +
			"band** while clients re-associate. Channel is the only main-radio wireless setting the Orbi SOAP " +
			"API can write; SSID and security are read-only over SOAP.",
		Attributes: map[string]schema.Attribute{
			"band": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Which radio: `2.4GHz`, `5GHz`, or `5GHz-1`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"channel": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Channel number, or `Auto` for automatic selection.",
			},
		},
	}
}

func (r *wirelessChannelResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *wirelessChannelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan wirelessChannelResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.SetChannel(ctx, plan.Band.ValueString(), plan.Channel.ValueString()); err != nil {
		resp.Diagnostics.AddError("Unable to set wireless channel", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *wirelessChannelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state wirelessChannelResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	radios, err := r.client.GetWireless(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read wireless config", err.Error())
		return
	}
	for _, radio := range radios {
		if strings.EqualFold(radio.Band, state.Band.ValueString()) {
			// Verified read-only against RBR850 V7.2.8.8 (2026-12-30): a band on
			// automatic selection reports <NewChannel>Auto</NewChannel>, i.e.
			// GetWireless returns the literal "Auto" rather than resolving it to
			// a number; a band on a fixed channel reports that number (e.g.
			// "40"). So writing this value straight back is drift-safe for both
			// channel = "Auto" and a fixed channel. The one thing still
			// unverified before this resource is registered is whether the
			// SetChannel *write* actually takes effect — that needs a
			// maintenance window, since applying it bounces Wi-Fi on the band.
			state.Channel = types.StringValue(radio.Channel)
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *wirelessChannelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan wirelessChannelResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.SetChannel(ctx, plan.Band.ValueString(), plan.Channel.ValueString()); err != nil {
		resp.Diagnostics.AddError("Unable to set wireless channel", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete is a no-op: a radio's channel cannot be "removed", only changed.
// Destroying the resource simply stops managing the channel.
func (r *wirelessChannelResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

func (r *wirelessChannelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("band"), req, resp)
}
