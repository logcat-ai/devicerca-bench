# DeviceRCA-Bench: the item format

A release is a folder of items and one manifest. This page says what each file holds, at the level a system
under test, or anyone grading one, needs to read it.

## Layout

```
MANIFEST.json
items/
  <id>/
    input/            the capture files the question is about
    question.json     the question, and the fact questions asked beside it
    key.json          the answer key (public split only)
    grading.json      what a score reads beside the key (public split only)
    provenance.json   how the item was made and settled
    CANARY.txt        the item's canary string, alone on one line
```

`<id>` is the item's id with `:` written as `-`: a digest over the item's captures, its question and its key, so an
item edited in place becomes a different item. Held-out items appear in no public bundle, by id or otherwise.

## MANIFEST.json

| Field | Meaning |
|---|---|
| `record`, `release`, `date` | What this file is, the release's name, and its date where one is given. |
| `sets` | Each set: `name`, `freeze_manifest_sha256`, `schema_version`, `tier`, `surfaces`, `methods` (each injected family's `family`, the `disclosure` of how its captures were made, and the digests of its private records), `public` and `held_out` (each `keyed`, `controls`, `total`), `settlement` (how many of the set's keys carry each mark `provenance.json` lists: `machine_settled`, `operator_settled`, `recorded`, `fix_recorded`, `audited`, and `audit_errors` for `audit_error`) and `dropped_audits`. |
| `totals` | The `public` and `held_out` counts over every set. |
| `canaries` | Every public item's canary. |
| `files` | Every file of `items/`: its `path`, `sha256` and `bytes`. |

`MANIFEST.json.sha256` holds the manifest's own digest; the card and the grader name it, so a score always says which
bundle it was graded against. Check a download against the manifest before you trust it.

## input/

The captures, under neutral file names: a name never says what the fault is, or whether there is one. One item can
hold one capture or several. When it holds several, each is a member of a bundle, and a place on the device names the
member first, then the place inside it. A place outside the device names no member (see `repaired`).

The capture kinds in 1.0 are Android bug reports (`.zip`), Perfetto traces (`.perfetto-trace`), packet
captures (`.pcap` and `.pcapng`), and VM kernel console and companion server logs (`.log`).

## question.json

What a system is asked. This is the only file besides `input/` a run is given.

| Field | Meaning |
|---|---|
| `item_id` | The item's id. |
| `question` | The question, in plain language. It names a symptom the capture shows and never names the cause's place. |
| `asks` | The fact questions: each has an `id`, its `text`, and the fact's `kind` (a count, a time, an identifier or a value). An ask never states its answer. |
| `inputs` | Each file of the item's `input/` folder: its `name`, `sha256` and `bytes`. |
| `canary` | The item's canary string (see `CANARY.txt`). It is not part of the question, and no answer is graded on it. |

## key.json (public split only)

The answer the item is scored against. Held-out keys are never published.

| Field | Meaning |
|---|---|
| `kind` | What the item asks: most items ask for a root cause. |
| `mechanism` | The kind of fault, from the report format's closed fault vocabulary. On a control item the answer is that no fault caused what the question asks about. |
| `mechanism_alternates` | Other fault kinds that name this item's cause as rightly. |
| `repaired` | The cause's place: where the failure is fixed. A place on the device is a list of `coordinates` in the capture's own terms, coarsest first, with other spellings of a coordinate where the capture records more than one. A place outside the device, such as a remote host the device connected to, also states its level: `{"levels": ["endpoint"], "coordinates": ["<host>"]}`, with the host in lower case and no scheme, port or path. Where no capture contains the host, the place states its level and no coordinate, `{"levels": ["endpoint"], "coordinates": []}`, and any place a report states at that level outside the device matches it. Such a place names no bundle member, and a key whose cause is there lists no `adjacent` places. |
| `reported` | Where the failure showed up, when that differs from where it is fixed. |
| `adjacent` | Places beside the cause, each with its role where one is marked: a `victim` that only suffered the failure, a `co_cause`, or a `workaround`. |
| `must_name`, `must_also_name` | What a right answer must name in its conclusion: one list of accepted spellings, and one further list per further thing it must also name. |
| `mechanism_alternate_names` | Where listed: for one of the `mechanism_alternates`, what a right answer naming that kind of fault must name in place of `must_name` and `must_also_name`: its `mechanism`, and its own `must_name` and `must_also_name` lists. An alternate listed nowhere is held to the primary's. A key listing this field is never revised in place: it gets the field only when its question is settled afresh. |
| `facts` | Checkable facts about the asked symptom: each has the `id` of its ask, a `value`, accepted `alternates`, a `tolerance` where an exact match is not required, and the `command` that established the value on the capture, so a disputed fact is re-run rather than argued. |
| `chain`, `fix_target` | Where stated: the causal chain from symptom to root, and what the fix changes. Each is read by a measure printed beside the headline, never by the headline itself. |
| `verdict` | The answer in words, for a person reading a disputed grade. |
| `source` | Where the key's authority comes from: `injected` (the fault was put there on purpose, or for a cause outside the device scripted into the run's day of use, so the answer is known by construction) or `upstream_fix` (a real bug, keyed to where its published fix changed the code). |
| `difficulty_level` | What an investigator must bring beyond the capture: 1 the capture alone, 2 source code, 3 the platform's architecture, 4 history or outside context. A reporting label; it moves no score. |

