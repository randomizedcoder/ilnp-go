# Correspondence

Messages about this work to and from other people and projects: the ILNP
authors now, and later the Linux, Go and PowerDNS projects when patches go
upstream. Each message is one Markdown file, kept from first draft to
sent, so the history of a conversation sits beside the code it is about.

> [!IMPORTANT]
> This repository is public, and so is everything in this folder.
>
> - No email addresses, phone numbers or postal addresses. Name people as
>   they are named in public (RFC author lists, mailing list archives).
> - Another person's private message is recorded as a short summary in
>   your own words, unless they have agreed to its publication.
> - A message on a public list is recorded as a link to the list archive
>   (for example `lore.kernel.org`), with a summary.

## Log

Newest first. Update the row in the same commit as the file's `status`.

| Started (UTC) | With | Subject | Status | File |
|---|---|---|---|---|
| 2026-12-27 06h | Saleem Bhatti | ILNPv6 TCP on Linux 7.4, with a Go library and a repeatable test lab | draft | [note](2026/12/27/06/saleem-bhatti-introducing-ilnp-go.md) |

To list every draft: `grep -rl '^status: draft' correspondence/`

## Layout

```
correspondence/
  README.md                 this file, with the log
  YYYY/MM/DD/HH/            when the message was first drafted or received, in UTC
    <who>-<topic>.md        one message
```

- **The folder is the time the message was started, in UTC.** Get it with
  `date -u +%Y/%m/%d/%H`. A file stays in that folder when it is sent.
  The `sent` field records when.
- **The file name** is the other party and the topic, in lower case with
  hyphens: `saleem-bhatti-introducing-ilnp-go.md`,
  `netdev-ilnpv6-rfc-v1-cover-letter.md`.
- **A reply is a new file** in the folder for its own hour, with
  `in-reply-to` naming the file it answers.
- **Drafts change in place.** Git keeps the earlier wording.

## A message file

```markdown
---
status: draft
direction: out
with: Saleem Bhatti (University of St Andrews)
channel: email
subject: ILNPv6 TCP on Linux 7.4, with a Go library and a repeatable test lab
drafted: 2026-12-27T06:05Z
sent:
in-reply-to:
---

The message, exactly as it is to be sent.

## Notes

Anything that is not part of the message.
```

| Field | Values |
|---|---|
| `status` | `draft`, `sent`, `received`, or `dropped` for a draft that will not be sent |
| `direction` | `out` for a message from this project, `in` for one to it |
| `with` | the other party: a person, or a list such as `netdev` |
| `channel` | `email`, `mailing-list`, `github`, `gerrit` |
| `subject` | the subject line |
| `drafted` | UTC time the file was started |
| `sent` | UTC time it was sent or received, empty until then |
| `in-reply-to` | path of the message this answers, relative to `correspondence/`, or empty |

The text between the front matter and `## Notes` is the message. Notes are
for things to check before sending and for what happened afterwards.

## Adding a message

1. `mkdir -p correspondence/$(date -u +%Y/%m/%d/%H)` and write the file
   there with `status: draft`.
2. Add a row at the top of the [log](#log).
3. When it is sent, set `status: sent` and `sent`, and change the log row.
   Link the list archive or pull request in the notes if there is one.
