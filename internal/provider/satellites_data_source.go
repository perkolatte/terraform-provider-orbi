package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/perkolatte/terraform-provider-orbi/internal/orbi"
)

var _ datasource.DataSource = &satellitesDataSource{}

type satellitesDataSource struct {
	client *orbi.Client
}

func NewSatellitesDataSource() datasource.DataSource {
	return &satellitesDataSource{}
}

type satelliteModel struct {
	Name      types.String `tfsdk:"name"`
	Model     types.String `tfsdk:"model"`
	Serial    types.String `tfsdk:"serial"`
	IP        types.String `tfsdk:"ip"`
	MAC       types.String `tfsdk:"mac"`
	Firmware  types.String `tfsdk:"firmware"`
	Backhaul  types.String `tfsdk:"backhaul"`
	ParentMAC types.String `tfsdk:"parent_mac"`
}

type satellitesDataSourceModel struct {
	Satellites []satelliteModel `tfsdk:"satellites"`
}

func (d *satellitesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_satellites"
}

func (d *satellitesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "All mesh satellites joined to the Orbi router. Useful for drift checks, e.g. asserting an expected satellite count or that a node is wired.",
		Attributes: map[string]schema.Attribute{
			"satellites": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name":       schema.StringAttribute{Computed: true},
						"model":      schema.StringAttribute{Computed: true},
						"serial":     schema.StringAttribute{Computed: true},
						"ip":         schema.StringAttribute{Computed: true},
						"mac":        schema.StringAttribute{Computed: true},
						"firmware":   schema.StringAttribute{Computed: true},
						"backhaul":   schema.StringAttribute{Computed: true, MarkdownDescription: "`wired` or `5GHz`."},
						"parent_mac": schema.StringAttribute{Computed: true},
					},
				},
			},
		},
	}
}

func (d *satellitesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *satellitesDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	sats, err := d.client.GetSatellites(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Orbi satellites", err.Error())
		return
	}
	var state satellitesDataSourceModel
	for _, s := range sats {
		state.Satellites = append(state.Satellites, satelliteModel{
			Name:      types.StringValue(s.Name),
			Model:     types.StringValue(s.Model),
			Serial:    types.StringValue(s.Serial),
			IP:        types.StringValue(s.IP),
			MAC:       types.StringValue(s.MAC),
			Firmware:  types.StringValue(s.Firmware),
			Backhaul:  types.StringValue(s.BackhaulBH),
			ParentMAC: types.StringValue(s.ParentMAC),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
