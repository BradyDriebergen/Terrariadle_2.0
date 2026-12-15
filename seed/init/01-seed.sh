#!/bin/bash
set -euo pipefail

for f in /seed-data/*.json; do
  coll=$(basename "$f" .json)
  echo "seeding $coll"
  mongoimport --db "$DB_NAME" --collection "$coll" --file "$f" --jsonArray
done