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

# Create a simple domain
resource "libvirt_domain" "test" {
  name   = "terraform-test-vm"
  memory = 1048576  # 1GB in KiB
  vcpu   = 1
}

# Output domain information
output "domain_id" {
  value = libvirt_domain.test.id
}

output "domain_state" {
  value = libvirt_domain.test.state
}
