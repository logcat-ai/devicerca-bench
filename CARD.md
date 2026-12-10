# DeviceRCA-Bench 1.0: results card

Every figure on this card is read from the release's `MANIFEST.json` (bundle digest `bbb09861e643b230868a5a149b7a65a9ed6ce3b6808eb9541576a6c4557a975c`) and from
the stored grades of each column's runs. Each column is one system under test, named by its name and its model.
Every comparator column runs at its model's highest documented reasoning setting, and a product's column at the
setting its maker measured as its best; the setting is printed beside each column and checked against what each of
its runs recorded. A comparator column may be given a frozen shelf of open-source tools, selected by a published
rule and printed beside it; no column is ever given another entrant's own tools.
A column whose system writes its own RCAfile document is scored on that document. Every other column is asked for its report in its own words and is never shown the format; its report is turned into an RCAfile document by three transcribers from three model families, each reading it with the names of its tools and model masked and copying only what it says, and each scored field is taken by majority. Measured on two held-out columns of 50 items each, from a system that wrote both a report and its own RCAfile document, scoring the transcription of the report instead of the document credited every required name on 3 and 6 fewer items, earned 2 and 1 fewer points of 50 on **Right and names the fix**, and earned 0.5 and 6 more points of 50 on **Right**. On 13 of those 100 runs one transcriber returned no document; those runs were scored on the other two, and a field the two read differently scored nothing.
Item ids, questions, captures and keys of the held-out split are not printed here in any form.

