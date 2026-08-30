resource "digitalocean_vpc" "padle2_sfo2_vpc" {
  name   = "padledev-sfo2-network2"
  region = "sfo2"
}

resource "digitalocean_droplet" "padle-sfo2" {
  image  = "151778748"
  name   = "padle-sfo2-dev"
  size   = "s-1vcpu-1gb"
  region = "sfo2"
  ssh_keys = [
    data.digitalocean_ssh_key.nells_key.id,
    data.digitalocean_ssh_key.anth1ys_key.id
  ]

  vpc_uuid = digitalocean_vpc.padle2_sfo2_vpc.id

}

resource "digitalocean_droplet" "db_etcd_sfo2_dev" {
  image  = "151778767"
  name   = "db-etcd-sfo2-dev"
  count  = 3
  size   = "s-2vcpu-4gb"
  region = "sfo2"
  ssh_keys = [
    data.digitalocean_ssh_key.nells_key.id,
    data.digitalocean_ssh_key.anth1ys_key.id
  ]

  vpc_uuid = digitalocean_vpc.padle2_sfo2_vpc.id

}



resource "digitalocean_record" "db_etcd_sfo2_dev" {
  value = digitalocean_droplet.db_etcd_sfo2_dev[count.index].ipv4_address_private
  count = 3
  domain = "padle.software"
  type = "A"
  name = "${digitalocean_droplet.db_etcd_sfo2_dev[count.index].name}" 
}
