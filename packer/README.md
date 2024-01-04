# Packer DigitalOcean Image Creation

# Pre-reqs

* clone this repo
* Install [packer](https://developer.hashicorp.com/packer/install)

# Build your image

* `cd flock/packer`
* Most of the description of our image is in builder.json:
  * all the commands and installing all the deps of flock
* To create the image:
  * `packer init .`
  * `packer build builder.json`
* Note that we're using json files but the future looks like hcl files. 
* #NOTE at some point we might consider migrating to another image builder 
