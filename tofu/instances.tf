resource "digitalocean_droplet" "flockdev_1" {
image = "ubuntu-22-04-x64"
name = "flockdev_1"
size = "s-1vcpu-1gb"
region = "sfo2"
ssh_keys = [
  data.digitalocean_ssh_key.nells_key.id,
  data.digitalocean_ssh_key.anth1ys_key.id
 ]
 vpc_uuid = digitalocean_vpc.flock_sfo2_dev.id
}
