#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 ]]; then
    echo "Usage: $0 <branch>" >&2
    exit 1
fi

git push origin "$1:$1"