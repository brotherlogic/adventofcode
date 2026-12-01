#!/bin/bash

# Ensure the 'adventofcode' session exists
if ! tmux has-session -t adventofcode 2>/dev/null; then
  # Create a new session named 'adventofcode', detached
  cd /workspaces/adventofcode
  tmux new-session -d -s adventofcode
fi
