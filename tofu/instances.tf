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

resource "digitalocean_droplet" "db_etcd_sfo2_dev" {
  image  = "154525698"
  name   = "db-etcd-sfo2-dev-${count.index}"
  count  = 3
  size   = "s-2vcpu-4gb"
  region = "sfo2"
  ssh_keys = [
    data.digitalocean_ssh_key.nells_key.id,
    data.digitalocean_ssh_key.anth1ys_key.id
  ]
  provisioner "remote-exe" {
    inline = [
     "source /etc/profile.d/etcd.profile"
    ]
  }
  vpc_uuid = digitalocean_vpc.flock2_sfo2_vpc.id

}



resource "digitalocean_record" "db_etcd_sfo2_dev" {
  value = digitalocean_droplet.db_etcd_sfo2_dev[count.index].ipv4_address_private
  count = 3
  domain = "flock.software"
  type = "A"
  name = "${digitalocean_droplet.db_etcd_sfo2_dev[count.index].name}" 
}


