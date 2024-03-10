resource "digitalocean_vpc" "flock2_sfo2_vpc" {
  name   = "flockdev-sfo2-network2"
  region = "sfo2"
}

resource "digitalocean_droplet" "flock-sfo2-dev" {
  image  = "151755770"
  name   = "flock-sfo2-dev"
  size   = "s-1vcpu-1gb"
  region = "sfo2"
  ssh_keys = [
    data.digitalocean_ssh_key.nells_key.id,
    data.digitalocean_ssh_key.anth1ys_key.id
  ]

  vpc_uuid = digitalocean_vpc.flock2_sfo2_vpc.id

}

resource "digitalocean_droplet" "db-etcd-sfo2-dev" {
  image  = "151756379"
  name   = "db-etcd-sfo2-dev"
  count  = 3
  size   = "s-2vcpu-4gb"
  region = "sfo2"
  ssh_keys = [
    data.digitalocean_ssh_key.nells_key.id,
    data.digitalocean_ssh_key.anth1ys_key.id
  ]

  vpc_uuid = digitalocean_vpc.flock2_sfo2_vpc.id

}
