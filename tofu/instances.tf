resource "digitalocean_vpc" "flock_sfo2_vpc" {
  name   = "flockdev-sfo2-network"
  region = "sfo2"
}

resource "digitalocean_droplet" "flock-sfo2-dev" {
  image  = "flock-sfo2-dev-1704049365"
  name   = "flock-sfo2-dev"
  size   = "s-1vcpu-1gb"
  region = "sfo2"
  ssh_keys = [
    data.digitalocean_ssh_key.nells_key.id,
    data.digitalocean_ssh_key.anth1ys_key.id
  ]

  vpc_uuid = digitalocean_vpc.flock_sfo2_vpc.id

}
