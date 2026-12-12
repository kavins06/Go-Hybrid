# What two words per worker buy

[Proposal #5651](https://github.com/limitlessprojects/Go-Hybrid/issues/5651) asks whether a collector can recover two exact wrapping sums after any two of three replies, with each worker limited to two input shards and two uint32 words of payload.

**Keep the algebraic result. Leave ordinary fan-in as the default.** Redundancy gave a much earlier answer in the artificial delay case. Sending two words per worker performed similarly to sending four, and both forms of redundancy did more work. The [precommitted CPU criterion](PLAN.md) remains unresolved.

### Results

Go 1.26.9 on Windows amd64, three Go execution slots. Every row below contains 396 trials. Wall times are in milliseconds, with p95 by nearest rank. Each trial starts before allocating the channel and launching the workers. `Ready` ends after decoding, and `Joined` ends after receiving all messages and waiting for the workers. The two clocks share the same start. Time to join includes time already spent waiting for the answer.

| Pairs per shard | Added delay | Method | Words per worker | Ready median | Ready p95 | Joined median |
|---:|---:|---|---:|---:|---:|---:|
| 32,768 | 0 | Direct | 2 | 0.032 | 0.068 | 0.032 |
| 32,768 | 0 | Coded | 2 | 0.044 | 0.087 | 0.048 |
| 32,768 | 0 | Doubled | 4 | 0.045 | 0.087 | 0.049 |
| 32,768 | 6 | Direct | 2 | 6.471 | 6.901 | 6.472 |
| 32,768 | 6 | Coded | 2 | 0.262 | 0.493 | 6.538 |
| 32,768 | 6 | Doubled | 4 | 0.207 | 0.467 | 6.467 |
| 1,048,576 | 0 | Direct | 2 | 0.888 | 1.190 | 0.888 |
| 1,048,576 | 0 | Coded | 2 | 1.548 | 1.884 | 1.563 |
| 1,048,576 | 0 | Doubled | 4 | 1.544 | 1.968 | 1.553 |
| 1,048,576 | 6 | Direct | 2 | 7.422 | 9.027 | 7.423 |
| 1,048,576 | 6 | Coded | 2 | 1.740 | 5.003 | 8.104 |
| 1,048,576 | 6 | Doubled | 4 | 1.740 | 5.119 | 8.126 |

Direct workers each read one shard. Coded and doubled workers each read two. The doubled control sends both partial sums, allowing the collector to ignore the repeated shard. Payload excludes IDs and channel overhead. These are shared-memory trials with a rotating sleeper, so neither transport savings nor the prevalence of actual stragglers has been measured.

* With a late worker in the larger case, median time to answer fell 76.6% for coded versus direct. Waiting for **all** workers took longer. A system that cannot use a result before joining sees no throughput win here.
* With no injected delay the larger coded case took **1.74 times** as long to answer as direct. The two-word constraint is what makes coding interesting. Without it the four-word control is a simpler option.
* The first attempt at timing [could not resolve many samples](TIMER.md). The table uses all rows of [the high-resolution run](samples.csv), with a 10 MHz counter. All three runs checked every result against the same serial reference. No timing outliers were discarded.

### CPU and repeatability

Windows reported zero process CPU deltas in 97 of 144 batches in the high-resolution run. For the larger delayed case the process CPU ratio was 1.95 times direct. In [a separate run with cycle counters](cycles.csv), the median ready times were 7.478 ms direct, 1.742 ms coded and 1.726 ms doubled. The CPU ratio was 2.68, and 85 of 144 batches had a zero CPU delta. These ratios straddle the 2.5 cutoff. They cannot establish the CPU requirement.

The additional [process cycle counter](https://learn.microsoft.com/en-us/windows/win32/api/realtimeapiset/nf-realtimeapiset-queryprocesscycletime) gave positive deltas in every batch. In the larger delayed case it averaged 14.60 million cycles for direct, 24.95 million for coded and 24.38 million for doubled per trial. This comparison is in cycles only. It does not replace the CPU-time test.

### Correctness boundary

The checker evaluates every entry of the composed linear maps modulo 2^32 and verifies the three allowed read sets. The test rejected all 36 single-entry encoder changes, all 24 decoder changes and six forbidden shard substitutions. Other tests cover both reply orders, each absent worker, duplicate and invalid IDs, closed channels and the concurrent array implementation. The model supplies only the declared slices to each worker. A full compiler would still have to establish purity, restrict actual memory accesses, check sendability and preserve the lifetime of the late worker's inputs. The Go race detector passed the tests. It cannot prove these compiler obligations.

### Reproduce

Use this directory as a standalone module. The normal tests are portable. Collecting the timing CSV uses Windows. This code was prepared and tested with OpenAI Codex.

```powershell
go vet ./...
go test -race -count=1 .
python summary.py samples.csv
python summary.py cycles.csv
$env:PAIRED_CSV = "recheck.csv"
go test -run '^TestMeasure$' -count=1 -timeout 3m -v .
python summary.py recheck.csv
```

Choose a new filename each time. The current collector records both time and cycles. To reproduce the first high-resolution run without the cycle counter use commit `a4fb32a`. To inspect the initial low-resolution run use `a4a92c0`. The plan is in `9861e4f`.
