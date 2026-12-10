# logcat.ai entry: reasoning setting

Every comparator column on the results card runs at its model's highest documented reasoning setting. logcat.ai runs
its investigator at **high**, the setting measured as its best. This note is the measurement behind that choice.

## What was compared

The entry was run with its investigator at high and at max on the same 20 benchmark items, one run per setting per
item. The comparison was registered before either set of runs, and every run was graded by the benchmark's grader.

## Results

| Measure | High | Max |
|---|---:|---:|
| Headline score, points over 20 items | 6.0 | 4.0 |
| Right-cause score, points over 20 items | 8.5 | 8.5 |
| Relative median cost per run | 1.0x | 2.9x |
| Median wall time per run | 3.8 min | 15.4 min |
| Runs that ended at a run-time bound | 0 | 1 |

On the headline score, max scored higher than high on 0 items and lower on 2; a sign test over those items gives
p = 0.50. Max cost 2.9 times as much per run, at the median.

## What it shows

With 20 items, this comparison detects only a difference of about 4 points. The scores above are point estimates,
not proof that max is worse than high. They show that max scored no better on these items, at 2.9 times the cost.

## Decision

logcat.ai runs its investigator at high. The setting is printed on its column, and every one of its runs
records the setting it ran at; the card refuses a run that records another.
