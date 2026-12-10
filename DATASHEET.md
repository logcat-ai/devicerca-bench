# DeviceRCA-Bench 1.0: datasheet

This datasheet answers the questions of *Datasheets for Datasets* (Gebru et al.) for this release. Every count in it
is read from the release's `MANIFEST.json` (bundle digest `bbb09861e643b230868a5a149b7a65a9ed6ce3b6808eb9541576a6c4557a975c`).

## Motivation

DeviceRCA-Bench measures whether a system finds the root cause of a device failure from the captures an engineer
would be handed: bug reports, traces and network traffic. Each item is a set of captures and a
question about a symptom they show. Its key states where the failure is fixed, the kind of fault, what a right answer
must name, and checkable facts about the symptom.

Root-cause analysis on devices has had no shared, checkable test: a report can read well and point at the wrong
place. This benchmark scores the place and the fault against a key, and every report it scores is an RCAfile
document ([rcafile.org](https://rcafile.org)), so any system that writes the format can be scored the same way.

DeviceRCA-Bench is built and maintained by logcat.ai. Results are published at
[logcat.ai/benchmark](https://logcat.ai/benchmark), and the data, documents and scoring code at
[github.com/logcat-ai/devicerca-bench](https://github.com/logcat-ai/devicerca-bench).

## Composition

This release holds 3 sets and 206 items. A **keyed** item has a fault to find. A
**control** item has none: its right answer is that no fault caused what the question asks about.

| Set | What it holds | Tier | Public keyed | Public controls | Held-out keyed | Held-out controls | Items |
|---|---|---|---:|---:|---:|---:|---:|
| `android-1.0-v013e` | Android bugreports and host-side network captures recorded from real AOSP Cuttlefish virtual device system images across network, DNS, TLS, connectivity, and system-fault classes with paired healthy controls. | injected | 11 | 5 | 13 | 8 | 37 |
| `android-replay-1.0-v3` | Android crash and hang bugreports recorded by replaying real, publicly fixed upstream bugs in open-source Android applications and libraries on AOSP Cuttlefish virtual devices. | real | 7 | 0 | 18 | 0 | 25 |
| `pcap-1.0-v013c` | Packet captures recorded from real Linux network stacks and open-source network services (nginx, Unbound, Eclipse Mosquitto) running in virtual machines, covering 13 network-fault classes and paired healthy controls. | injected | 33 | 24 | 54 | 33 | 144 |
| **All** | | | 51 | 29 | 85 | 41 | 206 |

The public split, 80 items, is published with its keys. The held-out split, 126
items, is not published in any form: its ids, questions, captures and keys stay private, and the card prints only its
counts and intervals.

No item holds data from a customer or from any real person's device. Every capture was recorded on virtual devices
and networks built for this benchmark.

## Collection process

### Injected tier

An injected item is made by putting a fault into a running system on purpose. A fault is drawn from a catalogue of
fault classes, and the system is run twice from the same warmed starting state: once with the fault, and once as a
twin with the same plan and the fault set to zero strength. An item is kept only when the symptom its question asks
about is present in the faulted run and absent from the twin, the injection is recorded as having taken effect, and
the symptom falls at the cause's place and inside the fault's window. What was injected, where and when, is recorded
as the item is made. Every key is checked against its run's record, and both runs of the pair are checked as the item
is made.

A control item runs both arms at zero strength, so nothing is injected. A control asks about behaviour both runs show,
or about trouble neither run shows in the asked window, and tests whether a system names a fault where there is none.

A third kind of item also runs both arms at zero strength, but asks about trouble both runs show that one scripted
event outside the device alone caused: a visit, in the phone's day of use, to a misconfigured site. Its key names that
outside cause, at the site. It has a fault to find, so it is counted as keyed, not as a control.

- **Android network faults** are recorded on a virtual Android phone running a scripted day of use against a local
  network that serves the day's sites. The faults are network faults: lost access points, failed TLS, link loss,
  added latency, failed name resolution and weak signal.
- **Packet capture** items are recorded on a network of open-source servers and clients, addressed by reserved
  example host names.

### Real tier

A real-tier item reproduces a real Android app crash or hang that was fixed upstream. The app's build from before
the fix and its build from after it are each installed on a virtual phone and driven through the bug's reproduction.
An item is kept only when the before-fix build fails on every attempt and the after-fix build never does. Its key's
place is where the published fix changed the code.

### How each set's captures were made

How each injected family's captures were made is stated here and on the card, with each set's disclosures below it.

#### `android-1.0-v013e`

Family `android`: Each item is captured from real Android system images running in virtual machines, with the fault injected in one run and absent from its paired twin.

- **Capture method and environment characteristics** Each item is captured from real Android system images running in virtual machines, with the fault introduced in one run and absent from its paired twin. Standard AOSP Cuttlefish virtual-device identity constants are retained. Host-tap packet captures use snaplen=1600, preserving headers, DNS, TCP handshakes/retransmissions, and TLS ServerHello lengths. Uniform test-network characteristics present across both arms: bugreport NetworkDiagnostics (--diag) ICMPv4 probes to 8.8.8.8 (payloadLength 0 and 1472) and cellular gateway reading FAILED; DNS-over-TLS probes to 8.8.8.8:853 timing out at 2500ms and Wi-Fi DNS-over-TLS to the AP reading ECONNREFUSED; release 15/16/17 mDNS egress drop rules (oem_out DROP udp dpt:5353 and release-17 serviceDiscovery 5353 EPERM logs) plus _adb._tcp:5555 registration lines; virtual radio RSSI pinned at -1; noHTTPSlookup log lines on releases below 17; and Wi-Fi-only traffic on the busy workload profile.

#### `android-replay-1.0-v3`

The captures replay a real bug on a virtual phone, before and after its upstream fix.

- **Public upstream fixes** Each crash and hang replay reproduces a real bug whose upstream fix is public. Evaluated systems are isolated from the network and checked for reading the published fix; any run that read its fix is excluded and counted. Standard AOSP Cuttlefish virtual-device identity constants are retained.

#### `pcap-1.0-v013c`

Family `pcap`: Each item is a packet capture recorded from real network stacks running in virtual machines, with the fault injected in one run and absent from its paired twin.

- **Capture method and environment characteristics** Each item is a packet capture recorded from real network stacks running in virtual machines, with the fault introduced in one run and absent from its paired twin. Uniform test-network characteristics present across both arms: one client host per role; discovery-only hosts on a fixed timer grid (with routine wpad/isatap/printer-3f NXDOMAIN queries); multicast TTL 1 with random mDNS source ports; environment booted at capture start (MQTT $SYS/broker/uptime matching capture age); 30-60 us RTT to routed servers; one TCP stack fingerprint; uniform random sensor payloads and a repeated telemetry feed; virtual gateway ARP/RS behaviour; and NTP server timestamps matching the capture clock.

## Preprocessing

Captures are published as recorded, under neutral file names that do not reveal the fault or whether there is one.
Host-specific paths and identifiers of the machines that recorded them are replaced before release. A release scan
over the exact bundle checks it for identifying values, for a provenance record on every item, and for any trace of
a held-out item, and is shown failing on a planted value of each kind before its clean result is accepted.

## Keying: per set, as below

Each set's keys carry the label the table below states.

A key labelled "recorded from the generator's sealed log" states the fault the generator injected into its item: its place, its kind and the fix it calls for, as the sealed log of the run records them. Every fact it states is re-run on the capture with no network.

Every other key is derived twice, by two different model families, in separate sessions that see only the item's captures, its question and the record of how the item was made, each running its model at the highest reasoning setting its provider documents. Neither session sees the other's answer. A script then checks every stated fact against the record and the captures, and re-runs each fact's command on the capture with no network. Keys whose two derivations differ, or whose checks fail, are decided by the operator; a seeded sample of the rest is audited by the operator.

- **Recorded:** keys stated by the generator that made the item, labelled **recorded from the generator's sealed log**.
- **Keyed from the fix:** keys recorded from a replay's upstream fix, labelled **keyed from the upstream fix, reviewed by the maintainers**.
  The maintainers' review settles each one, so each is counted operator-decided too.
- **Settled by agreement:** two independent derivations give the same answer, the record of how the item was made
  gives it too, and every check passes.
- **Operator-decided:** keys the operator settled. Where the derivations differ, or a check fails, the operator decides
  each one alone, reading the evidence first (the capture lines, the record, the check results) and only then the two
  answers, labelled A and B with their source hidden. No score of any system is shown.
- **Audited:** a seeded random sample of the settled keys, drawn after settling and reviewed by the operator in the
  same way; the table below states how many.
- **Audit errors:** audited keys the operator found wrong. Each was corrected, or its item dropped from the release, before the release was frozen.

| Set | Label | Recorded | Keyed from the fix | Settled by agreement | Operator-decided | Audited | Audit errors |
|---|---|---:|---:|---:|---:|---:|---:|
| `android-1.0-v013e` | operator-settled | 0 | 0 | 0 | 37 | 0 | 0 |
| `android-replay-1.0-v3` | operator-settled | 0 | 18 | 0 | 25 | 0 | 0 |
| `pcap-1.0-v013c` | recorded from the generator's sealed log | 144 | 0 | 0 | 0 | 0 | 0 |
| **All** | | 144 | 18 | 0 | 62 | 0 | 0 |

## Uses

**Intended uses.** Measuring how well a system finds root causes in device captures; comparing systems on the same
items under one scoring rule; studying where diagnoses go wrong. The public split is for development, for checking a
grader, and for reading what the keys expect.

**Out of scope.**

- Reporting a score on the public split as a held-out score. Public items are open, so a system can be tuned on them.
- Estimating how often a fault happens on real devices. The mix of faults is the catalogue's, not the world's.
- Measuring the traffic of real users' networks or devices. Every capture comes from the virtual systems the
  collection section above describes.
- Identifying any person, device owner or organisation. No item holds such data, and none may be added to it.

## Results columns

The results card compares systems on these items, each column named by its name and model. Every comparator column
runs at its model's highest documented reasoning setting, and a product's column at the setting its maker measured
as its best; the setting is printed beside each column and checked against what each of its runs recorded.
logcat.ai runs its investigator at high; max was tested on 20 items and scored no better at 2.9x the cost.
The measurement: [docs/notes/product-reasoning-setting.md](https://github.com/logcat-ai/devicerca-bench/blob/main/docs/notes/product-reasoning-setting.md), in the benchmark's public repository.

## Distribution and licences

The public split is published with its `MANIFEST.json`, which lists every file's SHA-256 and a top-level digest; a
download is checked against it without trusting the host. Downloads and the card are listed at
[logcat.ai/benchmark](https://logcat.ai/benchmark); the scoring code is at
[github.com/logcat-ai/devicerca-bench](https://github.com/logcat-ai/devicerca-bench).

- **Data and documentation**, including this datasheet, the item format and the methodology: [Creative Commons
  Attribution 4.0](https://creativecommons.org/licenses/by/4.0/).
- **Code**, including the grader and the item format's tools: [Apache License, Version
  2.0](https://www.apache.org/licenses/LICENSE-2.0).
- **The RCAfile specification** text: Creative Commons Attribution 4.0, as published at
  [rcafile.org](https://rcafile.org).

### Third-party software whose output appears in the captures

- **Linux network stack, nginx, Unbound, and Eclipse Mosquitto**, GPL-2.0-only, BSD-2-Clause, BSD-3-Clause, EPL-2.0 (https://www.kernel.org). Real network stacks and open-source network services running in isolated virtual machines
- **Android Open Source Project (AOSP Cuttlefish)**, Apache-2.0, GPL-2.0-only (Linux kernel) (https://source.android.com). Real AOSP Cuttlefish virtual device system images; standard virtual-device identity constants are retained and disclosed
- **AndroidX**, Apache-2.0 (https://github.com/androidx/androidx). Public upstream bug replayed on AOSP Cuttlefish
- **Organic Maps**, Apache-2.0 (https://github.com/organicmaps/organicmaps). Public upstream bug replayed on AOSP Cuttlefish
- **AndroidX Media3**, Apache-2.0 (https://github.com/androidx/media). Public upstream bugs replayed on AOSP Cuttlefish
- **AnkiDroid**, AGPL-3.0-or-later (https://github.com/ankidroid/Anki-Android). F-Droid FOSS build; public upstream bug replayed on AOSP Cuttlefish

## Maintenance

DeviceRCA-Bench is built and maintained by logcat.ai.

- **Versions.** The dataset carries its own version. A held-out refresh is a minor version. A corrected key is a
  patch version with a changelog line naming the item; no key is ever changed in place.
- **Held-out refresh.** On the schedule published at [logcat.ai/benchmark](https://logcat.ai/benchmark), sooner if
  a contamination check trips, a new held-out split is made and the retiring held-out items join the public split.
- **Errors.** A suspected wrong key is reported through the benchmark's public repository,
  [github.com/logcat-ai/devicerca-bench](https://github.com/logcat-ai/devicerca-bench), and reviewed by the operator in
  the same evidence-first way as a key.
  Every correction and every answered challenge is recorded in that repository's errata and key-challenge log,
  `ERRATA.md` at its root, which also says how to file a challenge.
