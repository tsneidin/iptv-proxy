"""Compare the pinned sources with upstream without downloading or running upstream code."""
import os
from pathlib import Path
import re
import subprocess

PARENT = "WireshJ/iptv-proxy"
LIB = "kludgarr/go.xtream-codes"
VERSION = re.compile(r"v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)")


def refs(repo, *patterns):
    result = subprocess.run(
        ["git", "ls-remote", "--exit-code", f"https://github.com/{repo}.git", *patterns],
        capture_output=True, check=True, text=True, timeout=40,
    )
    return {name: sha for sha, name in map(str.split, result.stdout.splitlines())}


def compare(parent, version, pin, upstream, library):
    tags = {}
    for name, sha in library.items():
        tag = name.removeprefix("refs/tags/")
        match = VERSION.fullmatch(tag)
        if match:
            tags[tuple(map(int, match.groups()))] = tag
    if not tags or not VERSION.fullmatch(version):
        raise ValueError("Expected stable Go module tags and a stable go.mod pin")
    name = "refs/tags/" + version
    if library.get(name + "^{}", library.get(name)) != pin:
        raise ValueError("Pinned Kludgarr tag missing or moved. Verify before updating.")
    return [
        ("Parent master", parent, upstream, f"https://github.com/{PARENT}/compare/{parent}...{upstream}"),
        ("Kludgarr stable", version, tags[max(tags)], f"https://github.com/{LIB}/tags"),
        ("Kludgarr HEAD", pin, library["HEAD"], f"https://github.com/{LIB}/compare/{pin}...{library['HEAD']}"),
    ]


def main():
    version = re.search(r"(?m)^\s*github\.com/kludgarr/go\.xtream-codes\s+(\S+)", Path("go.mod").read_text()).group(1)
    parent = Path("UPSTREAM_REVISION").read_text().strip()
    pin = Path("KLUDGARR_REVISION").read_text().strip()
    rows = compare(parent, version, pin, refs(PARENT, "refs/heads/master")["refs/heads/master"],
                   refs(LIB, "HEAD", "refs/tags/v*"))
    lines = ["## Weekly source check", "", "| Source | Pinned | Remote | Result |", "|---|---|---|---|"]
    for label, old, new, url in rows:
        changed = old != new
        if changed:
            print(f"::warning::{label} changed from {old} to {new}. Review {url}")
        lines.append(f"| [{label}]({url}) | {old[:12]} | {new[:12]} | {'Review' if changed else 'Current'} |")
    lines.extend(["", "Read-only check. No code merged or Docker image published."])
    report = "\n".join(lines)
    print(report)
    if "GITHUB_STEP_SUMMARY" in os.environ:
        with open(os.environ["GITHUB_STEP_SUMMARY"], "a") as summary:
            print(report, file=summary)


if __name__ == "__main__":
    main()
