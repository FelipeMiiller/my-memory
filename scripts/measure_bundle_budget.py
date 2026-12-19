#!/usr/bin/env python3
"""Mede o orcamento gzip dos bundles da viewer (mesma medicao do CI).

O CI mede `gzip -9 -c <asset> | wc -c` sobre `dist/assets/*.js` (plugin) e
`dist-pwa/assets/*.js` (PWA). Este script reproduz a mesma conta para uso
local, sem depender de `gzip` no PATH do Windows.
"""

import glob
import gzip
import sys

BUDGETS = (
    ("PLUGIN", "viewer/dist/assets/*.js", 163840),
    ("PWA", "viewer/dist-pwa/assets/*.js", 176128),
)


def main() -> int:
    failed = False
    for label, pattern, budget in BUDGETS:
        total = 0
        for path in sorted(glob.glob(pattern)):
            size = len(gzip.compress(open(path, "rb").read(), 9))
            total += size
            print(f"  {label} {path} -> {size} bytes gzip")
        status = "OK" if total <= budget else "FAIL"
        print(f"Total {label}: {total} bytes gzip (budget {budget}) -> {status}")
        if total > budget:
            failed = True
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
