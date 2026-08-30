#!/bin/bash

# todo
echo "YOU CAN ONLY RUN THIS FROM THE PADLESTOR FOLDER" 


(go run . --port=8081)&

id1=$!
(go run . --port=8082 --connect-to=8081)&
id2=$!


echo "id1: $id1"
echo "id2: $id2"
# TODO: add something to the raft cluster (a value???)
# via flockctl

echo "sleeping for 5 seconds"
sleep 5
kill $id1
kill $id2


