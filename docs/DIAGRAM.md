┌───────────────┐      terraform init/plan/apply        ┌──────────────────────────┐
│   HCL (.tf)   │ ─────────────────────────────────────> │   Terraform Core (CLI)   │
└──────┬────────┘                                       └───────────┬──────────────┘
       │                                                             │ carrega provider (address)
       │  required_providers { libvirt = "local.dev/hashicorp/libvirt" }       
       │                                                             ▼
       │                                           ┌─────────────────────────────────┐
       │                                           │  Seu binário (providerserver)  │
       │                                           │  main.go (Address + Serve)     │
       │                                           └───────────┬────────────────────┘
       │                                                       │
       │                                  Provider.Metadata()  │  TypeName="libvirt", Version
       │                                  Provider.Schema()    │  uri (opcional)
       │                                  Provider.Configure() │  cria cliente libvirt
       │                                                       ▼
       │                                 ┌────────────────────────────────────────┐
       │                                 │ LibvirtProvider (provider.go)         │
       │                                 │ ResourceData/DataSourceData = *Client │
       │                                 └───────────┬───────────────────────────┘
       │                                             │
       │                          (por recurso no grafo do Terraform)
       │                                             ▼
       │                           ┌─────────────────────────────────────┐
       │                           │ libvirt_domain (DomainResource)     │
       │    create/ read/ update/  │ - Schema: id,name,memory,vcpu,xml   │
       │    delete chamadas  ─────>│ - Create(): DefineXML, UUID, State  │
       │                           │ - Read(): Lookup by UUID, XML,State │
       │                           │ - Update(): no-op                   │
       │                           │ - Delete(): Destroy (se running),   │
       │                           │             Undefine                │
       │                           └──────────────────┬──────────────────┘
       │                                              │ usa conexão
       │                                              ▼
       │                           ┌─────────────────────────────────────┐
       │                           │  ilibvirt.Client (internal/libvirt) │
       │                           │  { conn *glibvirt.Connect, mu }     │
       │                           │  NewClient/Close/IsAlive/Reconnect  │
       │                           └──────────────────┬──────────────────┘
       │                                              │ binding oficial
       │                                              ▼
       │                            libvirt.org/go/libvirt  (CGo)  ───────> libvirtd/QEMU/KVM
       │
       │  (data source)
       │                           ┌─────────────────────────────────────┐
       └──────────────────────────> │ data "libvirt_domain" (DataSource) │
                                   │ - Read(): Lookup by Name, UUID/XML │
                                   └─────────────────────────────────────┘
