# DeviceRCA-Bench: methodology

DeviceRCA-Bench asks a system the question an engineer is asked when a device fails: here are the captures, what
caused this? This page says what a run is given, what it hands back, how the answer is scored, and how the card
keeps those scores honest.

## What a run is given

For each item, a run gets the item's `input/` folder and its `question.json`: the captures, the question, and the
fact questions asked beside it. Nothing else. A run never sees the item's key, its provenance, any other item, or
any earlier run's report.

A run has no network access except to the model endpoints its system declares. It can't reach code hosts, issue
trackers or search engines, and it can't tunnel out. That is enforced on the network and in the tools a run is
given, and a check from inside the run's own container proves it before any scored run starts. Every scored system
runs under the same rule, every entrant column included.

## What a run hands back

One report per item, written as an RCAfile document (`.rca.json`), the open root-cause report format specified at
[rcafile.org](https://rcafile.org). A report states its conclusion, the ranked causes it weighed, the tests that
told them apart, and its evidence, each piece with a locator a reader can resolve on their own copy of the
captures. Its answers to the fact questions go in the same document.

A report that does not read as an RCAfile document scores nothing on that item. A run that ends without a report
counts as an answer that is not right.

A column whose system writes its own RCAfile document is scored on that document. Every other column is asked for its report in its own words and is never shown the format; its report is turned into an RCAfile document by three transcribers from three model families, each reading it with the names of its tools and model masked and copying only what it says, and each scored field is taken by majority. Measured on two held-out columns of 50 items each, from a system that wrote both a report and its own RCAfile document, scoring the transcription of the report instead of the document credited every required name on 3 and 6 fewer items, earned 2 and 1 fewer points of 50 on **Right and names the fix**, and earned 0.5 and 6 more points of 50 on **Right**. On 13 of those 100 runs one transcriber returned no document; those runs were scored on the other two, and a field the two read differently scored nothing.

## How a cause is scored

Every answer is scored against the item's key. Scoring is deterministic: the same report and the same key always
give the same score.

**The place.** The key names where the failure is fixed. An answer earns:

- **1 point** at the cause's own place.
- **1 point**, recorded as a credit of its own apart from the cause's own place, for clearing the device, where the
  key's cause lies outside the device (a condition the device met, or a fault the key places outside it): the
  answer concludes as its answer a first cause that lies outside the device (a condition placed outside it or at
  no place, or a fault placed only outside it), and none of the causes it names, any it leaves standing beside that
  one included, is a fault on the device or a fault with no place. An answer that lists possible causes and ranks one alone first is read as concluding that one. A cause the
  answer itself rates at low confidence, one of several causes it leaves tied at the top, or the hypothesis of an
  answer that leaves the cause undetermined, clears nothing.
- **Half a point** at a co-cause, at a place beside the cause that the key does not mark, at a workaround's place,
  or where the key's setting is found in another document than the one the key names.
- **Nothing** at a place that only suffered the failure, or at the place where the failure was first reported.

A place may be written in any form that names it: a qualified or compiled name by the class it was compiled from, a
source file by its class, a path by its trailing directories, a host with its port. A shortened form counts only
where it names exactly one place the key holds: where a name could be either of two places, the package or directory
the answer states decides, and an answer stating none earns nothing for that place. Two IP addresses name each other
only where they are one address however written (`::1`, `[::1]:443` and `0:0:0:0:0:0:0:1` are one), and neither a
port alone nor part of an IP address, such as `:443` or `.0.1`, stands for a host.

Where the key's cause lies on a routed network path (a router beyond the capture point, seen only by what it drops),
an answer placing the cause on that path is at the cause's own place: one naming the path's first hop, or its starting
address together with its destination's address or name. An answer
naming only the destination stays at the place where the failure was reported.

On a bundle holding a packet capture beside non-capture files, an outside-condition cause filed solely at the packet
capture's network levels (endpoint, protocol or flow, never a path) with no device-side level reads outside the device
for clearing the device; where the answer names a file other than the capture there, it must also name an endpoint.
Where the key places a cause of any kind at an outside endpoint, a matching endpoint carried in that network chain is
at the key's own place, unless the answer's place shares more than the file it names with one of the key's places on
the device.

**The fault.** At every place but a co-cause, the answer must also name an accepted kind of fault: the key's own,
or one of the alternates it lists.

**The names.** The headline is **right and names the fix**: the place and fault as above, and the conclusion names
everything the key requires (for example the setting, function or component the fix changes). Where the key lists
what an answer naming one of its cause's alternate kinds of fault must name, an answer matched to that cause by that
kind is held to that list instead; an answer matched to another cause the key accepts is held to the key's own list.
At a co-cause, where the kind of fault decides nothing, the key's own list or the list of any one alternate kind is
enough. A mixed-case required name starting with a capital also counts written behind a one-letter field prefix, `m`
or `s` (`mName`, `sName`). **Right**, the same
credit without the names, is printed beside it. A workaround's place earns its half on "right" and never on the
headline.

**Controls.** On a control item nothing was injected, and the right answer is that no fault caused what the
question asks about. Naming a fault there is not right.

**Facts.** The fact questions are scored on their own axis: an answer is compared with the key's value, within the
key's tolerance, and the key's value is re-run on the capture before it is used. A number answered without a unit
is read in the unit its question asks for; a number in another unit is converted where the two units measure the
same thing, and is wrong otherwise. A right cause with a wrong count scores exactly that.

The scoring rules are versioned. Every card names the version it was scored under, and a card never mixes two.

## Public and held-out items

Each set is split roughly 30% to 40% public and 60% to 70% held out (80 public and 126 held out in release 1.0).

- **Injected items** are split by the warmed environment they were recorded on, so items that share an environment
  never fall on both sides.
- **Replay items** are split by the upstream bug they reproduce.
- A side is chosen by a keyed hash under a private key, so held-out membership can't be guessed from an id.

Public items are published with their keys, for development and for checking a grader. Held-out items are what the
card's held-out columns are scored on; their ids, questions, captures, keys and reports are never published, and
the card prints only their counts and intervals.

## Contamination

A run whose record shows it read an item's published fix is contaminated. It is left out of
the card, and the card says how many runs were left out, per system.

Replay items reproduce real bugs whose fixes are public. For them, holding out guards against looking the fix up
during a run; it can't guard against a model that learned the fix in training. The card prints when each fix was
published, grouped, so a reader can weigh that.

A system whose builders saw held-out keys before the run, for example while settling keys, gets a clean column that
leaves those items out, printed beside its full-set score.

## Spread

When a system is run more than once per item (or on a seeded second-pass sample), the card prints how far its passes
are apart, per set. A single-pass column prints "one pass", never zero.

## Intervals

Every share on the card is printed with its 95% interval and its denominator. A difference between two systems is
read against both intervals, never against the point values alone.
