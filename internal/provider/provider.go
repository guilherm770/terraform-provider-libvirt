package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	
	"terraform-provider-libvirt/internal/libvirt"
)

var _ provider.Provider = &LibvirtProvider{}

type LibvirtProvider struct {
	version string
}

type LibvirtProviderModel struct {
	Uri types.String `tfsdk:"uri"`
}

func (p *LibvirtProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "libvirt"
	resp.Version = p.version
}

func (p *LibvirtProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Terraform provider for managing libvirt resources",
		Attributes: map[string]schema.Attribute{
			"uri": schema.StringAttribute{
				MarkdownDescription: "Libvirt connection URI. Defaults to qemu:///system if not specified.",
				Optional:            true,
			},
		},
	}
}

func (p *LibvirtProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	tflog.Info(ctx, "Configuring Libvirt provider")
	
	var data LibvirtProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	
	if resp.Diagnostics.HasError() {
		return
	}

	uri := data.Uri.ValueString()
	if uri == "" {
		uri = os.Getenv("LIBVIRT_DEFAULT_URI")
		if uri == "" {
			uri = "qemu:///system"
		}
	}

	tflog.Debug(ctx, "Creating Libvirt client", map[string]interface{}{"uri": uri})
	
	client, err := libvirt.NewClient(uri)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create Libvirt API Client",
			"An unexpected error occurred when creating the Libvirt API client: "+err.Error(),
		)
		return
	}

	resp.DataSourceData = client
	resp.ResourceData = client
	
	tflog.Info(ctx, "Libvirt provider configured successfully")
}

func (p *LibvirtProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewDomainResource,
	}
}

func (p *LibvirtProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewDomainDataSource,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &LibvirtProvider{
			version: version,
		}
	}
}
