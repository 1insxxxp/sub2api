"""Regression checks for local startup freshness and process ownership."""
import importlib.util
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

SPEC = importlib.util.spec_from_file_location("local_dev", Path(__file__).parents[1] / "local_dev.py")
runner = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(runner)


class LocalDevTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.project = Path(self.tmp.name)
        subprocess.run(["git", "init", "-q", str(self.project)], check=True)
        (self.project / "backend").mkdir()
        (self.project / "frontend").mkdir()
        (self.project / "backend/main.go").write_text("package main\n")
        subprocess.run(["git", "config", "user.email", "local@test.invalid"], cwd=self.project, check=True)
        subprocess.run(["git", "config", "user.name", "Local Test"], cwd=self.project, check=True)
        subprocess.run(["git", "add", "backend/main.go"], cwd=self.project, check=True)
        subprocess.run(["git", "commit", "-qm", "fixture"], cwd=self.project, check=True)

    def fingerprint(self):
        with patch.object(runner, "PROJECT", self.project):
            return runner.backend_fingerprint({"GOVERSION": "test"})

    def test_changed_source_with_restored_timestamp_rebuilds(self):
        source = self.project / "backend/main.go"
        before = source.stat()
        original = self.fingerprint()
        source.write_text("package demo\n")
        import os
        os.utime(source, ns=(before.st_atime_ns, before.st_mtime_ns))
        self.assertNotEqual(original, self.fingerprint())

    def test_frontend_and_go_tests_do_not_rebuild_backend(self):
        original = self.fingerprint()
        (self.project / "frontend/page.vue").write_text("<template />")
        (self.project / "backend/main_test.go").write_text("package main")
        self.assertEqual(original, self.fingerprint())

    def test_tracked_test_edits_and_commits_do_not_rebuild_backend(self):
        original = self.fingerprint()
        test = self.project / "backend/main_test.go"
        test.write_text("package main\n")
        subprocess.run(["git", "add", "."], cwd=self.project, check=True)
        subprocess.run(["git", "commit", "-qm", "add tests"], cwd=self.project, check=True)
        self.assertEqual(original, self.fingerprint())
        test.write_text("package main\n// edit a tracked test\n")
        self.assertEqual(original, self.fingerprint())

    def test_committing_unchanged_source_reuses_build(self):
        source = self.project / "backend/main.go"
        source.write_text("package changed\n")
        modified = self.fingerprint()
        subprocess.run(["git", "add", "."], cwd=self.project, check=True)
        subprocess.run(["git", "commit", "-qm", "commit same source"], cwd=self.project, check=True)
        self.assertEqual(modified, self.fingerprint())
        source.unlink()
        self.assertNotEqual(modified, self.fingerprint())

    def test_embedded_sql_and_untracked_source_change_fingerprint(self):
        original = self.fingerprint()
        (self.project / "backend/extra.go").write_text("package main")
        added = self.fingerprint()
        self.assertNotEqual(original, added)
        (self.project / "backend/migrations").mkdir()
        (self.project / "backend/migrations/001.sql").write_text("SELECT 1")
        self.assertNotEqual(added, self.fingerprint())

    def test_toolchain_change_rebuilds(self):
        with patch.object(runner, "PROJECT", self.project):
            self.assertNotEqual(self.fingerprint(), runner.backend_fingerprint({"GOVERSION": "new"}))

    def test_unrelated_listener_is_never_stopped(self):
        with patch.object(runner, "PROJECT", self.project), patch.object(runner, "process_details", return_value=(Path("/other/project"), "node vite")):
            with self.assertRaisesRegex(RuntimeError, "其他进程"):
                runner.require_owned_listener(123, "frontend")

    def test_unrelated_process_in_same_project_is_never_stopped(self):
        with patch.object(runner, "PROJECT", self.project), patch.object(runner, "process_details", return_value=(self.project, "python3 -m http.server")):
            with self.assertRaises(RuntimeError):
                runner.require_owned_listener(123, "backend")

    def test_relative_owned_backend_binary_is_resolved_from_process_cwd(self):
        binary_dir = self.project / ".local-dev"
        binary_dir.mkdir()
        binary = binary_dir / "server-dev-fast"
        binary.write_text("fixture")
        with patch.object(runner, "PROJECT", self.project), patch.object(runner, "DEV_DIR", binary_dir), patch.object(runner, "process_details", return_value=(self.project, ".local-dev/server-dev-fast")):
            self.assertEqual(runner.process_binary_path(123), binary.resolve())
            runner.require_owned_listener(123, "backend")

    def test_env_change_requires_runtime_restart(self):
        env = {"SERVER_PORT": "8081", "DATABASE_PASSWORD": "first"}
        before = runner.runtime_fingerprint(env, b"config")
        env["DATABASE_PASSWORD"] = "second"
        self.assertNotEqual(before, runner.runtime_fingerprint(env, b"config"))

    def test_unrelated_shell_environment_does_not_invalidate_runtime(self):
        env = {"DATABASE_HOST": "127.0.0.1", "CODEX_THREAD_ID": "first", "PWD": "/one"}
        before = runner.runtime_fingerprint(env, b"config")
        env.update(CODEX_THREAD_ID="second", PWD="/two")
        self.assertEqual(before, runner.runtime_fingerprint(env, b"config"))

    def test_fast_frontend_environment_disables_only_background_typechecking(self):
        original = {"PATH": "/usr/bin", "CUSTOM_SETTING": "kept"}
        result = runner.frontend_environment(original)
        self.assertEqual(result["VITE_DEV_SKIP_TYPECHECKER"], "true")
        self.assertEqual(result["VITE_DEV_PROXY_TARGET"], runner.BACKEND_URL)
        self.assertEqual(result["VITE_DEV_PORT"], "3000")
        self.assertEqual(result["CUSTOM_SETTING"], "kept")
        self.assertNotIn("VITE_DEV_SKIP_TYPECHECKER", original)


if __name__ == "__main__":
    unittest.main()
