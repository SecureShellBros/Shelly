#!/bin/bash

cd ./website/http-ssh/
npm run dev &

cd ../../remoteServer/
go run . &

wait