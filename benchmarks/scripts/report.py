import csv
import re
import sys
from pathlib import Path

root = Path(__file__).resolve().parents[1]
rows = []
for path in sorted((root / 'results/raw').glob('*/*.txt')):
    text = path.read_text()
    rate = re.search(r'^Requests/sec:\s+([\d.]+)', text, re.M)
    p99 = re.search(r'^\s*99%\s+([\d.]+)(us|ms|s)\b', text, re.M)
    if rate and p99:
        ms = float(p99[1]) * {'us': 0.001, 'ms': 1, 's': 1000}[p99[2]]
        rows.append((path.parent.name, path.stem, float(rate[1]), ms))

if not rows:
    sys.exit('no wrk latency reports in results/raw')
with (root / 'results/processed/summary.csv').open('w', newline='') as out:
    writer = csv.writer(out)
    writer.writerow(('run', 'workload', 'requests_per_second', 'p99_ms'))
    writer.writerows(rows)

if '--plots' in sys.argv:
    import matplotlib.pyplot as plt

    labels = [f'{run}/{name}' for run, name, _, _ in rows]
    fig, axes = plt.subplots(1, 2, figsize=(14, max(4, len(rows) * 0.4)))
    for ax, column, title in zip(axes, (2, 3), ('requests/s', 'p99 (ms)')):
        ax.barh(labels, [row[column] for row in rows])
        ax.set_xlabel(title)
    fig.tight_layout()
    fig.savefig(root / 'plots/summary.png')
