#!/bin/bash

curl -s https://acad.learn2earn.ng/assests/superhero/all.json \
| jq '.[] | select(.id == 170) | .name, .power, .gender'