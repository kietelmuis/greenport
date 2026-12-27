# Test plan

A manual run through the proposal process, from submitting an activity to seeing
it in the catalogue. It takes three roles:

- **Organization**: proposes an activity, without an account
- **Product owner**: reviews the proposal
- **User**: a visitor, such as a teacher, who browses the catalogue

## Setup

1. Fill in the mail settings, `GREENPORT_PROPOSAL_TO`, `GREENPORT_PUBLIC_URL`
   and the shared account in `.env`, see the [README](../README.md).
2. Start the site with `go run .` and load the test data.
3. Have the mailbox of `GREENPORT_PROPOSAL_TO` open.

One IP address can send 3 proposals per hour. Restart the server to reset this.

## Organization

| # | Step | Expected result | Pass |
| --- | --- | --- | --- |
| O1 | On the catalogue page, click "Activiteit voorstellen" | The form opens, without logging in | |
| O2 | Submit the empty form | Nothing is sent; the first missing field is pointed out | |
| O3 | Fill in the required fields, but leave "Thema" empty, and submit | A message asks for the theme; the answers are kept | |
| O4 | Choose a theme and submit | "Bedankt, je voorstel is verstuurd" | |
| O5 | Search the catalogue for the title | The activity is not there yet | |

## Product owner

| # | Step | Expected result | Pass |
| --- | --- | --- | --- |
| P1 | Open the mail about the proposal from O4 | It shows the answers and the contact person | |
| P2 | Click "Bevestigen en plaatsen" in the mail | A review page opens; nothing is published yet | |
| P3 | Click "Toevoegen aan catalogus" | "De activiteit staat in de catalogus" | |
| P4 | Open the mail link again | The link is reported as expired or already used | |
| P5 | Send a second proposal, log in and open "Voorstellen" | The second proposal is listed | |
| P6 | Open it, click "Afwijzen" and accept the warning | It is removed from the list and not added to the catalogue | |
| P7 | Open the activity from P3, click the pencil, change the title and save | The new title is shown | |
| P8 | Click "Uitloggen" | The login page opens; "Voorstellen" is gone from the menu | |

## User

| # | Step | Expected result | Pass |
| --- | --- | --- | --- |
| U1 | Search the catalogue for the activity from P3 | It appears in the results | |
| U2 | Pick its target group and theme as filters | It stays in the results and the matching tags are highlighted | |
| U3 | Open the activity | Description, organization and contact details are shown, without a pencil | |
| U4 | Click "Wis alles" back on the catalogue page | All activities are shown again | |
