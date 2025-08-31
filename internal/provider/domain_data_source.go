package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	
	ilibvirt "terraform-provider-libvirt/internal/libvirt"
)

var _ datasource.DataSource = &DomainDataSource{}

type DomainDataSource struct {
	client *ilibvirt.Client
}

type DomainDataSourceModel struct {
	Id    types.String `tfsdk:"id"`
	Name  types.String `tfsdk:"name"`
	Xml   types.String `tfsdk:"xml"`
	State types.String `tfsdk:"state"`
}

func NewDomainDataSource() datasource.DataSource {
	return &DomainDataSource{}
}

func (d *DomainDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domain"
}

func (d *DomainDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Domain data source for reading existing libvirt domains",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Domain UUID identifier",
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name to lookup",
			},
			"xml": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Complete domain XML definition",
			},
			"state": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Current domain state",
			},
		},
	}
}

func (d *DomainDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*ilibvirt.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *ilibvirt.Client, got: %T", req.ProviderData),
		)
		return
	}

	d.client = client
}

func (d *DomainDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DomainDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Reading libvirt domain", map[string]interface{}{
		"name": data.Name.ValueString(),
	})

	// Get domain by name
	conn := d.client.GetConnection()
	dom, err := conn.LookupDomainByName(data.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Domain Lookup Error", 
			fmt.Sprintf("Unable to find domain '%s': %s", data.Name.ValueString(), err))
		return
	}
	defer dom.Free()

	// Get domain UUID
	uuid, err := dom.GetUUIDString()
	if err != nil {
		resp.Diagnostics.AddError("Domain UUID Error", 
			fmt.Sprintf("Unable to get domain UUID: %s", err))
		return
	}

	// Get domain XML
	xml, err := dom.GetXMLDesc(0)
	if err != nil {
		resp.Diagnostics.AddError("Domain XML Error", 
			fmt.Sprintf("Unable to get domain XML: %s", err))
		return
	}

	// Get domain state
	state, _, err := dom.GetState()
	if err != nil {
		resp.Diagnostics.AddError("Domain State Error", 
			fmt.Sprintf("Unable to get domain state: %s", err))
		return
	}

	data.Id = types.StringValue(uuid)
	data.Xml = types.StringValue(xml)
	data.State = types.StringValue(ilibvirt.DomainStateToString(state))

	tflog.Debug(ctx, "Domain read successfully", map[string]interface{}{
		"uuid":  uuid,
		"state": data.State.ValueString(),
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
