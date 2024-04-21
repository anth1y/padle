#!/bin/bash

source /etc/profile.d/etcd.profile
echo "${ETCD_HOST_IP} ${ETCD_NAME} ${ETCD_NAME}" >> /etc/hosts

 /usr/local/bin/etcd  --name ${ETCD_NAME} \
   	 --data-dir=/var/lib/etcd  \
	 --initial-advertise-peer-urls http://${ETCD_HOST_IP}:2380 \
   	 --listen-peer-urls http://${ETCD_HOST_IP}:2380 \
   	 --listen-client-urls http://${ETCD_HOST_IP}:2379,http://127.0.0.1:2379 \
	 --advertise-client-urls http://${ETCD_HOST_IP}:2379 \
   	 --initial-cluster-token etcd-cluster-1 \
	 --initial-cluster db-etcd-sfo2-dev-1=http://db-etcd-sfo2-dev-1:2380,db-etcd-sfo2-dev-2=http://db-etcd-sfo2-dev-2:2380,db-etcd-sfo2-dev-3=http://db-etcd-sfo2-dev-3:2380 \
   	 --initial-cluster-state new \
	 --heartbeat-interval 1000 \
   	 --election-timeout 5000
