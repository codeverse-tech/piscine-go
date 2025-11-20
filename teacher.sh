#!/bin/bash

# Step 1 — find interview number (adapt the grep/cut to your own previous solution)
INTERVIEW_NUMBER=$(  your command here that extracts ONLY the number  )

# Step 2 — print the number
echo "$INTERVIEW_NUMBER"

# Step 3 — print content of that interview
cat path/to/interviews/interview"$INTERVIEW_NUMBER"

# Step 4 — print the main suspect
echo "$MAIN_SUSPECT"