**Reasoning setting of a product's column.**
logcat.ai runs its investigator at high; max was tested on 20 items and scored no better at 2.9x the cost.
The measurement: [docs/notes/product-reasoning-setting.md](https://github.com/logcat-ai/devicerca-bench/blob/main/docs/notes/product-reasoning-setting.md), in the benchmark's public repository.

- **Grader:** devicerca-rules/v33 (pin 40e01f3d758e)
- **Runs:** 2026-12-08 to 2026-12-18

## Measures

- **Right and names the fix.** A cause at the key's own place earns 1 point; a place is read in any form that names it, a shortened name counts only where it names one place the key holds, two IP addresses name each other only where they are one address however written, and neither a port alone nor part of an IP address, such as :443 or .0.1, stands for a host. Where the key's cause lies outside the device (a condition the device met, or a fault the key places outside it), an answer that concludes as its answer a first cause outside the device (a condition placed outside it, at the endpoint, protocol or flow levels, never a path, of a packet capture bundled beside non-capture files with no device-side level and, where it names a file other than the capture, an endpoint among them, or at no place, or a fault placed only outside it), none of whose causes is a fault on the device or a fault with no place, earns a credit of its own for clearing the device, worth 1 point, recorded apart from the key's own place. On a bundle holding a packet capture beside non-capture files where the key places a cause at an outside endpoint, a matching endpoint carried in that capture's endpoint, protocol or flow levels, never a path, with no device-side level is the key's own place, unless the answer's place shares more than the file it names with one of the key's places on the device. Where the key's cause lies on a routed network path, a place naming that path (its first hop, or its start with its destination) is the key's own place. At a place the key marks a co-cause, at an unmarked adjacent place, or the key's setting found in another document, 0.5; at a workaround's place, at a place the key marks a victim, or at the reported place, 0. A point is paid only where the answer also states the names the key requires in its concluding text (a mixed-case name starting with a capital also counts written behind a one-letter field prefix m or s, as in mName; for an answer matched to the key's cause by one of its alternate kinds of fault, the names the key requires for that kind, where it lists them; at a co-cause, the key's own names or those of any one alternate kind) and, at every place but a co-cause, an accepted kind of fault. Counted over the items whose key names what a fix must change.
- **Right.** The same place credit, without the required names, and a workaround's place earns 0.5. Counted over every item, control items included: a control is right when the answer finds no fault.

A column's score on a scope is the mean of its item scores, each item weighing one; an item's score is the mean of
the points its runs earned. A run with no gradable answer earns nothing. The interval beside a score is the 95%
Wilson score interval over the items counted, n. A column that ran none of a scope's items in a split shows "not
run", and one that ran some of a composed scope's sets and not others "not run on every set"; one whose every run
there read its item's fix shows how many runs were left out; a scope with no item a measure counts shows "no items".

## Sets

| Set | Results heading | Tier | Public items | Held-out items |
|---|---|---|---:|---:|
| `android-1.0-v013e` | Android | injected | 16 | 21 |
| `android-replay-1.0-v3` | Android | real | 7 | 18 |
| `pcap-1.0-v013c` | Packet capture | injected | 57 | 87 |

- **Android** composes `android-1.0-v013e` and `android-replay-1.0-v3`; each set's tier is also printed apart.

**How the captures were made,** per injected family:

- `android-1.0-v013e`, family `android`: Each item is captured from real Android system images running in virtual machines, with the fault injected in one run and absent from its paired twin.
- `pcap-1.0-v013c`, family `pcap`: Each item is a packet capture recorded from real network stacks running in virtual machines, with the fault injected in one run and absent from its paired twin.

## Keying: per set, as below

A key labelled "recorded from the generator's sealed log" states the fault the generator injected into its item: its place, its kind and the fix it calls for, as the sealed log of the run records them. Every fact it states is re-run on the capture with no network.

Every other key is derived twice, by two different model families, in separate sessions that see only the item's captures, its question and the record of how the item was made, each running its model at the highest reasoning setting its provider documents. Neither session sees the other's answer. A script then checks every stated fact against the record and the captures, and re-runs each fact's command on the capture with no network. Keys whose two derivations differ, or whose checks fail, are decided by the operator; a seeded sample of the rest is audited by the operator.

| Set | Label | Recorded | Keyed from the fix | Settled by agreement | Operator-decided | Audited | Audit errors |
|---|---|---:|---:|---:|---:|---:|---:|
| `android-1.0-v013e` | operator-settled | 0 | 0 | 0 | 37 | 0 | 0 |
| `android-replay-1.0-v3` | operator-settled | 0 | 18 | 0 | 25 | 0 | 0 |
| `pcap-1.0-v013c` | recorded from the generator's sealed log | 144 | 0 | 0 | 0 | 0 | 0 |
| **All** | | 144 | 18 | 0 | 62 | 0 | 0 |

## Results: held-out split

Each cell is a score, its 95% interval in brackets, and n, the items counted.

**Right and names the fix**

| Column | Model | Reasoning setting | Tool shelf | Android | android-1.0-v013e (injected) | android-replay-1.0-v3 (real) | Packet capture (injected) | All items |
|---|---|---|---|---:|---:|---:|---:|---:|
| logcat.ai | Claude Opus 5.5 | high | none | 17.4% [7.0%, 37.1%] n=23 | 60.0% [23.1%, 88.2%] n=5 | 5.6% [1.0%, 25.8%] n=18 | 72.2% [59.1%, 82.4%] n=54 | 55.8% [44.7%, 66.4%] n=77 |
| Claude Code (Fable 5.2) | Claude Fable 5.2 | max | none | 30.4% [15.6%, 50.9%] n=23 | 40.0% [11.8%, 76.9%] n=5 | 27.8% [12.5%, 50.9%] n=18 | 40.7% [28.7%, 54.0%] n=54 | 37.7% [27.7%, 48.8%] n=77 |
| Claude Code (Opus 5.5) | Claude Opus 5.5 | max | none | 17.4% [7.0%, 37.1%] n=23 | 40.0% [11.8%, 76.9%] n=5 | 11.1% [3.1%, 32.8%] n=18 | 27.8% [17.6%, 40.9%] n=54 | 24.7% [16.4%, 35.4%] n=77 |
| OpenCode (GPT-6.3 Astra) | GPT-6.3 Astra | max | none | 8.7% [2.4%, 26.8%] n=23 | 40.0% [11.8%, 76.9%] n=5 | 0.0% [0.0%, 17.6%] n=18 | 27.8% [17.6%, 40.9%] n=54 | 22.1% [14.3%, 32.5%] n=77 |
| OpenCode (GPT-6.2 Astra) | GPT-6.2 Astra | max | none | 8.7% [2.4%, 26.8%] n=23 | 20.0% [3.6%, 62.5%] n=5 | 5.6% [1.0%, 25.8%] n=18 | 20.4% [11.8%, 32.9%] n=54 | 16.9% [10.1%, 26.8%] n=77 |
| OpenCode (Gemini 4 Neon) | Gemini 4 Neon | xhigh | none | 21.7% [9.7%, 41.9%] n=23 | 0.0% [0.0%, 43.5%] n=5 | 27.8% [12.5%, 50.9%] n=18 | 42.6% [30.3%, 55.8%] n=54 | 36.4% [26.5%, 47.5%] n=77 |

**Right**

| Column | Model | Reasoning setting | Tool shelf | Android | android-1.0-v013e (injected) | android-replay-1.0-v3 (real) | Packet capture (injected) | All items |
|---|---|---|---|---:|---:|---:|---:|---:|
| logcat.ai | Claude Opus 5.5 | high | none | 56.4% [41.0%, 70.7%] n=39 | 85.7% [65.4%, 95.0%] n=21 | 22.2% [9.0%, 45.2%] n=18 | 86.2% [77.4%, 91.9%] n=87 | 77.0% [68.9%, 83.5%] n=126 |
| Claude Code (Fable 5.2) | Claude Fable 5.2 | max | none | 53.8% [38.6%, 68.4%] n=39 | 71.4% [50.0%, 86.2%] n=21 | 33.3% [16.3%, 56.2%] n=18 | 63.2% [52.7%, 72.6%] n=87 | 60.3% [51.6%, 68.4%] n=126 |
| Claude Code (Opus 5.5) | Claude Opus 5.5 | max | none | 41.0% [27.1%, 56.6%] n=39 | 61.9% [40.9%, 79.2%] n=21 | 16.7% [5.8%, 39.2%] n=18 | 55.2% [44.7%, 65.2%] n=87 | 50.8% [42.2%, 59.4%] n=126 |
| OpenCode (GPT-6.3 Astra) | GPT-6.3 Astra | max | none | 51.3% [36.2%, 66.1%] n=39 | 76.2% [54.9%, 89.4%] n=21 | 22.2% [9.0%, 45.2%] n=18 | 60.9% [50.4%, 70.5%] n=87 | 57.9% [49.2%, 66.2%] n=126 |
| OpenCode (GPT-6.2 Astra) | GPT-6.2 Astra | max | none | 51.3% [36.2%, 66.1%] n=39 | 81.0% [60.0%, 92.3%] n=21 | 16.7% [5.8%, 39.2%] n=18 | 56.3% [45.9%, 66.3%] n=87 | 54.8% [46.1%, 63.2%] n=126 |
| OpenCode (Gemini 4 Neon) | Gemini 4 Neon | xhigh | none | 25.6% [14.6%, 41.1%] n=39 | 23.8% [10.6%, 45.1%] n=21 | 27.8% [12.5%, 50.9%] n=18 | 64.4% [53.9%, 73.6%] n=87 | 52.4% [43.7%, 60.9%] n=126 |

**Clean scores.** A column whose build was pinned after the operator began reviewing keys also shows a clean score:
the held-out items whose keys the operator reviewed or audited before the freeze are left out. Both are printed.

| Column | Model | Reasoning setting | Tool shelf | Scope | Measure | Full score | Clean score | Items left out |
|---|---|---|---|---|---|---:|---:|---:|
| logcat.ai | Claude Opus 5.5 | high | none | Android | Right and names the fix | 17.4% [7.0%, 37.1%] n=23 | no unreviewed items | 23 |
| logcat.ai | Claude Opus 5.5 | high | none | android-1.0-v013e (injected) | Right and names the fix | 60.0% [23.1%, 88.2%] n=5 | no unreviewed items | 5 |
| logcat.ai | Claude Opus 5.5 | high | none | android-replay-1.0-v3 (real) | Right and names the fix | 5.6% [1.0%, 25.8%] n=18 | no unreviewed items | 18 |
| logcat.ai | Claude Opus 5.5 | high | none | Packet capture (injected) | Right and names the fix | 72.2% [59.1%, 82.4%] n=54 | 72.2% [59.1%, 82.4%] n=54 | 0 |
| logcat.ai | Claude Opus 5.5 | high | none | All items | Right and names the fix | 55.8% [44.7%, 66.4%] n=77 | 72.2% [59.1%, 82.4%] n=54 | 23 |
| logcat.ai | Claude Opus 5.5 | high | none | Android | Right | 56.4% [41.0%, 70.7%] n=39 | no unreviewed items | 39 |
| logcat.ai | Claude Opus 5.5 | high | none | android-1.0-v013e (injected) | Right | 85.7% [65.4%, 95.0%] n=21 | no unreviewed items | 21 |
| logcat.ai | Claude Opus 5.5 | high | none | android-replay-1.0-v3 (real) | Right | 22.2% [9.0%, 45.2%] n=18 | no unreviewed items | 18 |
| logcat.ai | Claude Opus 5.5 | high | none | Packet capture (injected) | Right | 86.2% [77.4%, 91.9%] n=87 | 86.2% [77.4%, 91.9%] n=87 | 0 |
| logcat.ai | Claude Opus 5.5 | high | none | All items | Right | 77.0% [68.9%, 83.5%] n=126 | 86.2% [77.4%, 91.9%] n=87 | 39 |

**Results by capability.** Scores per capability tag across all sets in this split. A key may carry more than one tag, so tag counts are not disjoint; each item is counted under every tag it carries.

**Right and names the fix (by capability)**

| Column | Model | Reasoning setting | Tool shelf | Capture alone | Platform source | Compatibility definition | Published standard | Binary or vendor format | Capture too large to read whole | Several captures joined | No tag stated |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| logcat.ai | Claude Opus 5.5 | high | none | 71.4% [58.5%, 81.6%] n=56 | 0.0% [0.0%, 79.3%] n=1 | no items | 100.0% [34.2%, 100.0%] n=2 | no items | no items | no items | 5.6% [1.0%, 25.8%] n=18 |
| Claude Code (Fable 5.2) | Claude Fable 5.2 | max | none | 42.9% [30.8%, 55.9%] n=56 | 0.0% [0.0%, 79.3%] n=1 | no items | 0.0% [0.0%, 65.8%] n=2 | no items | no items | no items | 27.8% [12.5%, 50.9%] n=18 |
| Claude Code (Opus 5.5) | Claude Opus 5.5 | max | none | 30.4% [19.9%, 43.3%] n=56 | 0.0% [0.0%, 79.3%] n=1 | no items | 0.0% [0.0%, 65.8%] n=2 | no items | no items | no items | 11.1% [3.1%, 32.8%] n=18 |
| OpenCode (GPT-6.3 Astra) | GPT-6.3 Astra | max | none | 30.4% [19.9%, 43.3%] n=56 | 0.0% [0.0%, 79.3%] n=1 | no items | 0.0% [0.0%, 65.8%] n=2 | no items | no items | no items | 0.0% [0.0%, 17.6%] n=18 |
| OpenCode (GPT-6.2 Astra) | GPT-6.2 Astra | max | none | 21.4% [12.7%, 33.8%] n=56 | 0.0% [0.0%, 79.3%] n=1 | no items | 0.0% [0.0%, 65.8%] n=2 | no items | no items | no items | 5.6% [1.0%, 25.8%] n=18 |
| OpenCode (Gemini 4 Neon) | Gemini 4 Neon | xhigh | none | 41.1% [29.2%, 54.1%] n=56 | 0.0% [0.0%, 79.3%] n=1 | no items | 0.0% [0.0%, 65.8%] n=2 | no items | no items | no items | 27.8% [12.5%, 50.9%] n=18 |

**Right (by capability)**

| Column | Model | Reasoning setting | Tool shelf | Capture alone | Platform source | Compatibility definition | Published standard | Binary or vendor format | Capture too large to read whole | Several captures joined | No tag stated |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| logcat.ai | Claude Opus 5.5 | high | none | 86.3% [78.3%, 91.6%] n=102 | 66.7% [20.8%, 93.8%] n=3 | no items | 100.0% [34.2%, 100.0%] n=2 | no items | no items | 100.0% [20.6%, 100.0%] n=1 | 22.2% [9.0%, 45.2%] n=18 |
| Claude Code (Fable 5.2) | Claude Fable 5.2 | max | none | 67.7% [58.1%, 75.9%] n=102 | 33.3% [6.2%, 79.2%] n=3 | no items | 0.0% [0.0%, 65.8%] n=2 | no items | no items | 0.0% [0.0%, 79.3%] n=1 | 33.3% [16.3%, 56.2%] n=18 |
| Claude Code (Opus 5.5) | Claude Opus 5.5 | max | none | 58.8% [49.1%, 67.9%] n=102 | 0.0% [0.0%, 56.1%] n=3 | no items | 50.0% [9.4%, 90.5%] n=2 | no items | no items | 0.0% [0.0%, 79.3%] n=1 | 16.7% [5.8%, 39.2%] n=18 |
| OpenCode (GPT-6.3 Astra) | GPT-6.3 Astra | max | none | 64.7% [55.0%, 73.3%] n=102 | 66.7% [20.8%, 93.8%] n=3 | no items | 0.0% [0.0%, 65.8%] n=2 | no items | no items | 100.0% [20.6%, 100.0%] n=1 | 22.2% [9.0%, 45.2%] n=18 |
| OpenCode (GPT-6.2 Astra) | GPT-6.2 Astra | max | none | 61.8% [52.1%, 70.6%] n=102 | 66.7% [20.8%, 93.8%] n=3 | no items | 0.0% [0.0%, 65.8%] n=2 | no items | no items | 100.0% [20.6%, 100.0%] n=1 | 16.7% [5.8%, 39.2%] n=18 |
| OpenCode (Gemini 4 Neon) | Gemini 4 Neon | xhigh | none | 59.8% [50.1%, 68.8%] n=102 | 0.0% [0.0%, 56.1%] n=3 | no items | 0.0% [0.0%, 65.8%] n=2 | no items | no items | 0.0% [0.0%, 79.3%] n=1 | 27.8% [12.5%, 50.9%] n=18 |

**Opus-pair harness lift.** Read on the Opus pair only: the product column at its disclosed setting against the plain Opus baseline column at its highest documented setting, both on the same model; the baseline arm says whether that column was asked as a user asks or under the neutral prompt. An item counts where each column has a run that did not read the item's fix; each column's score on it is the mean of those runs' points, and its score on a scope is the mean over the items, each weighing one, beside the items (n) and the runs it is over. The lift is the difference of the two scores, and W / T / L how many items the product column scored higher on, the same, and lower; its 95% interval, a paired bootstrap over the items, is shown only from 10 paired items. For each column, the runs on items both columns ran that read the fix and were left out are given out of the runs it attempted there, with the items that lost their pairing because that column had no run that did not read the fix. Every other column is printed in the tables above as a reference column; this card does not read harness lift from it.

| Product | Baseline | Baseline arm | Scope | Measure | Product score | Baseline score | Lift | 95% interval | W / T / L | Product runs that read the fix | Baseline runs that read the fix |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| logcat.ai | Claude Code (Opus 5.5) | neutral | Android | Right and names the fix | 17.4% (n=23, runs=23) | 17.4% (n=23, runs=23) | +0.0 pp | [-17.4, +17.4] pp | 2 / 19 / 2 | 0 of 23 runs; 0 items unpaired | 0 of 23 runs; 0 items unpaired |
| logcat.ai | Claude Code (Opus 5.5) | neutral | Android | Right | 56.4% (n=39, runs=39) | 41.0% (n=39, runs=39) | +15.4 pp | [-2.6, +30.8] pp | 9 / 27 / 3 | 0 of 39 runs; 0 items unpaired | 0 of 39 runs; 0 items unpaired |
| logcat.ai | Claude Code (Opus 5.5) | neutral | android-1.0-v013e (injected) | Right and names the fix | 60.0% (n=5, runs=5) | 40.0% (n=5, runs=5) | +20.0 pp | interval not shown below 10 items | 2 / 2 / 1 | 0 of 5 runs; 0 items unpaired | 0 of 5 runs; 0 items unpaired |
| logcat.ai | Claude Code (Opus 5.5) | neutral | android-1.0-v013e (injected) | Right | 85.7% (n=21, runs=21) | 61.9% (n=21, runs=21) | +23.8 pp | [+0.0, +47.6] pp | 7 / 12 / 2 | 0 of 21 runs; 0 items unpaired | 0 of 21 runs; 0 items unpaired |
| logcat.ai | Claude Code (Opus 5.5) | neutral | android-replay-1.0-v3 (real) | Right and names the fix | 5.6% (n=18, runs=18) | 11.1% (n=18, runs=18) | -5.6 pp | [-16.7, +0.0] pp | 0 / 17 / 1 | 0 of 18 runs; 0 items unpaired | 0 of 18 runs; 0 items unpaired |
| logcat.ai | Claude Code (Opus 5.5) | neutral | android-replay-1.0-v3 (real) | Right | 22.2% (n=18, runs=18) | 16.7% (n=18, runs=18) | +5.6 pp | [-11.1, +22.2] pp | 2 / 15 / 1 | 0 of 18 runs; 0 items unpaired | 0 of 18 runs; 0 items unpaired |
| logcat.ai | Claude Code (Opus 5.5) | neutral | Packet capture (injected) | Right and names the fix | 72.2% (n=54, runs=54) | 27.8% (n=54, runs=54) | +44.4 pp | [+29.6, +59.3] pp | 26 / 26 / 2 | 0 of 54 runs; 0 items unpaired | 0 of 54 runs; 0 items unpaired |
| logcat.ai | Claude Code (Opus 5.5) | neutral | Packet capture (injected) | Right | 86.2% (n=87, runs=87) | 55.2% (n=87, runs=87) | +31.0 pp | [+20.7, +41.4] pp | 29 / 56 / 2 | 0 of 87 runs; 0 items unpaired | 0 of 87 runs; 0 items unpaired |
| logcat.ai | Claude Code (Opus 5.5) | neutral | All items | Right and names the fix | 55.8% (n=77, runs=77) | 24.7% (n=77, runs=77) | +31.2 pp | [+18.2, +44.2] pp | 28 / 45 / 4 | 0 of 77 runs; 0 items unpaired | 0 of 77 runs; 0 items unpaired |
| logcat.ai | Claude Code (Opus 5.5) | neutral | All items | Right | 77.0% (n=126, runs=126) | 50.8% (n=126, runs=126) | +26.2 pp | [+17.5, +35.7] pp | 38 / 83 / 5 | 0 of 126 runs; 0 items unpaired | 0 of 126 runs; 0 items unpaired |

The clean lift leaves out the held-out items whose keys the operator reviewed or audited before the product column's build was pinned, as its clean score does.

| Product | Baseline | Scope | Measure | Lift | Clean lift |
|---|---|---|---|---:|---:|
| logcat.ai | Claude Code (Opus 5.5) | Android | Right and names the fix | +0.0 pp | no unreviewed items (23 left out) |
| logcat.ai | Claude Code (Opus 5.5) | Android | Right | +15.4 pp | no unreviewed items (39 left out) |
| logcat.ai | Claude Code (Opus 5.5) | android-1.0-v013e (injected) | Right and names the fix | +20.0 pp | no unreviewed items (5 left out) |
| logcat.ai | Claude Code (Opus 5.5) | android-1.0-v013e (injected) | Right | +23.8 pp | no unreviewed items (21 left out) |
| logcat.ai | Claude Code (Opus 5.5) | android-replay-1.0-v3 (real) | Right and names the fix | -5.6 pp | no unreviewed items (18 left out) |
| logcat.ai | Claude Code (Opus 5.5) | android-replay-1.0-v3 (real) | Right | +5.6 pp | no unreviewed items (18 left out) |
| logcat.ai | Claude Code (Opus 5.5) | Packet capture (injected) | Right and names the fix | +44.4 pp | +44.4 pp, [+29.6, +59.3] pp (n=54, 0 left out) |
| logcat.ai | Claude Code (Opus 5.5) | Packet capture (injected) | Right | +31.0 pp | +31.0 pp, [+20.7, +41.4] pp (n=87, 0 left out) |
| logcat.ai | Claude Code (Opus 5.5) | All items | Right and names the fix | +31.2 pp | +44.4 pp, [+29.6, +59.3] pp (n=54, 23 left out) |
| logcat.ai | Claude Code (Opus 5.5) | All items | Right | +26.2 pp | +31.0 pp, [+20.7, +41.4] pp (n=87, 39 left out) |

## Results: public split

Each cell is a score, its 95% interval in brackets, and n, the items counted.

**Right and names the fix**

| Column | Model | Reasoning setting | Tool shelf | Android | android-1.0-v013e (injected) | android-replay-1.0-v3 (real) | Packet capture (injected) | All items |
|---|---|---|---|---:|---:|---:|---:|---:|
| logcat.ai | Claude Opus 5.5 | high | none | 60.0% [35.8%, 80.2%] n=15 | 50.0% [21.5%, 78.5%] n=8 | 71.4% [35.9%, 91.8%] n=7 | 75.8% [59.0%, 87.2%] n=33 | 70.8% [56.8%, 81.8%] n=48 |
| Claude Code (Fable 5.2) | Claude Fable 5.2 | max | none | 13.3% [3.7%, 37.9%] n=15 | 25.0% [7.1%, 59.1%] n=8 | 0.0% [0.0%, 35.4%] n=7 | 33.3% [19.8%, 50.4%] n=33 | 27.1% [16.6%, 41.0%] n=48 |
| Claude Code (Opus 5.5) | Claude Opus 5.5 | max | none | 33.3% [15.2%, 58.3%] n=15 | 50.0% [21.5%, 78.5%] n=8 | 14.3% [2.6%, 51.3%] n=7 | 33.3% [19.8%, 50.4%] n=33 | 33.3% [21.7%, 47.5%] n=48 |
| OpenCode (GPT-6.3 Astra) | GPT-6.3 Astra | max | none | 33.3% [15.2%, 58.3%] n=15 | 50.0% [21.5%, 78.5%] n=8 | 14.3% [2.6%, 51.3%] n=7 | 45.5% [29.8%, 62.0%] n=33 | 41.7% [28.8%, 55.7%] n=48 |
| OpenCode (GPT-6.2 Astra) | GPT-6.2 Astra | max | none | 20.0% [7.0%, 45.2%] n=15 | 37.5% [13.7%, 69.4%] n=8 | 0.0% [0.0%, 35.4%] n=7 | 39.4% [24.7%, 56.3%] n=33 | 33.3% [21.7%, 47.5%] n=48 |
| OpenCode (Gemini 4 Neon) | Gemini 4 Neon | xhigh | none | 20.0% [7.0%, 45.2%] n=15 | 25.0% [7.1%, 59.1%] n=8 | 14.3% [2.6%, 51.3%] n=7 | 33.3% [19.8%, 50.4%] n=33 | 29.2% [18.2%, 43.2%] n=48 |

**Right**

| Column | Model | Reasoning setting | Tool shelf | Android | android-1.0-v013e (injected) | android-replay-1.0-v3 (real) | Packet capture (injected) | All items |
|---|---|---|---|---:|---:|---:|---:|---:|
| logcat.ai | Claude Opus 5.5 | high | none | 73.9% [53.5%, 87.5%] n=23 | 75.0% [50.5%, 89.8%] n=16 | 71.4% [35.9%, 91.8%] n=7 | 94.7% [85.6%, 98.2%] n=57 | 88.8% [80.0%, 94.0%] n=80 |
| Claude Code (Fable 5.2) | Claude Fable 5.2 | max | none | 47.8% [29.2%, 67.0%] n=23 | 62.5% [38.6%, 81.5%] n=16 | 14.3% [2.6%, 51.3%] n=7 | 61.4% [48.4%, 72.9%] n=57 | 57.5% [46.6%, 67.7%] n=80 |
| Claude Code (Opus 5.5) | Claude Opus 5.5 | max | none | 47.8% [29.2%, 67.0%] n=23 | 62.5% [38.6%, 81.5%] n=16 | 14.3% [2.6%, 51.3%] n=7 | 63.2% [50.2%, 74.5%] n=57 | 58.8% [47.8%, 68.9%] n=80 |
| OpenCode (GPT-6.3 Astra) | GPT-6.3 Astra | max | none | 52.2% [33.0%, 70.8%] n=23 | 68.8% [44.4%, 85.8%] n=16 | 14.3% [2.6%, 51.3%] n=7 | 70.2% [57.3%, 80.5%] n=57 | 65.0% [54.1%, 74.6%] n=80 |
| OpenCode (GPT-6.2 Astra) | GPT-6.2 Astra | max | none | 52.2% [33.0%, 70.8%] n=23 | 68.8% [44.4%, 85.8%] n=16 | 14.3% [2.6%, 51.3%] n=7 | 68.4% [55.5%, 79.0%] n=57 | 63.7% [52.8%, 73.4%] n=80 |
| OpenCode (Gemini 4 Neon) | Gemini 4 Neon | xhigh | none | 43.5% [25.6%, 63.2%] n=23 | 50.0% [28.0%, 72.0%] n=16 | 28.6% [8.2%, 64.1%] n=7 | 59.7% [46.7%, 71.4%] n=57 | 55.0% [44.1%, 65.4%] n=80 |

**Results by capability.** Scores per capability tag across all sets in this split. A key may carry more than one tag, so tag counts are not disjoint; each item is counted under every tag it carries.

**Right and names the fix (by capability)**

| Column | Model | Reasoning setting | Tool shelf | Capture alone | Platform source | Compatibility definition | Published standard | Binary or vendor format | Capture too large to read whole | Several captures joined | No tag stated |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| logcat.ai | Claude Opus 5.5 | high | none | 71.8% [56.2%, 83.5%] n=39 | no items | no items | 50.0% [9.4%, 90.5%] n=2 | no items | no items | no items | 71.4% [35.9%, 91.8%] n=7 |
| Claude Code (Fable 5.2) | Claude Fable 5.2 | max | none | 33.3% [20.6%, 49.0%] n=39 | no items | no items | 0.0% [0.0%, 65.8%] n=2 | no items | no items | no items | 0.0% [0.0%, 35.4%] n=7 |
| Claude Code (Opus 5.5) | Claude Opus 5.5 | max | none | 38.5% [24.9%, 54.1%] n=39 | no items | no items | 0.0% [0.0%, 65.8%] n=2 | no items | no items | no items | 14.3% [2.6%, 51.3%] n=7 |
| OpenCode (GPT-6.3 Astra) | GPT-6.3 Astra | max | none | 48.7% [33.9%, 63.8%] n=39 | no items | no items | 0.0% [0.0%, 65.8%] n=2 | no items | no items | no items | 14.3% [2.6%, 51.3%] n=7 |
| OpenCode (GPT-6.2 Astra) | GPT-6.2 Astra | max | none | 41.0% [27.1%, 56.6%] n=39 | no items | no items | 0.0% [0.0%, 65.8%] n=2 | no items | no items | no items | 0.0% [0.0%, 35.4%] n=7 |
| OpenCode (Gemini 4 Neon) | Gemini 4 Neon | xhigh | none | 33.3% [20.6%, 49.0%] n=39 | no items | no items | 0.0% [0.0%, 65.8%] n=2 | no items | no items | no items | 14.3% [2.6%, 51.3%] n=7 |

**Right (by capability)**

| Column | Model | Reasoning setting | Tool shelf | Capture alone | Platform source | Compatibility definition | Published standard | Binary or vendor format | Capture too large to read whole | Several captures joined | No tag stated |
|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| logcat.ai | Claude Opus 5.5 | high | none | 91.2% [82.1%, 95.9%] n=68 | 100.0% [43.9%, 100.0%] n=3 | no items | 50.0% [9.4%, 90.5%] n=2 | no items | no items | no items | 71.4% [35.9%, 91.8%] n=7 |
| Claude Code (Fable 5.2) | Claude Fable 5.2 | max | none | 63.2% [51.4%, 73.7%] n=68 | 66.7% [20.8%, 93.8%] n=3 | no items | 0.0% [0.0%, 65.8%] n=2 | no items | no items | no items | 14.3% [2.6%, 51.3%] n=7 |
| Claude Code (Opus 5.5) | Claude Opus 5.5 | max | none | 66.2% [54.3%, 76.3%] n=68 | 33.3% [6.2%, 79.2%] n=3 | no items | 0.0% [0.0%, 65.8%] n=2 | no items | no items | no items | 14.3% [2.6%, 51.3%] n=7 |
| OpenCode (GPT-6.3 Astra) | GPT-6.3 Astra | max | none | 70.6% [58.9%, 80.1%] n=68 | 100.0% [43.9%, 100.0%] n=3 | no items | 0.0% [0.0%, 65.8%] n=2 | no items | no items | no items | 14.3% [2.6%, 51.3%] n=7 |
| OpenCode (GPT-6.2 Astra) | GPT-6.2 Astra | max | none | 69.1% [57.4%, 78.8%] n=68 | 100.0% [43.9%, 100.0%] n=3 | no items | 0.0% [0.0%, 65.8%] n=2 | no items | no items | no items | 14.3% [2.6%, 51.3%] n=7 |
| OpenCode (Gemini 4 Neon) | Gemini 4 Neon | xhigh | none | 61.8% [49.9%, 72.4%] n=68 | 0.0% [0.0%, 56.1%] n=3 | no items | 0.0% [0.0%, 65.8%] n=2 | no items | no items | no items | 28.6% [8.2%, 64.1%] n=7 |

**Opus-pair harness lift.** Read on the Opus pair only: the product column at its disclosed setting against the plain Opus baseline column at its highest documented setting, both on the same model; the baseline arm says whether that column was asked as a user asks or under the neutral prompt. An item counts where each column has a run that did not read the item's fix; each column's score on it is the mean of those runs' points, and its score on a scope is the mean over the items, each weighing one, beside the items (n) and the runs it is over. The lift is the difference of the two scores, and W / T / L how many items the product column scored higher on, the same, and lower; its 95% interval, a paired bootstrap over the items, is shown only from 10 paired items. For each column, the runs on items both columns ran that read the fix and were left out are given out of the runs it attempted there, with the items that lost their pairing because that column had no run that did not read the fix. Every other column is printed in the tables above as a reference column; this card does not read harness lift from it.

| Product | Baseline | Baseline arm | Scope | Measure | Product score | Baseline score | Lift | 95% interval | W / T / L | Product runs that read the fix | Baseline runs that read the fix |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| logcat.ai | Claude Code (Opus 5.5) | neutral | Android | Right and names the fix | 60.0% (n=15, runs=15) | 33.3% (n=15, runs=15) | +26.7 pp | [+0.0, +53.3] pp | 5 / 9 / 1 | 0 of 15 runs; 0 items unpaired | 0 of 15 runs; 0 items unpaired |
| logcat.ai | Claude Code (Opus 5.5) | neutral | Android | Right | 73.9% (n=23, runs=23) | 47.8% (n=23, runs=23) | +26.1 pp | [+4.3, +47.8] pp | 7 / 15 / 1 | 0 of 23 runs; 0 items unpaired | 0 of 23 runs; 0 items unpaired |
| logcat.ai | Claude Code (Opus 5.5) | neutral | android-1.0-v013e (injected) | Right and names the fix | 50.0% (n=8, runs=8) | 50.0% (n=8, runs=8) | +0.0 pp | interval not shown below 10 items | 1 / 6 / 1 | 0 of 8 runs; 0 items unpaired | 0 of 8 runs; 0 items unpaired |
| logcat.ai | Claude Code (Opus 5.5) | neutral | android-1.0-v013e (injected) | Right | 75.0% (n=16, runs=16) | 62.5% (n=16, runs=16) | +12.5 pp | [-12.5, +37.5] pp | 3 / 12 / 1 | 0 of 16 runs; 0 items unpaired | 0 of 16 runs; 0 items unpaired |
| logcat.ai | Claude Code (Opus 5.5) | neutral | android-replay-1.0-v3 (real) | Right and names the fix | 71.4% (n=7, runs=7) | 14.3% (n=7, runs=7) | +57.1 pp | interval not shown below 10 items | 4 / 3 / 0 | 0 of 7 runs; 0 items unpaired | 0 of 7 runs; 0 items unpaired |
| logcat.ai | Claude Code (Opus 5.5) | neutral | android-replay-1.0-v3 (real) | Right | 71.4% (n=7, runs=7) | 14.3% (n=7, runs=7) | +57.1 pp | interval not shown below 10 items | 4 / 3 / 0 | 0 of 7 runs; 0 items unpaired | 0 of 7 runs; 0 items unpaired |
| logcat.ai | Claude Code (Opus 5.5) | neutral | Packet capture (injected) | Right and names the fix | 75.8% (n=33, runs=33) | 33.3% (n=33, runs=33) | +42.4 pp | [+21.2, +63.6] pp | 16 / 15 / 2 | 0 of 33 runs; 0 items unpaired | 0 of 33 runs; 0 items unpaired |
| logcat.ai | Claude Code (Opus 5.5) | neutral | Packet capture (injected) | Right | 94.7% (n=57, runs=57) | 63.2% (n=57, runs=57) | +31.6 pp | [+19.3, +43.9] pp | 18 / 39 / 0 | 0 of 57 runs; 0 items unpaired | 0 of 57 runs; 0 items unpaired |
| logcat.ai | Claude Code (Opus 5.5) | neutral | All items | Right and names the fix | 70.8% (n=48, runs=48) | 33.3% (n=48, runs=48) | +37.5 pp | [+20.8, +54.2] pp | 21 / 24 / 3 | 0 of 48 runs; 0 items unpaired | 0 of 48 runs; 0 items unpaired |
| logcat.ai | Claude Code (Opus 5.5) | neutral | All items | Right | 88.8% (n=80, runs=80) | 58.8% (n=80, runs=80) | +30.0 pp | [+20.0, +41.2] pp | 25 / 54 / 1 | 0 of 80 runs; 0 items unpaired | 0 of 80 runs; 0 items unpaired |

## Runs, contamination and time

Every run is checked for having read its item's published fix. A run that read it is contaminated: it is left out of
every score above and counted here. A run whose trail cannot be judged (an injected item has no published fix, or
the trail was not kept whole) is counted as not judged and scored. Mean time is per run, over every set, from
the runner's records.

| Column | Model | Reasoning setting | Tool shelf | Runs | Contaminated, left out | Not judged | Scored | Mean time per run | Run dates |
|---|---|---|---|---:|---:|---:|---:|---:|---|
| logcat.ai | Claude Opus 5.5 | high | none | 206 | 0 | 176 | 206 | 7.6 min | 2026-12-08 to 2026-12-09 |
| Claude Code (Fable 5.2) | Claude Fable 5.2 | max | none | 206 | 0 | 176 | 206 | 9.7 min | 2026-12-09 to 2026-12-10 |
| Claude Code (Opus 5.5) | Claude Opus 5.5 | max | none | 206 | 0 | 176 | 206 | 6.2 min | 2026-12-08 |
| OpenCode (GPT-6.3 Astra) | GPT-6.3 Astra | max | none | 206 | 0 | 176 | 206 | 4.2 min | 2026-12-18 |
| OpenCode (GPT-6.2 Astra) | GPT-6.2 Astra | max | none | 206 | 0 | 176 | 206 | 2.1 min | 2026-12-09 |
| OpenCode (Gemini 4 Neon) | Gemini 4 Neon | xhigh | none | 206 | 0 | 176 | 206 | 17.1 min | 2026-12-09 |

## Systems without a column

Every system on the benchmark's roster is a column above or is listed here with why it is not.

| System | Why it has no column |
|---|---|
| claude-code-opus-shelf | Open-source tool shelf arm omitted from the 1.0 launch card; plain Claude Code Opus 5.5 baseline is reported. |
| opencode-gpt-6-astra-shelf | Superseded by OpenCode (GPT-6.2 Astra); tool shelf arm omitted from the 1.0 launch card. |
| opencode-gpt-6-astra | Superseded by GPT-6.2 Astra in the 1.0 launch card. |
| opencode-opus | Claude Opus 5.5 is reported under Claude Code rather than a duplicate OpenCode harness column. |
| opencode-gemini | Superseded by Gemini 4 Neon in the 1.0 launch card. |
| opencode-gemini-4-argon | Superseded by Gemini 4 Neon in the 1.0 launch card. |
| opencode-gemini-4-carbon | Superseded by Gemini 4 Neon in the 1.0 launch card. |
| opencode-kimi-k3 | Highest documented reasoning setting not yet confirmed for the 1.0 launch card. |

## Spread

How far a column's two passes over a set are apart, in percentage points of the measure **Right**, on the items both
passes scored: measured on every item where the passes scored the same items, and estimated from a sample where the
second pass ran a sample. A column with one pass on a set prints "one pass", never zero.

| Column | Model | Set | Spread | Basis |
|---|---|---|---:|---|
| logcat.ai | Claude Opus 5.5 | `android-1.0-v013e` | one pass |  |
| logcat.ai | Claude Opus 5.5 | `android-replay-1.0-v3` | one pass |  |
| logcat.ai | Claude Opus 5.5 | `pcap-1.0-v013c` | one pass |  |
| Claude Code (Fable 5.2) | Claude Fable 5.2 | `android-1.0-v013e` | one pass |  |
| Claude Code (Fable 5.2) | Claude Fable 5.2 | `android-replay-1.0-v3` | one pass |  |
| Claude Code (Fable 5.2) | Claude Fable 5.2 | `pcap-1.0-v013c` | one pass |  |
| Claude Code (Opus 5.5) | Claude Opus 5.5 | `android-1.0-v013e` | one pass |  |
| Claude Code (Opus 5.5) | Claude Opus 5.5 | `android-replay-1.0-v3` | one pass |  |
| Claude Code (Opus 5.5) | Claude Opus 5.5 | `pcap-1.0-v013c` | one pass |  |
| OpenCode (GPT-6.3 Astra) | GPT-6.3 Astra | `android-1.0-v013e` | one pass |  |
| OpenCode (GPT-6.3 Astra) | GPT-6.3 Astra | `android-replay-1.0-v3` | one pass |  |
| OpenCode (GPT-6.3 Astra) | GPT-6.3 Astra | `pcap-1.0-v013c` | one pass |  |
| OpenCode (GPT-6.2 Astra) | GPT-6.2 Astra | `android-1.0-v013e` | one pass |  |
| OpenCode (GPT-6.2 Astra) | GPT-6.2 Astra | `android-replay-1.0-v3` | one pass |  |
| OpenCode (GPT-6.2 Astra) | GPT-6.2 Astra | `pcap-1.0-v013c` | one pass |  |
| OpenCode (Gemini 4 Neon) | Gemini 4 Neon | `android-1.0-v013e` | one pass |  |
| OpenCode (Gemini 4 Neon) | Gemini 4 Neon | `android-replay-1.0-v3` | one pass |  |
| OpenCode (Gemini 4 Neon) | Gemini 4 Neon | `pcap-1.0-v013c` | one pass |  |

## Item statistics

Computed from the stored grades on the measure **Right**, over the scored runs of every column.

- **Solve rate** of an item: the mean points its scored runs earned, over every column. The bins count items solved by
  no run (0%), by up to a quarter, a half and three quarters of the points, by more than three quarters but not all,
  and by every run (100%).
- **Discrimination** of an item: the columns that ran it are ranked by their score on the other items of the same set
  and split (ties by name); the item's mean score in the bottom half of that ranking is taken from its mean score in
  the top half (the middle column of an odd count is left out). It runs from -1 to 1; below 0.2 is low, below 0 is
  negative. An item is counted where at least two columns have another item to be ranked on; a set and split of a
  single item prints n/a.
- **Saturation:** items every column that scored them earned full points on, on every scored run, where at least two
  did, and their share. **Headroom** is what the best column's score on the set and split leaves below 100%.

| Set | Split | Items | Mean solve rate | 0% | to 25% | to 50% | to 75% | below 100% | 100% | Items with discrimination | Mean discrimination | Low | Negative | Saturated | Saturation | Top score | Headroom |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `android-1.0-v013e` | held-out split | 21 | 66.7% | 1 | 1 | 4 | 5 | 7 | 3 | 21 | 0.22 | 8 | 2 | 3 | 14.3% | 85.7% | 14.3% |
| `android-1.0-v013e` | public split | 16 | 64.6% | 3 | 1 | 2 | 1 | 3 | 6 | 16 | -0.04 | 13 | 3 | 6 | 37.5% | 75.0% | 25.0% |
| `android-replay-1.0-v3` | held-out split | 18 | 23.2% | 11 | 0 | 3 | 2 | 2 | 0 | 18 | -0.06 | 16 | 4 | 0 | 0.0% | 33.3% | 66.7% |
| `android-replay-1.0-v3` | public split | 7 | 26.2% | 2 | 3 | 1 | 0 | 1 | 0 | 7 | 0.05 | 4 | 2 | 0 | 0.0% | 71.4% | 28.6% |
| `pcap-1.0-v013c` | held-out split | 87 | 64.4% | 5 | 22 | 8 | 3 | 12 | 37 | 87 | 0.14 | 49 | 4 | 37 | 42.5% | 86.2% | 13.8% |
| `pcap-1.0-v013c` | public split | 57 | 69.6% | 1 | 10 | 10 | 3 | 7 | 26 | 57 | 0.16 | 35 | 4 | 26 | 45.6% | 94.7% | 5.3% |

## Replay items: their fixes are public

A real-tier item replays a bug whose fix was published upstream. For these items, held out means the item's capture,
question and key are not released and every run is cut off from the network and checked for having read the fix. It
does not mean a model has never seen the fix: a fix published before a model was trained may be in what it learned.
The items are counted by when their fix was published.

| `android-replay-1.0-v3`: fix published | Items |
|---|---:|
| 2023 | 1 |
| 2024 | 4 |
| 2025 | 5 |
| 2026 | 15 |

## Disclosures

- **Network isolation across evaluated systems** Every standalone model harness ran inside an offline container with network access disabled across all 206 items (both injected captures and open-source Android replays). A separate 16-item check with live web access enabled across two standalone model columns showed no score change on packet captures and a +0.5 point difference on one Android item.
- **Source access and open-source replay checks** Systems that ship a built-in open-source Android code index run with that index enabled on Android bugreports. All evaluated systems are checked on replay items for reading the published upstream fix; zero runs across all 1,236 runs read the fix.
- **Unanswered runs** OpenCode (Gemini 4 Neon) exited without producing a report on 17 of 206 items (5 packet capture, 10 Android, 2 Android replay). Every unanswered run is scored 0 on both measures rather than excluded.
