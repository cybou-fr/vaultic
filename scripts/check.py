#!/usr/bin/env python3
"""One local command that checks Vaultic before a commit. NO CI.

    py scripts/check.py            format, vet, tests, race detector, build
    py scripts/check.py --quick    format, vet and a fast subset of the tests
    py scripts/check.py --no-race  everything except the race detector
    py scripts/check.py --no-build everything except building dist/
    py scripts/check.py --full-engine  add upstream-wide vet and tests
    py scripts/check.py --release      native toolchain, full engine, race, build, vulnerability scan

Formatting is checked on the file content with line endings normalised, so a
Windows checkout with CRLF endings (core.autocrlf) is judged like the commit
that Git will store. Only Vaultic's own Go files are checked; the restic code
that Vaultic embeds is left as it is upstream.
"""
import argparse
import contextlib
import glob
import hashlib
import io
import json
import os
import re
import shlex
import shutil
import subprocess
import sys
import tarfile
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
RESTIC_REV = "6aa3a516ce654808a1f28f9fa21e9b7c8e6e90bf"
RESTIC_SHA256 = "6318c51f187bafbaf33d1ab6dcb5abde9a94de11476651cbb2982f1ba89ca8a8"


@contextlib.contextmanager
def engine_fixtures(archive):
    """Supply only missing upstream test data for the duration of engine tests."""
    if archive is None:
        yield
        return
    raw = archive.read_bytes()
    if hashlib.sha256(raw).hexdigest() != RESTIC_SHA256:
        raise ValueError("unexpected restic archive SHA-256")
    created = {}
    try:
        with tarfile.open(fileobj=io.BytesIO(raw), mode="r:gz") as source:
            for member in source:
                if not member.isfile() or "/testdata/" not in member.name:
                    continue
                prefix, relative = member.name.split("/", 1)
                target = ROOT / relative
                if prefix != "restic-" + RESTIC_REV or target.resolve() != target or not target.is_relative_to(ROOT):
                    raise ValueError(f"invalid fixture path {member.name}")
                if target.exists():
                    continue
                target.parent.mkdir(parents=True, exist_ok=True)
                contents = source.extractfile(member).read()
                with target.open("xb") as output:
                    output.write(contents)
                created[target] = hashlib.sha256(contents).digest()
        print(f"Supplied {len(created)} missing restic fixtures", flush=True)
        yield
    finally:
        for path, digest in created.items():
            if path.is_file() and path.resolve() == path and hashlib.sha256(path.read_bytes()).digest() == digest:
                path.unlink()

# Vaultic's own sources: everything named vaultic_*.go plus the entry point.
OWN_GLOBS = ("cmd/restic/vaultic_*.go", "cmd/restic/main.go")

# A subset that runs in well under a minute (no real repositories).
QUICK_TESTS = "^TestVaultic(Schedule|Stale|Retention(Validation|Only|Never|Buckets)|Confirm|Parse|Secret|Autostart|Background|Tray|WindowCloser|Settings|Coordinator)"


def find_gcc_dirs():
    """Directories that hold a C compiler on Windows (Fyne needs cgo)."""
    if sys.platform != "win32" or shutil.which("gcc"):
        return []
    patterns = (r"C:\Qt\Tools\mingw*\bin", r"C:\msys64\ucrt64\bin", r"C:\msys64\mingw64\bin", r"C:\mingw64\bin")
    return [p for pattern in patterns for p in sorted(glob.glob(pattern)) if (Path(p) / "gcc.exe").exists()][:1]


def environment():
    env = dict(os.environ)
    extra = find_gcc_dirs()
    if extra:
        env["PATH"] = os.pathsep.join(extra + [env.get("PATH", "")])
    return env


def run(name, args, env, results):
    print(f"\n== {name}\n+ {' '.join(args)}", flush=True)
    start = time.time()
    try:
        code = subprocess.run(args, cwd=ROOT, env=env).returncode
    except OSError as exc:
        print(f"BLOCKED: {exc}")
        code = 1
    results.append((name, code == 0, time.time() - start))
    return code == 0


def check_format(env, results):
    """gofmt on normalised content of Vaultic's own files."""
    print("\n== gofmt (line endings normalised)", flush=True)
    start = time.time()
    files = sorted({Path(f) for pattern in OWN_GLOBS for f in glob.glob(str(ROOT / pattern))})
    bad = []
    for file in files:
        raw = Path(file).read_bytes().replace(b"\r\n", b"\n")
        proc = subprocess.run(["gofmt", "-l"], input=raw, capture_output=True, env=env)
        if proc.returncode != 0:
            print(proc.stderr.decode(errors="replace"))
            bad.append(file)
        elif proc.stdout.strip():
            bad.append(file)
    for file in bad:
        print("not formatted:", file.relative_to(ROOT).as_posix())
    print(f"{len(files)} files checked, {len(bad)} to format (run: gofmt -w <file>)")
    results.append(("gofmt", not bad, time.time() - start))
    return not bad


