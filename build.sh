#!/bin/bash

set -e

ver=`cat version.txt`-`git rev-parse --short HEAD`

rm -f mixch-dl mixch-dl.exe mixch-dl-linux-x86-64.zip mixch-dl-windows-x86-64.zip

set -x

go test mixch-dl/mixch \
   mixch-dl/m3u8 \
   mixch-dl/twitcasting \
   mixch-dl/chzzk

go build -o mixch-dl -ldflags "-X main.programVersion=$ver"

zip mixch-dl-linux-x86_64.zip mixch-dl

GOOS=windows go build -o mixch-dl.exe -ldflags "-X main.programVersion=$ver"

zip mixch-dl-windows-x86_64.zip mixch-dl.exe

rm mixch-dl
GOOS=linux GOARCH=arm64 go build -o mixch-dl -ldflags "-X main.programVersion=$ver"

zip mixch-dl-linux-arm64.zip mixch-dl