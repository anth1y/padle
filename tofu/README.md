# OpenTofu provisioning

## Pre-reqs 

* clone this repo
* see packer readme to build the image
* install [opentofu](https://opentofu.org/docs/intro/install/)

## Provision your Dev Environment

* `$ cd padle/tofu`
* `$ tofu init`
* `$ tofu plan -var=pvt_key=~/.ssh/id_* -var=do_token=dop_v1_* ` # If everything looks right proceed
* `$ tofu apply -var=pvt_key=~/.ssh/id_* -var=do_token=dop_v1_* ` # You'll need to type yes to approve the apply

## Cleaning up

```
❯ tofu state  list
data.digitalocean_ssh_key.anth1ys_key
data.digitalocean_ssh_key.nells_key
digitalocean_droplet.padle-sfo2-dev
digitalocean_vpc.padle_sfo2_vpc

❯ tofu taint digitalocean_droplet.padle-sfo2-dev

``` 
* The above marks a droplet for removal.
* Then you'll need to tofu plan & tofu apply to replace the node with a new instance.
  Or comment out the code in instances.tf which will not replace the node.