def test_driver_enabled(goflags):
    """Recognise ci in Go's global build tags, including comma-separated tags."""
    args = shlex.split(goflags)
    for i, arg in enumerate(args):
        if arg == "-tags" and i + 1 < len(args):
            tags = args[i + 1]
        elif arg.startswith("-tags="):
            tags = arg[len("-tags="):]
        else:
            continue
        if "ci" in re.split(r"[,\s]+", tags):
            return True
    return False


def native_release_environment(env):
    """Reject headless and cross-target environments for native verification."""
    fields = ["CGO_ENABLED", "GOFLAGS", "GOOS", "GOARCH", "GOHOSTOS", "GOHOSTARCH"]
    try:
        proc = subprocess.run(["go", "env", "-json", *fields], cwd=ROOT, env=env,
                              capture_output=True, text=True, check=True)
        config = json.loads(proc.stdout)
        if config["CGO_ENABLED"] != "1":
            return "CGO_ENABLED must be 1 for native release checks."
        if test_driver_enabled(config["GOFLAGS"]):
            return "Remove the Fyne ci test-driver tag from GOFLAGS."
        if (config["GOOS"], config["GOARCH"]) != (config["GOHOSTOS"], config["GOHOSTARCH"]):
            return "Release verification must target the native host OS and architecture."
    except (OSError, subprocess.SubprocessError, ValueError, KeyError) as exc:
        return f"Cannot determine native Go environment: {exc}"
    return ""


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    modes = parser.add_mutually_exclusive_group()
    modes.add_argument("--quick", action="store_true", help="format, vet and a fast subset of the tests")
    modes.add_argument("--full-engine", action="store_true", help="also vet and test the entire embedded engine")
    modes.add_argument("--release", action="store_true", help="native full-engine, race, build and vulnerability checks")
    parser.add_argument("--no-race", action="store_true", help="skip the race detector")
    parser.add_argument("--no-build", action="store_true", help="skip building dist/")
    parser.add_argument("--restic-archive", type=Path, help="pinned restic source tar.gz for missing engine fixtures")
    args = parser.parse_args()
    if args.restic_archive and not (args.release or args.full_engine):
        parser.error("--restic-archive requires --release or --full-engine")

    if args.release and (args.no_race or args.no_build):
        parser.error("--release cannot skip the race detector or native build")
    env = environment()
    if args.release:
        problem = native_release_environment(env)
        if problem:
            print("BLOCKED: " + problem)
            return 1
    results = []
    if args.release:
        run("module verification", ["go", "mod", "verify"], env, results)
    check_format(env, results)
    run("go vet", ["go", "vet", "./cmd/restic"], env, results)
    if args.quick:
        run("tests (quick subset)", ["go", "test", "./cmd/restic", "-run", QUICK_TESTS, "-count=1"], env, results)
    else:
        run("tests", ["go", "test", "./cmd/restic", "-run", "^TestVaultic", "-count=1"], env, results)
        if args.full_engine or args.release:
            run("full engine vet", ["go", "vet", "./..."], env, results)
            try:
                with engine_fixtures(args.restic_archive):
                    run("full engine tests", ["go", "test", "./...", "-count=1"], env, results)
            except (OSError, ValueError, tarfile.TarError) as exc:
                print(f"BLOCKED: {exc}")
                results.append(("engine fixtures", False, 0))
        if not args.no_race:
            run("race detector", ["go", "test", "-race", "./cmd/restic", "-run", "^TestVaultic", "-count=1"], env, results)
        if not args.no_build:
            run("build", [sys.executable, "scripts/build.py"], env, results)
        if args.release:
            run("vulnerability scan", ["govulncheck", "./..."], env, results)

    print("\n== summary")
    for name, ok, seconds in results:
        print(f"{'ok  ' if ok else 'FAIL'} {name:<24} {seconds:6.1f}s")
    failed = [name for name, ok, _ in results if not ok]
    if failed:
        print("\nFailed:", ", ".join(failed))
        return 1
    print("\nAll selected checks passed.")
    if not args.release:
        print("This is not a native release verification.")
    else:
        print("Manual native UI, installation and recovery acceptance remain required.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
