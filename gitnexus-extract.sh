#!/bin/bash

PROJECT_NAME=$(basename "$(pwd)" | cut -d. -f1)

if [ $# -eq 0 ]; then
    zip -r "$PROJECT_NAME.zip" .claude .gitnexus AGENTS.md CLAUDE.md
    echo "zip created here: $PROJECT_NAME.zip"
else
    DESTINY_FOLDER=$1
    mkdir -p "$DESTINY_FOLDER"
    zip -r "$DESTINY_FOLDER/$PROJECT_NAME.zip" .claude .gitnexus AGENTS.md CLAUDE.md
    echo "zip created at: $DESTINY_FOLDER/$PROJECT_NAME.zip"
fi