package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/perkolatte/terraform-provider-orbi/internal/orbi"
)

var _ datasource.DataSource = &devicesDataSource{}

type devicesDataSource struct {
	client *orbi.Client
}

func NewDevicesDataSource() datasource.DataSource {
	return &devicesDataSource{}
}

type deviceModel struct {
	IP          types.String `tfsdk:"ip"`
	Name        types.String `tfsdk:"name"`
	MAC         types.String `tfsdk:"mac"`
	Type        types.String `tfsdk:"type"`
	LinkRate    types.String `tfsdk:"link_rate"`
	Signal      types.String `tfsdk:"signal"`
	SSID        types.String `tfsdk:"ssid"`
	Access      types.String `tfsdk:"access"`
	NodeMACHint types.String `tfsdk:"node_mac_hint"`
}

type devicesDataSourceModel struct {
	Devices []deviceModel `tfsdk:"devices"`
}

func (d *devicesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_devices"
}

func (d *devicesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "All clients attached across the mesh (GetAttachDevice2).",
		Attributes: map[string]schema.Attribute{
			"devices": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"ip":        schema.StringAttribute{Computed: true},
						"name":      schema.StringAttribute{Computed: true},
						"mac":       schema.StringAttribute{Computed: true},
						"type":      schema.StringAttribute{Computed: true, MarkdownDescription: "`wired`, `2.4GHz`, `5GHz`, ..."},
						"link_rate": schema.StringAttribute{Computed: true},
						"signal":    schema.StringAttribute{Computed: true},
						"ssid":      schema.StringAttribute{Computed: true},
						"access":    schema.StringAttribute{Computed: true, MarkdownDescription: "`Allow` or `Block` (access control)."},
						"node_mac_hint": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Best-effort decoded parent-node MAC prefix. The raw field is scrambled on RBR850 V7.2.8.8.",
						},
					},
				},
			},
		},
	}
}

func (d *devicesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *devicesDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	devs, err := d.client.GetDevices(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Orbi devices", err.Error())
		return
	}
	var state devicesDataSourceModel
	for _, dev := range devs {
		state.Devices = append(state.Devices, deviceModel{
			IP:          types.StringValue(dev.IP),
			Name:        types.StringValue(dev.Name),
			MAC:         types.StringValue(dev.MAC),
			Type:        types.StringValue(dev.Type),
			LinkRate:    types.StringValue(dev.LinkRate),
			Signal:      types.StringValue(dev.Signal),
			SSID:        types.StringValue(dev.SSID),
			Access:      types.StringValue(dev.AllowOrBlock),
			NodeMACHint: types.StringValue(dev.NodeMACHint),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
