#!/bin/bash

ETCD_HOST_IP=$(ip addr show eth1 | grep "inet\b" | awk '{print $2}' | cut -d/ -f1)
ETCD_NAME=$(/bin/hostname -s)
