package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/perkolatte/terraform-provider-orbi/internal/orbi"
)

var _ datasource.DataSource = &wirelessDataSource{}

type wirelessDataSource struct {
	client *orbi.Client
}

func NewWirelessDataSource() datasource.DataSource {
	return &wirelessDataSource{}
}

type radioModel struct {
	Band          types.String `tfsdk:"band"`
	Enabled       types.Bool   `tfsdk:"enabled"`
	SSIDBroadcast types.Bool   `tfsdk:"ssid_broadcast"`
	Status        types.String `tfsdk:"status"`
	SSID          types.String `tfsdk:"ssid"`
	Region        types.String `tfsdk:"region"`
	Channel       types.String `tfsdk:"channel"`
	WirelessMode  types.String `tfsdk:"wireless_mode"`
	Encryption    types.String `tfsdk:"encryption"`
	MAC           types.String `tfsdk:"mac"`
}

type wirelessDataSourceModel struct {
	Radios []radioModel `tfsdk:"radios"`
}

func (d *wirelessDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_wireless"
}

func (d *wirelessDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Wireless radio configuration for the 2.4 GHz and 5 GHz bands (WLANConfiguration " +
			"service). Read-only; the WPA passphrase is intentionally not exposed.",
		Attributes: map[string]schema.Attribute{
			"radios": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"band":           schema.StringAttribute{Computed: true, MarkdownDescription: "`2.4GHz` or `5GHz`."},
						"enabled":        schema.BoolAttribute{Computed: true},
						"ssid_broadcast": schema.BoolAttribute{Computed: true},
						"status":         schema.StringAttribute{Computed: true, MarkdownDescription: "e.g. `Up`."},
						"ssid":           schema.StringAttribute{Computed: true},
						"region":         schema.StringAttribute{Computed: true},
						"channel":        schema.StringAttribute{Computed: true, MarkdownDescription: "e.g. `Auto` or `40`."},
						"wireless_mode":  schema.StringAttribute{Computed: true},
						"encryption":     schema.StringAttribute{Computed: true, MarkdownDescription: "e.g. `WPA2-Personal`."},
						"mac":            schema.StringAttribute{Computed: true, MarkdownDescription: "Radio BSSID."},
					},
				},
			},
		},
	}
}

func (d *wirelessDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*orbi.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("expected *orbi.Client, got %T", req.ProviderData))
		return
	}
	d.client = client
}

func (d *wirelessDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	radios, err := d.client.GetWireless(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Orbi wireless config", err.Error())
		return
	}
	var state wirelessDataSourceModel
	for _, r := range radios {
		state.Radios = append(state.Radios, radioModel{
			Band:          types.StringValue(r.Band),
			Enabled:       types.BoolValue(r.Enabled),
			SSIDBroadcast: types.BoolValue(r.SSIDBroadcast),
			Status:        types.StringValue(r.Status),
			SSID:          types.StringValue(r.SSID),
			Region:        types.StringValue(r.Region),
			Channel:       types.StringValue(r.Channel),
			WirelessMode:  types.StringValue(r.WirelessMode),
			Encryption:    types.StringValue(r.Encryption),
			MAC:           types.StringValue(r.MAC),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
