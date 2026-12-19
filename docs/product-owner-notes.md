# Product owner notes

Feedback from the product owner, cleaned up and linked to the GitHub issues
that carry it out. The issues hold the acceptance criteria; this file is the
short overview and the decisions behind them.

## Feedback

| # | Feedback | Issue |
| --- | --- | --- |
| 1 | No organizer filter | [#20](../../../issues/20) |
| 2 | No map location; show the organizer or the organization's website | [#24](../../../issues/24) |
| 3 | Add a sub target group filter | [#21](../../../issues/21) |
| 4 | Colour the tags that match the active filters | [#22](../../../issues/22) |
| 5 | No language tag ("NL") | [#23](../../../issues/23) |
| 6 | The contact can be the organization, with a website link | [#25](../../../issues/25) |
| 7 | "Back to Greenchain" button | [#26](../../../issues/26) |
| 8 | Public form that mails a new activity to the project owner | [#27](../../../issues/27) |
| 9 | One shared account, several sessions at once | [#28](../../../issues/28) |
| 10 | Fill the catalogue from the Excel file with an importer | [#29](../../../issues/29) |
| – | Theme image on the activity detail page | [#30](../../../issues/30) |

## Decisions

- The public form (#27) is open to everyone. The mail goes to the project owner,
  and the recipient and mail server settings live in `.env`.
- There is one shared account (#28). Its email and bcrypt password hash live in
  `.env`. Organizations do not get accounts; they use the public form.
- The Excel file is the current activity database. It is imported with a script
  (#29) instead of by hand or by an AI pass. The file is not committed.
- Theme images (#30) are static files in `public/img/themes/`, named after the
  theme. No extra themes will be added.

## Replaced issues

These were closed because the feedback above replaces them:

- [#14](../../../issues/14) precise locations, replaced by #24
- [#13](../../../issues/13) admin account and change log, replaced by #28
- [#9](../../../issues/9) password reset, replaced by #28

[#11](../../../issues/11) (create and archive activities) stays open, now for
the shared account instead of an organization's own editor.

## Priority

Issues are labelled `priority-01` to `priority-10`, lowest first, grouped by the
code they touch.

| Priority | Issues |
| --- | --- |
| 1 | #28 |
| 2 | #10 |
| 3 | #20, #21 |
| 4 | #22, #23 |
| 5 | #24, #25, #30 |
| 6 | #29 (needs the Excel file) |
| 7 | #11 |
| 8 | #27 |
| 9 | #15, #16, #26 |
| 10 | #12 |
