#!/bin/bash

API_URL="https://acad.learn2earn.ng/assets/superhero/all.json"
SUBJECT_ID=70
curl -s "$API_URL" | jq ".[] | select(.id == $SUBJECT_ID) | .name"
