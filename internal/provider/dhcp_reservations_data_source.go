package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/perkolatte/terraform-provider-orbi/internal/orbi"
)

var _ datasource.DataSource = &dhcpReservationsDataSource{}

type dhcpReservationsDataSource struct {
	client *orbi.Client
}

func NewDHCPReservationsDataSource() datasource.DataSource {
	return &dhcpReservationsDataSource{}
}

type reservationModel struct {
	Index types.Int64  `tfsdk:"index"`
	IP    types.String `tfsdk:"ip"`
	Name  types.String `tfsdk:"name"`
	MAC   types.String `tfsdk:"mac"`
}

type dhcpReservationsDataSourceModel struct {
	Reservations []reservationModel `tfsdk:"reservations"`
}

func (d *dhcpReservationsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dhcp_reservations"
}

func (d *dhcpReservationsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "DHCP address reservations configured on the router. These are read from the " +
			"web admin UI (not the SOAP API), so this data source authenticates separately using the " +
			"admin password.",
		Attributes: map[string]schema.Attribute{
			"reservations": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"index": schema.Int64Attribute{Computed: true, MarkdownDescription: "Zero-based position in the router's reservation table."},
						"ip":    schema.StringAttribute{Computed: true, MarkdownDescription: "Reserved IPv4 address."},
						"name":  schema.StringAttribute{Computed: true, MarkdownDescription: "Device name shown in the UI."},
						"mac":   schema.StringAttribute{Computed: true, MarkdownDescription: "Colon-formatted MAC address."},
					},
				},
			},
		},
	}
}

func (d *dhcpReservationsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *dhcpReservationsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	res, err := d.client.GetReservations(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Orbi DHCP reservations", err.Error())
		return
	}
	var state dhcpReservationsDataSourceModel
	for _, r := range res {
		state.Reservations = append(state.Reservations, reservationModel{
			Index: types.Int64Value(int64(r.Index)),
			IP:    types.StringValue(r.IP),
			Name:  types.StringValue(r.Name),
			MAC:   types.StringValue(r.MAC),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
