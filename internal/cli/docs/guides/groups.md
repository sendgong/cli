---
title: "Contact groups"
description: "Put contacts in named groups, build smart groups from conditions, and send to any mix of them with exclusions."
sidebar:
  order: 2
---

A **group** is a named set of contacts: a choir, a class, a branch, a list of
customers who asked for news. A contact can be in up to 50 groups, a
workspace can name up to 500, and a send can include and exclude several at
once, each person still getting one message.

A group is a named tag. Its `key` (`choir-kumasi`) is the tag its members
carry in `tags`, so everything that already sets tags (`PUT /v1/contacts/{ref}`,
imports, `has_tag` conditions, `audience.tag`) works with groups unchanged.
A tag set through the API that nobody has named yet still lists as a group,
with `named: false`, until you name it.

Reading groups needs a key with `contacts:read`; changing them needs
`contacts:manage`. Membership changes are audited.

## Create a group

`POST /v1/contact-groups` takes a `name` (1 to 60 characters, unique
ignoring case) and an optional `description`. The key comes from the name,
without accents, and is fixed for the group's life:

```sh
curl https://api.sendgong.com/v1/contact-groups \
  -H "Authorization: Bearer $SENDGONG_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{ "name": "Choir – Kumasi", "description": "Sunday choir, all voices" }'
```

```json
{ "key": "choir-kumasi", "name": "Choir – Kumasi", "description": "Sunday choir, all voices", "members": 0, "named": true }
```

`GET /v1/contact-groups` lists every group with its member count.
`PUT /v1/contact-groups/{key}` renames one or changes its description.
`DELETE /v1/contact-groups/{key}` removes it at once and takes its key off
the members in the background; the contacts stay. A group a smart group
tests is `409` `contact_group_in_use`: change the smart group first.

## Add and take out members

`POST /v1/contact-groups/{key}/members` adds contacts, and
`POST /v1/contact-groups/{key}/members/remove` takes them out. Name them by
`refs` (1 to 1,000) or by an `audience`, not both:

```sh
curl https://api.sendgong.com/v1/contact-groups/choir-kumasi/members \
  -H "Authorization: Bearer $SENDGONG_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{ "audience": { "conditions": [ { "op": "eq", "field": "branch", "value": "Kumasi" } ] } }'
```

```json
{ "changed": 120, "full": 0, "unmatched": 0, "capped": false }
```

`changed` counts contacts that joined (or left); contacts already in (or
not in) the group are skipped, so repeating a call is harmless.
`unmatched` counts refs that name no contact, and `full` contacts not
added because they are already in 50 groups. One call changes at most
50,000 contacts: `capped: true` asks you to call again.

To put people in groups as you create them, give `tags` on
`PUT /v1/contacts/{ref}` or on each import row, or `addTags` on
`POST /v1/contact-imports` for every row of an import.

## Smart groups

A smart group (`/v1/contact-segments`) is saved conditions, worked out at
send time, so it is always up to date. `match` says whether `all`
conditions must hold or `any` one. Conditions can test a field, a channel,
or membership of a group with `has_tag` and `not_tag`:

```json
{
  "name": "Gold customers",
  "match": "any",
  "conditions": [
    { "op": "eq", "field": "plan", "value": "gold" },
    { "op": "has_tag", "value": "vip" }
  ]
}
```

`POST /v1/contacts/count` counts any audience, saved or not.

## Send to groups

An audience (in a broadcast's `source.audience`, a count or a membership
change) takes `include` and `exclude`, each up to 20 groups or smart groups.
A contact is sent to if they are in at least one included group and in none
of the excluded ones, once however many groups they are in:

```json
"source": {
  "audience": {
    "include": [ { "group": "choir-kumasi" }, { "segment": "0193b2c0-7b20-7c55-8d3e-2f4a6b8c0d12" } ],
    "exclude": [ { "group": "opted-out-of-news" } ]
  }
}
```

`tag`, `segment` and `conditions` still work, and narrow the audience
further when given with `include`. See [Broadcasts](/guides/broadcasts/) for
the rest of a send.

## In the SDKs

```ts
const group = await sendgong.contactGroups.create({ name: "Choir – Kumasi" })
await sendgong.contactGroups.addMembers(group.key, ["member-1042", "member-1043"])
const added = await sendgong.contactGroups.addMatching(group.key, {
  conditions: [{ op: "eq", field: "branch", value: "Kumasi" }],
})
```

```go
group, err := client.ContactGroups.Create(ctx, sendgong.ContactGroupBody{Name: "Choir – Kumasi"})
if err != nil {
	return err
}
if _, err := client.ContactGroups.AddMembers(ctx, group.Key, []string{"member-1042", "member-1043"}); err != nil {
	return err
}
conditions := []sendgong.ConditionBody{{Op: "eq", Field: sendgong.Ptr("branch"), Value: sendgong.Ptr("Kumasi")}}
if _, err := client.ContactGroups.AddMatching(ctx, group.Key, sendgong.AudienceBody{Conditions: &conditions}); err != nil {
	return err
}
```

```python
group = client.contact_groups.create({"name": "Choir – Kumasi"})
client.contact_groups.add_members(group.key, ["member-1042", "member-1043"])
client.contact_groups.add_matching(
    group.key, {"conditions": [{"op": "eq", "field": "branch", "value": "Kumasi"}]}
)
```

`addMatching` and `removeMatching` call again while the API answers
`capped`, up to 40 times (two million contacts), and return the totals.

## Errors

| Code | When |
| --- | --- |
| `contact_group_invalid` | the name is taken or not valid, or the group is being removed |
| `contact_group_limit` | the workspace already has 500 named groups |
| `contact_group_in_use` | a smart group tests the group you are removing |
| `contact_tag_invalid` | a contact would be in more than 50 groups, or a key is not valid |
