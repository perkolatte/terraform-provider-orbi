package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/perkolatte/terraform-provider-orbi/internal/orbi"
)

// Ensure OrbiProvider satisfies the provider.Provider interface.
var _ provider.Provider = &OrbiProvider{}

// OrbiProvider is the provider implementation.
type OrbiProvider struct {
	version string
}

// orbiProviderModel maps provider schema data to a Go type.
type orbiProviderModel struct {
	Host     types.String `tfsdk:"host"`
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &OrbiProvider{version: version}
	}
}

func (p *OrbiProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "orbi"
	resp.Version = p.version
}

func (p *OrbiProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Interact with a NETGEAR Orbi (RBR/RBS) mesh via its undocumented SOAP endpoint. " +
			"Data sources for satellites, devices, and per-band wireless config; resources for access control, " +
			"per-device allow/block, and DHCP reservations (the last via the web admin UI, which the SOAP API omits).",
		Attributes: map[string]schema.Attribute{
			"host": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Orbi router IP or hostname. Defaults to the `ORBI_HOST` env var, else `10.0.0.1`.",
			},
			"username": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Admin username. Defaults to the `ORBI_USERNAME` env var, else `admin`.",
			},
			"password": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "Admin password. Defaults to the `ORBI_PASSWORD` env var. Prefer the env var over HCL.",
			},
		},
	}
}

func (p *OrbiProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg orbiProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	host := firstNonEmpty(cfg.Host.ValueString(), os.Getenv("ORBI_HOST"), "10.0.0.1")
	user := firstNonEmpty(cfg.Username.ValueString(), os.Getenv("ORBI_USERNAME"), "admin")
	pass := firstNonEmpty(cfg.Password.ValueString(), os.Getenv("ORBI_PASSWORD"))

	if pass == "" {
		resp.Diagnostics.AddError(
			"Missing Orbi password",
			"Set it in the provider block or the ORBI_PASSWORD environment variable.",
		)
		return
	}

	client := orbi.New(host, user, pass)
	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *OrbiProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewSatellitesDataSource,
		NewDevicesDataSource,
		NewWirelessDataSource,
		NewDHCPReservationsDataSource,
	}
}

func (p *OrbiProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewAccessControlResource,
		NewDeviceAccessResource,
		NewDHCPReservationResource,
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
