"""Local checks for the verification entry point; no compiler or network required."""
import contextlib
import io
import json
import subprocess
import unittest
from unittest.mock import patch

import check


class VerificationModesTest(unittest.TestCase):
    def test_driver_flags(self):
        for flags in ("-tags=ci", "-tags=foo,ci", "-tags 'foo ci'", "-tags ci"):
            with self.subTest(flags=flags):
                self.assertTrue(check.test_driver_enabled(flags))
        for flags in ("", "-tags=custom", "-tags=circuit", "-trimpath"):
            with self.subTest(flags=flags):
                self.assertFalse(check.test_driver_enabled(flags))

    def test_native_environment_guard(self):
        config = {
            "CGO_ENABLED": "1", "GOFLAGS": "", "GOOS": "windows",
            "GOARCH": "amd64", "GOHOSTOS": "windows", "GOHOSTARCH": "amd64",
        }
        for changes, expected in (
            ({}, ""),
            ({"CGO_ENABLED": "0"}, "CGO_ENABLED"),
            ({"GOFLAGS": "-tags=ci"}, "test-driver"),
            ({"GOARCH": "arm64"}, "native host"),
        ):
            with self.subTest(changes=changes):
                result = subprocess.CompletedProcess([], 0, json.dumps(config | changes), "")
                with patch.object(check.subprocess, "run", return_value=result):
                    actual = check.native_release_environment({})
                if expected:
                    self.assertIn(expected, actual)
                else:
                    self.assertEqual(actual, "")

    def test_release_cannot_skip_native_checks(self):
        for flag in ("--no-race", "--no-build"):
            with patch.object(check.sys, "argv", ["check.py", "--release", flag]):
                with contextlib.redirect_stderr(io.StringIO()):
                    with self.assertRaises(SystemExit) as exc:
                        check.main()
                self.assertEqual(exc.exception.code, 2)

    def test_release_requests_full_verification(self):
        with patch.object(check.sys, "argv", ["check.py", "--release"]), \
                patch.object(check, "native_release_environment", return_value=""), \
                patch.object(check, "check_format"), \
                patch.object(check, "run") as run, contextlib.redirect_stdout(io.StringIO()):
            self.assertEqual(check.main(), 0)
        commands = [call.args[1] for call in run.call_args_list]
        self.assertIn(["go", "mod", "verify"], commands)
        self.assertIn(["go", "vet", "./..."], commands)
        self.assertIn(["go", "test", "./...", "-count=1"], commands)
        self.assertIn(["go", "test", "-race", "./cmd/restic", "-run", "^TestVaultic", "-count=1"], commands)
        self.assertIn(["govulncheck", "./..."], commands)
        self.assertTrue(any("scripts/build.py" in cmd for cmd in commands))


if __name__ == "__main__":
    unittest.main()
