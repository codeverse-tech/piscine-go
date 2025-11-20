#!/bin/bash
find . -type f -o type d | wc -1
find . -type f -o -type d | wc -l