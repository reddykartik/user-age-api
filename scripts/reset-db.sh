#!/usr/bin/env bash
set -e 

# using postgres(nix)
# psql
# "$DATABASE_URL"
# -c "
# truncate table users
# restart identity
# cascade;
# "
# 
# goose
# -dir db/migrations
# postgres
# "$DATABASE_URL"
# up

# using postgres(docker)
docker compose exec postgres
psql
-U postgres
-d users_api
-c "
truncate table users
restart identity
cascade;
"

docker compose exec api
goose 
-dir db/migrations
up

echo "database reset complete"