## grading.json (public split only)

What a score reads beside the key, so a folder of reports is scored exactly as the maintainers score it. The
`grade` command refuses an item without it. A configuration item may also need the maintainers' equivalence
verdicts, passed to `grade` with `-config-verdicts`: an answer naming a setting in other words than the key's is
scored `unrunnable` without them, and the summary line counts it as `config_verdicts_missing`.

| Field | Meaning |
|---|---|
| `schema`, `item_id` | What this file is, and the item's id. |
| `stamp` | `key_set`, `key_set_sha256` (the set's freeze), `key_sha256` (the key's frozen file) and `review_ledger_sha256` (the review record it was read with): every score records these, so two scores against different keys are never counted as one. |
| `asked_under` | The RCAfile version a run of the item is asked under. A report is read at it, never at the version the report states of itself, so a fault kind that version could not carry is not held against a report. |
| `fact_checks` | Each fact's outcome when its `command` was re-run on the capture: a fact is graded only where the re-run reproduced it. |
| `agreement` | Whether the key's independent authors named the same cause, and the place where their answers are the same; an operator-reviewed key is graded whole. |
| `posted` | Each fact ask's `id` in `question.json` and the key fact it stands for. |

## provenance.json

How the item was made and how its key was settled. Nothing in it is shown to a system under test.

| Field | Meaning |
|---|---|
| `item_id` | The item's id. |
| `set` | The set the item belongs to, for example `android-1.0`. |
| `freeze_manifest_sha256` | The digest of the set's freeze. |
| `tier` | `injected` or `real`, as the set declares it. |
| `key_source` | Where the key comes from: `injected` or `upstream_fix`. |
| `split` | `public` or `held_out`. |
| `control` | Whether the item is a control. |
| `salience` | How strongly the capture shows the fault, where the key states it. |
| `settlement` | How the key was settled, a list of marks. Every key carries exactly one of `machine_settled` (two independent derivations gave the same answer and every check passed), `operator_settled` (decided by the operator) and `recorded` (stated by the generator that made the item: what it injected, as its run records it. For an item whose cause is outside the device, the run's scripted day of use supplies that cause (a visit to a misconfigured site), not an injector; both arms meet it, and the key names it at the site). `fix_recorded` beside `operator_settled` marks a key recorded from the replay's upstream fix and reviewed by the operator; `audited` when the key was in the audit sample; `audit_error` when that audit found it wrong. |
| `key_sha256` | The digest of `key.json`. |
| `artifact_sha256`, `member_sha256` | The digests of the captures: the item's single capture, and each member of a bundle by its name. |
| `canary` | The item's canary string, the same one `CANARY.txt` and `question.json` carry. |
| `licence` | The licence of the software whose output the captures hold. |
| `attribution` | That software's `name`, and its `url` and `note` where stated. |

## CANARY.txt

Every item carries a canary: a unique string that begins `DEVICERCA-BENCH-CANARY-PUBLIC-` and ends in a random
identifier. It is printed in `CANARY.txt`, `question.json` and `provenance.json`, and the manifest lists every
public item's canary. Benchmark items should never appear in a model's training data; if this string turns up in
a model's output or in a training corpus, the item it names was read. Please keep the canaries in any copy of the
items you make. Held-out items carry canaries of their own, which are never published.

The datasheet describes how the items were made and settled, and states the counts behind every label.
