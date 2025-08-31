package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	glibvirt "libvirt.org/go/libvirt"
	ilibvirt "terraform-provider-libvirt/internal/libvirt"
)

var _ resource.Resource = &DomainResource{}

type DomainResource struct {
	client *ilibvirt.Client
}

type DomainResourceModel struct {
	Id     types.String `tfsdk:"id"`
	Name   types.String `tfsdk:"name"`
	Memory types.Int64  `tfsdk:"memory"`
	Vcpu   types.Int64  `tfsdk:"vcpu"`
	Xml    types.String `tfsdk:"xml"`
	State  types.String `tfsdk:"state"`
}

func NewDomainResource() resource.Resource {
	return &DomainResource{}
}

func (r *DomainResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domain"
}

func (r *DomainResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Libvirt domain (virtual machine) resource",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Domain UUID identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
			},
			"memory": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Memory allocation in KiB (default: 1048576 = 1GB)",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"vcpu": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Number of virtual CPUs (default: 1)",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"xml": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Complete domain XML definition. If not provided, a basic XML will be generated.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"state": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Current domain state",
			},
		},
	}
}

func (r *DomainResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*ilibvirt.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *libvirt.Client, got: %T", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *DomainResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data DomainResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Creating libvirt domain", map[string]interface{}{
		"name": data.Name.ValueString(),
	})

	// Generate XML if not provided
	xml := data.Xml.ValueString()
	if xml == "" {
		memory := data.Memory.ValueInt64()
		if memory == 0 {
			memory = 1048576 // 1GB default
		}

		vcpu := data.Vcpu.ValueInt64()
		if vcpu == 0 {
			vcpu = 1
		}

		xml = r.generateBasicXML(data.Name.ValueString(), memory, vcpu)
		data.Memory = types.Int64Value(memory)
		data.Vcpu = types.Int64Value(vcpu)
	}

	// Define the domain
	conn := r.client.GetConnection()
	dom, err := conn.DomainDefineXML(xml)
	if err != nil {
		resp.Diagnostics.AddError("Domain Creation Error",
			fmt.Sprintf("Unable to define domain: %s", err))
		return
	}
	defer dom.Free()

	// Get domain UUID for ID
	uuid, err := dom.GetUUIDString()
	if err != nil {
		resp.Diagnostics.AddError("Domain UUID Error",
			fmt.Sprintf("Unable to get domain UUID: %s", err))
		return
	}

	// Update model with computed values
	data.Id = types.StringValue(uuid)
	data.Xml = types.StringValue(xml)

	// Get initial state
	state, _, err := dom.GetState()
	if err == nil {
		data.State = types.StringValue(ilibvirt.DomainStateToString(state))
	} else {
		data.State = types.StringValue("unknown")
	}

	tflog.Debug(ctx, "Domain created successfully", map[string]interface{}{
		"uuid": uuid,
		"name": data.Name.ValueString(),
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DomainResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data DomainResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get domain by UUID
	conn := r.client.GetConnection()
	dom, err := conn.LookupDomainByUUIDString(data.Id.ValueString())
	if err != nil {
		// Domain might have been deleted outside Terraform
		resp.State.RemoveResource(ctx)
		return
	}
	defer dom.Free()

	// Get current XML
	xml, err := dom.GetXMLDesc(0)
	if err != nil {
		resp.Diagnostics.AddError("Domain XML Error",
			fmt.Sprintf("Unable to get domain XML: %s", err))
		return
	}

	// Get current state
	state, _, err := dom.GetState()
	if err != nil {
		resp.Diagnostics.AddError("Domain State Error",
			fmt.Sprintf("Unable to get domain state: %s", err))
		return
	}

	data.Xml = types.StringValue(xml)
	data.State = types.StringValue(ilibvirt.DomainStateToString(state))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DomainResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data DomainResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// (No-op por enquanto)
	tflog.Debug(ctx, "Domain update requested", map[string]interface{}{
		"name": data.Name.ValueString(),
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DomainResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data DomainResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Deleting libvirt domain", map[string]interface{}{
		"uuid": data.Id.ValueString(),
		"name": data.Name.ValueString(),
	})

	// Get domain by UUID
	conn := r.client.GetConnection()
	dom, err := conn.LookupDomainByUUIDString(data.Id.ValueString())
	if err != nil {
		// Domain might already be deleted
		tflog.Debug(ctx, "Domain not found during deletion, assuming already deleted")
		return
	}
	defer dom.Free()

	// Stop domain if running (use as constantes do binding oficial)
	state, _, err := dom.GetState()
	if err == nil && state == glibvirt.DOMAIN_RUNNING {
		tflog.Debug(ctx, "Stopping running domain before deletion")
		if err := dom.Destroy(); err != nil {
			resp.Diagnostics.AddError("Domain Stop Error",
				fmt.Sprintf("Unable to stop domain: %s", err))
			return
		}
	}

	// Undefine domain
	if err := dom.Undefine(); err != nil {
		resp.Diagnostics.AddError("Domain Delete Error",
			fmt.Sprintf("Unable to undefine domain: %s", err))
		return
	}

	tflog.Debug(ctx, "Domain deleted successfully")
}

func (r *DomainResource) generateBasicXML(name string, memory int64, vcpu int64) string {
	return fmt.Sprintf(`<domain type='kvm'>
  <name>%s</name>
  <memory unit='KiB'>%d</memory>
  <currentMemory unit='KiB'>%d</currentMemory>
  <vcpu placement='static'>%d</vcpu>
  <os>
    <type arch='x86_64' machine='pc'>hvm</type>
    <boot dev='hd'/>
  </os>
  <features>
    <acpi/>
    <apic/>
  </features>
  <cpu mode='host-model'/>
  <clock offset='utc'/>
  <on_poweroff>destroy</on_poweroff>
  <on_reboot>restart</on_reboot>
  <on_crash>destroy</on_crash>
  <devices>
    <emulator>/usr/bin/qemu-system-x86_64</emulator>
    <controller type='pci' index='0' model='pci-root'/>
  </devices>
</domain>`, name, memory, memory, vcpu)
}
