terraform {
  required_providers {
    libvirt = {
      source = "local.dev/hashicorp/libvirt"
      version = "1.0.0"
    }
  }
}

provider "libvirt" {
  uri = "qemu:///system"
}

# Create multiple domains with different configurations
resource "libvirt_domain" "web_server" {
  name   = "web-server"
  memory = 2097152  # 2GB
  vcpu   = 2
}

resource "libvirt_domain" "database" {
  name   = "database"
  memory = 4194304  # 4GB
  vcpu   = 4
}

# Use data source to read existing domain
data "libvirt_domain" "web_server_data" {
  name = libvirt_domain.web_server.name
}

# Outputs
output "web_server_info" {
  value = {
    id    = libvirt_domain.web_server.id
    state = libvirt_domain.web_server.state
  }
}

output "database_info" {
  value = {
    id    = libvirt_domain.database.id
    state = libvirt_domain.database.state
  }
}

output "web_server_xml" {
  value = data.libvirt_domain.web_server_data.xml
}
