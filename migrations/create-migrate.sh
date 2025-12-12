#!/usr/bin/env bash
set -euo pipefail

DIR="migrations"

# pega o último número
LAST=$(ls $DIR | grep -E '^[0-9]+' | sort | tail -1 | cut -d'_' -f1)
NEXT=$(printf "%04d" $((10#$LAST + 1)))

NAME=$1

touch "${DIR}/${NEXT}_${NAME}.up.sql"
touch "${DIR}/${NEXT}_${NAME}.down.sql"

echo "Criado:"
echo "  ${DIR}/${NEXT}_${NAME}.up.sql"
echo "  ${DIR}/${NEXT}_${NAME}.down.sql"
