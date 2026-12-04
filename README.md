## start at port 8080

`go run .`

## load test db

`sqlite3 greenport.db < test.sql`

## add a page editor

`go run . add-editor <email> <organizer_id>` (the password is read from stdin). Editors log in at `#/inloggen` and can only change activities of their organizer.

## change the database schema

Edit the structs in `db/models.go`. The database is updated on startup. If that fails, delete `greenport.db` and start again.

## docker

Deployment, on port 8081. The database is kept in a volume across updates:

`docker compose up -d --build`

Testing, on port 8082. Every update starts with a fresh database, seeded from `test.sql` and then `dummy.sql`:

`docker compose -f compose.dev.yaml up -d --build`
