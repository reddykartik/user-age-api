user-age-api
---

1. Environment setup
- Downlaod nix and enable flakes

```bash
sudo dnf install nix
# optional (if not enabled)
sudo echo "experimental-features = nix-command flakes" >>
/etc/nix/nix.conf
# Start development shell
nix develop
```

- Postgres 
```bash
export PGDATA="$PWD/.postgres"
mkdir -p "$PGDATA"
# optional (if not initialized)
initdb -D "$PGDATA"
# starting postgres server
pg_ctl -D "$PGDATA" -o "-k $PGDATA" -l "$PGDATA/postgres.log" start
# verify if server running or not
ls -al "$PGDATA" | grep PGSQL
# .s.PGSQL.5432
# .s.PGSQL.5432.lock
tail -30 "$PGDATA/postgres.log"
# LOG:  database system is ready to accept connections
pg_isready -h "$PGDATA"
# .postgres:5432 - accepting connections
# stop the postgres server
pg_ctl -D "$PGDATA" stop
```

