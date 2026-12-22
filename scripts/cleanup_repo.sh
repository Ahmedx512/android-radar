#!/usr/bin/env bash
set -euo pipefail
git rm -f --ignore-unmatch go.yml *.go.txt
python3 - <<'PY'
import os, subprocess, shutil
ZWS = ("\u200b", "\u200c", "\u200d", "\ufeff")
for entry in os.listdir("."):
    if any(entry.startswith(z) for z in ZWS) and os.path.isdir(entry):
        cleaned = entry.lstrip("".join(ZWS))
        target = ".github/ISSUE_TEMPLATE" if "ISSUE_TEMPLATE" in cleaned else ("data" if "data" in cleaned else cleaned)
        os.makedirs(target, exist_ok=True)
        for f in os.listdir(entry):
            src, dst = os.path.join(entry, f), os.path.join(target, f)
            if not os.path.exists(dst): subprocess.run(["git", "mv", src, dst], check=False)
            else: subprocess.run(["git", "rm", "-rf", src], check=False)
        shutil.rmtree(entry, ignore_errors=True)
PY
echo "Repo cleanup complete."
