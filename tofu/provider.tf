terraform {
  required_providers {
    digitalocean = {
      source  = "digitalocean/digitalocean"
      version = "~> 2.0"
    }
  }
}

variable "do_token" {}
#variable "pvt_key" {}

provider "digitalocean" {
  token = var.do_token
}

data "digitalocean_ssh_key" "nells_key" {
  name = "nells_key"
}

data "digitalocean_ssh_key" "anth1ys_key" {
  name = "anth1ys_key"
}
