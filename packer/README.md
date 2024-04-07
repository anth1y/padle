# Packer DigitalOcean Image Creation

## Pre-reqs

* clone this repo
* Install [packer](https://developer.hashicorp.com/packer/install)
* Add `packer_do_token` to your environment 

## Build your image

* `cd flock/packer`
* Most of the description of our image is in builder.json:
  * all the commands and installing all the deps of flock
* To create the image:
  * `packer init <etcd/flock.json.pkr.hcl>`
  * `packer build -var=do_token=$token <etcd/flock.json.pkr.hcl>`
* PLAY CLOSE ATTENTION TO THE LOG OUTPUT FROM ABOVE
* You'll need the image ID `--> digitalocean: A snapshot was created: 'flock-sfo2-dev-1704569315' (ID: 147671355) in regions 'sfo2'`
* copy the image ID over to terraform in `instances.tf`
* Note that we're using json files but the future looks like hcl files. 
* #NOTE at some point we might consider migrating to another image builder 

## Current images

* you can see current images by navigating to this [page](https://cloud.digitalocean.com/images/snapshots/droplets?i=2b4d9e)
* or utilizing `doctl compute image list` 

## Deleting images

* Install [doctl](https://docs.digitalocean.com/reference/doctl/how-to/install/) or use the Digital Ocean console
* `doctl compute image list`
* Select the image id that you want to delete in the id column
* `doctl compute image delete $id_number`
