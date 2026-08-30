#!/bin/bash

protoc --go-grpc_out=. flockstor.proto 
protoc --go_out=. flockstor.proto 