#!/bin/bash

# todo
echo "YOU CAN ONLY RUN THIS FROM THE FLOCKSTOR FOLDER" 


fork go run . --port=8081
fork go run . --port=8082 --connect-to=8081


# TODO: add something to the raft cluster (a value???)
# via flockctl


