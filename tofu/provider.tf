terraform {
  required_providers {
    digitalocean = {
      source  = "digitalocean/digitalocean"
      version = "~> 2.0"
    }
  }
  backend "s3" {
    endpoint = "flock-bucket.sfo3.digitaloceanspaces.com"
    key = "terraform.tfstate"
    bucket = "flock-bucket"
    region = "sfo3"
    skip_credentials_validation = true
    skip_metadata_api_check     = true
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
