# Paired wrapping sums with one late worker

This is the experiment plan for [Go-Hybrid #5651](https://github.com/limitlessprojects/Go-Hybrid/issues/5651). The earlier scalar model has already passed exhaustive two-bit and seeded full-width checks. This commit records the **new array benchmark and certificate tests** before running them. Base revision `bbb21844`. No compiler or runtime change. Prepared with OpenAI Codex.

## Questions

1. Can a small checker reject a single wrong coefficient or a disallowed shard read in a linear lowering? Test the actual coefficient tables, every single-entry +1 change, duplicate replies and each absent worker. Compare with serial arithmetic, including wraparound. Test the concurrent model with Go's race detector. A wrong sum or publication with fewer than two distinct valid replies disqualifies the lowering.
2. What does recovering after two messages cost? Use three goroutines and three immutable shards A, B and C of paired uint32 values. All workers send once. The three strategies are ordinary one-shard-per-worker fan-in (wait for three), the proposed AB/BC/AC coding (first two), and AB/BC/AC sending both local sums separately (first two, count the overlap once). The last strategy is a control at twice the word budget. Report word counts exclusive of IDs and transport overhead.
3. Time to first exact answer and time to drain all workers are separate. Also measure process user plus kernel CPU time over batches. Start a trial before channel allocation and goroutine launch. End the first clock as soon as the answer is decoded. Drain and join before the next trial. Check every answer against a serial sum computed outside the timed trials.

## Planned run

Pinned Go 1.26.9, Windows amd64, GOMAXPROCS=3. Use deterministic generated inputs with 32,768 and 1,048,576 pairs per shard. Compare no added delay with one worker sleeping 6 ms before reading. Rotate the delayed ID evenly. After warm-up run 12 batches of 33 trials for each strategy in each cell, cycling all six strategy orders twice. Keep all trials. Report median and p95 ready time, median drain time, and mean process CPU per trial. No conclusions from tiny or zero CPU deltas due to timer granularity.

Primary test on the larger delayed cell: require at least 25% lower median time to answer than ordinary fan-in at no more than 2.5 times its process CPU per trial. Also report the no-delay cost and the four-word control even if unfavorable. If the thresholds fail, drop the latency recommendation for this setting. A pass supports further testing only for delayed work. Artificial sleeps say nothing about the actual incidence of stragglers. Do not claim higher throughput unless the drain results support it.

