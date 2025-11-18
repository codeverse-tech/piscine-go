#!/bin/bash

# Define the API endpoint URL
API_URL="https://acad.learn2earn.ng/assets/superhero/all.json"

# Define the subject ID we are looking for
SUBJECT_ID=70

# Use curl to fetch the JSON data.
curl -s "$API_URL" | jq ".[] | select(.id == $SUBJECT_ID) | .name"
