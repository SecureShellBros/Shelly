#!/bin/bash

cd http-ssh/
npm run dev &

cd ../remoteServer/
go run . &

wait
