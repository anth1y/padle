resource "digitalocean_vpc" "flock2_sfo2_vpc" {
  name   = "flockdev-sfo2-network2"
  region = "sfo2"
}

resource "digitalocean_droplet" "flock-sfo2" {
  image  = "151778748"
  name   = "flock-sfo2-dev"
  size   = "s-1vcpu-1gb"
  region = "sfo2"
  ssh_keys = [
    data.digitalocean_ssh_key.nells_key.id,
    data.digitalocean_ssh_key.anth1ys_key.id
  ]

  vpc_uuid = digitalocean_vpc.flock2_sfo2_vpc.id

}


resource "random_string" "lower" {
  length = 5
  upper = false
  lower = true
  numeric = true
  special = false
}

resource "digitalocean_droplet" "db_etcd_sfo2" {
  image  = "151778767"
  name   = "db-etcd-sfo2-${random_string.lower.result}"
  count  = 3
  size   = "s-2vcpu-4gb"
  region = "sfo2"
  ssh_keys = [
    data.digitalocean_ssh_key.nells_key.id,
    data.digitalocean_ssh_key.anth1ys_key.id
  ]

  vpc_uuid = digitalocean_vpc.flock2_sfo2_vpc.id

}

resource "digitalocean_domain" "default" {
  name = "flock.software"
}

resource "digitalocean_record" "db_etcd_sfo2_dev" {
  count = 3
  domain = digitalocean_domain.default.id
  type = "A"
  name = "${digitalocean_droplet.db_etcd_sfo2[count.index].name}" 
}
