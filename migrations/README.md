# Migrations

[golang-migrate](https://github.com/golang-migrate/migrate) SQL files, applied at startup when `feature.Database` and `feature.Migration` are on.

```
000001_create_users.up.sql
000001_create_users.down.sql
```

Numbers only grow; never edit a file that has already been applied. A file may hold several statements. They are embedded in the binary: rebuild after changing them.
