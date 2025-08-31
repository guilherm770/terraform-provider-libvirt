# Terraform Libvirt Provider

Um provider Terraform customizado para gerenciar recursos libvirt (KVM/QEMU).

## Pré-requisitos

- Go 1.21 ou superior
- Terraform CLI 1.0 ou superior
- libvirt instalado e configurado
- Bibliotecas de desenvolvimento libvirt

## Instalação das Dependências

### Ubuntu/Debian
```bash
sudo apt-get update
sudo apt-get install libvirt-dev libvirt-daemon-system qemu-kvm
sudo usermod -a -G libvirt $USER
sudo systemctl enable libvirtd
sudo systemctl start libvirtd
```

### Fedora
```bash
sudo dnf install libvirt-devel libvirt-daemon-kvm qemu-kvm
sudo usermod -a -G libvirt $USER
sudo systemctl enable libvirtd
sudo systemctl start libvirtd
```

### macOS
```bash
brew install libvirt qemu
```

## Build e Instalação

1. Clone o repositório:
```bash
git clone <seu-repo>
cd terraform-provider-libvirt
```

2. Build e instale o provider:
```bash
make install
```

## Uso

### Configuração Básica

```hcl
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

resource "libvirt_domain" "example" {
  name   = "my-vm"
  memory = 2097152  # 2GB in KiB
  vcpu   = 2
}
```

### Recursos Disponíveis

#### libvirt_domain

Gerencia domínios libvirt (máquinas virtuais).

**Argumentos:**
- `name` (obrigatório) - Nome do domínio
- `memory` (opcional) - Memória em KiB (padrão: 1048576 = 1GB)
- `vcpu` (opcional) - Número de vCPUs (padrão: 1)
- `xml` (opcional) - XML completo do domínio

**Atributos Computados:**
- `id` - UUID do domínio
- `state` - Estado atual do domínio
- `xml` - XML completo do domínio

### Data Sources

#### libvirt_domain

Lê informações de domínios existentes.

```hcl
data "libvirt_domain" "existing" {
  name = "my-existing-vm"
}

output "domain_xml" {
  value = data.libvirt_domain.existing.xml
}
```

## Desenvolvimento

### Comandos Úteis

```bash
# Build do provider
make build

# Instalar localmente
make install

# Executar testes
make test

# Testes de aceitação
make testacc

# Formatação de código
make fmt

# Análise de código
make vet

# Limpar build artifacts
make clean
```

### Estrutura do Projeto

```
terraform-provider-libvirt/
├── main.go                           # Entry point
├── internal/
│   ├── provider/                     # Provider implementation
│   │   ├── provider.go              # Main provider
│   │   ├── domain_resource.go       # Domain resource
│   │   └── domain_data_source.go    # Domain data source
│   └── libvirt/                     # Libvirt client
│       └── client.go                # Client wrapper
├── examples/                        # Usage examples
│   ├── basic/
│   └── advanced/
├── docs/                           # Documentation
└── Makefile                        # Build automation
```

## Troubleshooting

### Erro de Permissão Libvirt

Se você receber erros de permissão ao conectar ao libvirt:

```bash
# Adicione seu usuário ao grupo libvirt
sudo usermod -a -G libvirt $USER

# Faça logout e login novamente, ou:
newgrp libvirt
```

### Erro de Conexão

Verifique se o libvirt está rodando:

```bash
sudo systemctl status libvirtd
sudo systemctl start libvirtd  # se não estiver rodando
```

### Erro de Build

Certifique-se de que as bibliotecas de desenvolvimento estão instaladas:

```bash
# Ubuntu/Debian
sudo apt-get install libvirt-dev pkg-config

# Fedora
sudo dnf install libvirt-devel pkg-config
```

## Limitações Atuais

- Implementação básica com recursos mínimos
- Apenas domínios suportados (sem volumes, redes)
- XML gerado é muito básico
- Sem suporte a hot-plugging de recursos

## Contribuindo

1. Faça fork do projeto
2. Crie uma branch para sua feature
3. Implemente os testes
4. Execute `make validate` antes de enviar
5. Submeta um pull request

## Licença

MIT License
