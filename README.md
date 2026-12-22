# Greenport

Activity catalogue for Greenport Noord-Holland: a Go API with a Preact frontend.

## Requirements

- Go 1.27 or newer
- `sqlite3` CLI (for loading the seed files and inspecting the database)
- Docker with Compose (optional, for the container setup)

## Run locally

From the repository root:

```sh
go mod download
go run .
```

The server starts on <http://localhost:8080>. On first start it creates
`greenport.db` and applies the schema automatically, so there is no separate
database-creation or migration step.

Static files are served from `./public`, so run the command from the repository
root.

### Load the test data

Stop the server first, then load the seed files:

```sh
sqlite3 greenport.db < test.sql   # base data, sample activities
sqlite3 greenport.db < dummy.sql  # 500 extra dummy activities
```

Start the server again with `go run .`.

`test.sql` needs the tables that `go run .` created, so run the server once
before loading it. `dummy.sql` reuses the organizers and lookup values from
`test.sql`, so load it afterwards.

### Optional larger demo set

`scripts/demo_activities.sql` adds about 500 generated activities with `demo-`
card codes:

```sh
sqlite3 greenport.db < scripts/demo_activities.sql
```

Remove them again with:

```sh
sqlite3 greenport.db "DELETE FROM activities WHERE card_code LIKE 'demo-%';"
```

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `GREENPORT_DB` | `greenport.db` | Path to the SQLite database file. |
| `GREENPORT_EMAIL` | none, required | Email of the shared account. |
| `GREENPORT_PASSWORD_HASH` | none, required | bcrypt hash of its password. |

Variables can also go in a `.env` file in the working directory (it is not
committed). Variables that are already set win over the file.
Start from the example: `cp .env.example .env`.

## Editing activities

There is one shared account for the whole site. It can edit every activity,
including its organizer. Organizations have no accounts. Log in at
<http://localhost:8080/#/inloggen>. Several people can be logged in at once.

The password itself is never stored, only its hash. Print the hash for a
password (read from stdin, minimum 8 characters) with:

```sh
go run . hash-password
```

Then put it in `.env`. Wrap the hash in single quotes, because it contains `$`:

```sh
GREENPORT_EMAIL=info@example.org
GREENPORT_PASSWORD_HASH='$2a$10$...'
```

The server does not start without both. In `compose.yaml` write each `$` of the
hash as `$$`.

## Proposing activities

Anyone can propose a new activity at <http://localhost:8080/#/activiteit-voorstellen>,
without an account. The answers are mailed to the project owner and nothing is
stored; the owner adds the activity by hand.

The form needs all six mail settings, in `.env` or the environment:

```sh
GREENPORT_SMTP_HOST=smtp.example.org
GREENPORT_SMTP_PORT=587
GREENPORT_SMTP_USER=greenport@example.org
GREENPORT_SMTP_PASSWORD='change-me'
GREENPORT_SMTP_FROM=greenport@example.org
GREENPORT_PROPOSAL_TO=owner@example.org
```

`GREENPORT_SMTP_FROM` and `GREENPORT_PROPOSAL_TO` are bare addresses, without a
name. While a setting is missing or invalid the form says it is not available;
if only some are set, the server names the others in a warning at startup.

Set `GREENPORT_PUBLIC_URL` to the address of the site to get a confirm button
in the mail. Every proposal is stored until it is confirmed or rejected, for at
most 90 days, and is also listed under "Voorstellen" for whoever is logged in.
The button opens a page on the site; confirming there adds the activity,
including the contact person and email, and the organizer if it is new. Anyone
who has the mail can confirm or reject, without logging in.

Port 465 uses TLS from the start. Other ports, such as 587, must offer
STARTTLS; only a mail server on `localhost` may be used without encryption.

Sending also takes a robot check: the browser solves a small proof of work, with
no outside service or keys. It stops simple spam scripts, not a determined one.
Browsers only allow it over HTTPS or on `localhost`.

To use Google reCAPTCHA v3 instead, set `GREENPORT_RECAPTCHA_SITE_KEY` and
`GREENPORT_RECAPTCHA_SECRET`, and add the site's domain to the key. Visitors'
browsers then load Google's script on the form.

A visitor can send at most 3 proposals per hour per IP address (per /64 for
IPv6). Behind a reverse proxy all visitors share the proxy's address, and so
share that limit.

## Change the database schema

Edit the structs in `db/models.go`. The schema is migrated automatically on
startup. If a migration fails, delete the development database and start again:

```sh
rm greenport.db
go run .
```

This deletes all local data; take a backup first if you need it.

## Docker

### Deployment (port 8081)

```sh
docker compose up -d --build
```

The database lives in the `greenport-data` volume and survives rebuilds and
restarts. The first start seeds `test.sql` and `dummy.sql`.

To reset the deployment database:

```sh
docker compose down -v
```

### Testing (port 8082)

```sh
docker compose -f compose.dev.yaml up -d --build
```

This setup has no volume: every update starts from a fresh database seeded with
`test.sql` and `dummy.sql`.

## Project layout

- `main.go` – server setup and routes
- `activity/` – activity queries and HTTP handlers
- `proposal/` – public activity proposal form, sent by email
- `auth/` – shared account login and sessions
- `db/` – database connection and models
- `public/` – frontend (Preact components, CSS, images)
- `test.sql`, `dummy.sql` – seed data
- `scripts/` – generator for the larger demo data set
