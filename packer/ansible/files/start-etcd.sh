#!/bin/bash

source /etc/profile.d/etcd.profile

 /usr/local/bin/etcd  --name ${ETCD_NAME} \
         --data-dir=/var/lib/etcd  \
         --initial-advertise-peer-urls  http://${ETCD_HOST_IP}:2380 \
         --listen-peer-urls http://0.0.0.0:2380 \
         --listen-client-urls http://${ETCD_HOST_IP}:2379,http://127.0.0.1:2379 \
         --advertise-client-urls http://${ETCD_HOST_IP}:2379 \
         --initial-cluster-token etcd-cluster-break-2 \
         --initial-cluster db-etcd-sfo2-dev-0=http://104.248.79.151:2380,db-etcd-sfo2-dev-1=http://104.248.79.83:2380,db-etcd-sfo2-dev-2=http://104.248.79.184:2380 \
         --initial-cluster-state new \
         --heartbeat-interval 1000 \
         --election-timeout 5000