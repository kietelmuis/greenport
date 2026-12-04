## start at port 8080

`go run .`

## load test db

`sqlite3 greenport.db < test.sql`

## add a page editor

`go run . add-editor <email> <organizer_id>` (the password is read from stdin). Editors log in at `#/inloggen` and can only change activities of their organizer.

## change the database schema

Edit the structs in `db/models.go`. The database is updated on startup. If that fails, delete `greenport.db` and start again.
