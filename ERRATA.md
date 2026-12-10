# DeviceRCA-Bench: errata and key challenges

This log records every change to a published key and every key challenge with its answer. A key is never changed in
place: a correction ships as a new patch version of the dataset, and its entry here names the item, what changed,
why, and whether scores were re-issued. A challenge that leaves the key as it was is recorded here too, with the
reason.

## Filing a key challenge

If you think a published key is wrong, open an issue in this repository with the **Key challenge** template, one
issue per item. Say:

- the item's id, as its `question.json` states it, and the dataset version you read the key in;
- which part of the key you think is wrong (the place, the kind of fault, a required name, or a fact's value) and
  what you think it should be;
- the evidence: locators into the item's own captures (a file and a line, frame or record) that anyone can resolve on
  their own copy, and any public source you rely on.

A challenge is about a key, not a score. A score follows from the key and the scoring rules, so a score changes only
when a key does. Held-out items are never published, so a challenge can only name a public item.

## How a challenge is answered

The operator reviews each challenge in the same evidence-first way every key is reviewed: the capture lines and the
item's record first, then the key and the challenge. No system's score is shown during the review. The answer is one
of:

- **Corrected.** The key changes in a new patch version of the dataset, and an entry below records the change.
- **Rejected.** The key stays as it was, and an entry below records the challenge and why the key stands.

Each answer is posted on the issue with a link to its entry, and the issue is then closed. A key the maintainers
correct on their own is recorded the same way, with no issue.

## Entry format

Each entry is a third-level heading holding its id, then these fields, in this order, one per line:

```
### E-0001
- Date: 2027-01-15
- Item: sha256:0123456789abcdef0123456789abcdef
- Key version: 1.0.0 to 1.0.1
- Challenge: issue 12
- Claim: the key's place is the caller; the capture shows the fault in the callee
- Answer: corrected
- What changed: the key's place moved to the callee
- Why: the callee's lines in the capture show the fault before the caller runs
- Scores re-issued: yes, every published score on this item
```

- **Id:** `E-` and four digits, numbered in order from `E-0001`, never reused.
- **Date:** the day the answer was recorded, as `YYYY-MM-DD`.
- **Item:** the item's id.
- **Key version:** the dataset version the key was read in; for a correction, the old version, `to`, and the new one.
- **Challenge:** the issue that filed it, or `none` where the maintainers found it themselves.
- **Claim:** what was said to be wrong.
- **Answer:** `corrected` or `rejected`.
- **What changed:** the parts of the key that changed and how; `nothing` for a rejection.
- **Why:** the evidence the answer rests on.
- **Scores re-issued:** `yes` and which scores, or `no` and why not; a rejection re-issues none.

## Entries

No entries yet.
