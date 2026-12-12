"""Summarize a complete measurement file. Run with Python 3.10 or newer."""
import csv
import math
import statistics
import sys
from collections import defaultdict
from pathlib import Path

raw = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(__file__).with_name("samples.csv")
groups = defaultdict(list)
with raw.open(encoding="utf-8", newline="") as stream:
    for row in csv.DictReader(stream):
        groups[int(row["pairs_per_shard"]), int(row["delay_ms"]), row["strategy"]].append(row)

methods = ["direct", "coded", "doubled"]
sizes = [32768, 1048576]
assert set(groups) == {(s, d, m) for s in sizes for d in [0, 6] for m in methods}
print("| Pairs per shard | Delay (ms) | Method | Ready median | Ready p95 | Joined median | Mean CPU |")
print("|---:|---:|---|---:|---:|---:|---:|")
metrics = {}
for size in sizes:
    for delay in [0, 6]:
        orders = defaultdict(list)
        for method in methods:
            rows = groups[size, delay, method]
            assert len(rows) == 396
            for i, row in enumerate(rows):
                assert (int(row["batch"]), int(row["trial"])) == divmod(i, 33)
                assert int(row["worker"]) == i % 3
                assert 0 < int(row["ready_ns"]) <= int(row["joined_ns"])
                assert bool(row["batch_cpu_ns"]) == (i % 33 == 0)
                if i % 33 == 0:
                    orders[i // 33].append(int(row["order"]))
            ready = sorted(int(r["ready_ns"]) for r in rows)
            joined = statistics.median(int(r["joined_ns"]) for r in rows)
            cpu = sum(int(r["batch_cpu_ns"] or 0) for r in rows) / len(rows)
            median = statistics.median(ready)
            p95 = ready[math.ceil(.95 * len(ready)) - 1]
            metrics[size, delay, method] = median, cpu
            report = " | ".join(f"{n/1e6:.3f}" for n in (median, p95, joined, cpu))
            print(f"| {size:,} | {delay} | {method} | {report} |")
        assert all(sorted(o) == [0, 1, 2] for o in orders.values())
        assert len({tuple(o) for o in orders.values()}) == 6
normal, ref_cpu = metrics[sizes[-1], 6, "direct"]
coded, coded_cpu = metrics[sizes[-1], 6, "coded"]
print(f"\nLarge delayed cell: {100 * (1 - coded/normal):.1f}% lower median ready time, "
      f"{coded_cpu/ref_cpu:.2f}x CPU. Thresholds met: "
      f"{coded <= 0.75 * normal and coded_cpu <= 2.5 * ref_cpu}.")
