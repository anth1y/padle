packer {
  required_plugins {
    digitalocean = {
      version = ">= 1.0.4"
      source  = "github.com/digitalocean/digitalocean"
    }
    ansible = {
      version = ">= 1.1.1"
      source  = "github.com/hashicorp/ansible"
    }
  }
}

variable "do_token" {
  type    = string
  default = env("DO_TOKEN")
}
# "timestamp" template function replacement
locals { timestamp = regex_replace(timestamp(), "[- TZ:]", "") }

# source blocks are generated from your builders; a source can be referenced in
# build blocks. A build block runs provisioner and post-processors on a
# source. Read the documentation for source blocks here:
# https://www.packer.io/docs/templates/hcl_templates/blocks/source
source "digitalocean" "etcd_host" {
  api_token     = "${var.do_token}"
  droplet_name  = "db-etcd-sfo2-dev"
  image         = "ubuntu-22-04-x64"
  region        = "sfo2"
  size          = "s-2vcpu-4gb"
  snapshot_name = "db-etcd-sfo2-dev-${local.timestamp}"
  ssh_username  = "root"
}

# a build block invokes sources and runs provisioning steps on them. The
# documentation for build blocks can be found here:
# https://www.packer.io/docs/templates/hcl_templates/blocks/build
build {
  sources = ["source.digitalocean.etcd_host"]
  provisioner "shell" {
    script = "./ansible/install_ansible.sh"
  }
  provisioner "file" {
    source = "ansible/files/etcd.service"
    destination = "/etc/systemd/system/etcd.service"
  }
  provisioner "file" {
    source = "ansible/files/etcd.profile"
    destination = "/etc/profile.d/etcd.profile"
  }
  provisioner "file" {
    source = "ansible/files/start-etcd.sh"
    destination = "/usr/local/bin/start-etcd.sh"
  }
  provisioner "ansible-local" {
    playbook_file = "./ansible/etcd.yml"
    extra_arguments = [
      "-vvvv",
    ]
  }
}
