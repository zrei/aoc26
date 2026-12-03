#!/bin/bash

if [ ! -d aocCommon ]; then
    git clone git@github.com:zrei/aocCommon.git
fi

cd aocCommon
make main
