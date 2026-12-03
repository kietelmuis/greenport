## start at port 8080

`go run .`

## load test db

`sqlite3 greenport.db < test.sql`

## add a page editor

`go run . add-editor <email> <organizer_id>` (the password is read from stdin). Editors log in at `#/inloggen` and can only change activities of their organizer.

## change the database schema

Edit `ent/schema/schema.go`, then run `go generate ./ent` and commit the generated code.
