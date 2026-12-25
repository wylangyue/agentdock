"""Run with python3 -B packaging/linux/test_access.py. No privileges needed."""
import importlib.machinery
import importlib.util
import json
from pathlib import Path
from types import SimpleNamespace
import unittest
from unittest.mock import patch

ROOT = Path(__file__).parent
loader = importlib.machinery.SourceFileLoader("access", str(ROOT / "agentdock-access"))
access = importlib.util.module_from_spec(importlib.util.spec_from_loader("access", loader))
loader.exec_module(access)


class AccessTests(unittest.TestCase):
    def setUp(self):
        self.profile("ubuntu.json")

    def profile(self, filename):
        access.PROFILE = json.loads((ROOT / filename).read_text())
        access.HOME = Path(access.PROFILE["workspace"])
        access.PROGRAM = access.PROFILE["program"]
        access.OWNER = SimpleNamespace(pw_uid=1001, pw_gid=1002)
        access.AGENT = SimpleNamespace(pw_uid=962, pw_gid=955)

    def test_ubuntu(self):
        path = "/home/ubuntu/agentdock/source"
        self.assertEqual(access.project(path), Path(path))
        self.assertEqual(access.arguments(["grant", path, "25"]).mode, "rw")
        self.assertEqual(access.arguments(["grant", path, "ro"]).seconds, 600)
        self.assertIn("bind,nodev,nosuid,ro,X-mount.idmap=u:1001:962:1 g:1002:955:1",
                      access.mount_args(path, "ro"))
        for invalid in ("", "/.ssh", "/backups", "/bin", "/agentdock", "/agentdock/state",
                        "/a/../b", "/a/.git", "/a\nfoo", "/a//b"):
            with self.assertRaises(ValueError):
                access.project("/home/ubuntu" + invalid)

    def test_reyin(self):
        self.profile("reyin/config.json")
        path = "/home/reyin/example"
        self.assertEqual(access.project(path), Path(path))
        self.assertEqual(access.arguments(["request", path, "rw"]).mode, "rw")
        self.assertIn("--map-users", access.mount_args(path, "rw"))
        self.assertIn("--map-groups", access.mount_args(path, "ro"))
        with patch("sys.stderr"), self.assertRaises(SystemExit):
            access.arguments(["grant", path, "25"])
        for invalid in ("/home/ubuntu/project", "/home/reyin/a b", "/home/reyin/githubcli", "/home/reyin/agentdock/source"):
            with self.assertRaises(ValueError):
                access.project(invalid)

    def test_wait_requires_matching_access(self):
        args = access.arguments(["request", "/home/ubuntu/My Project", "rw"])
        flags = [{"ro", "idmapped"}, {"rw"}, {"rw", "idmapped"}]
        with patch.object(access, "mounted", side_effect=flags), patch.object(access.time, "sleep") as sleep, patch("builtins.print"):
            access.request(args)
            self.assertEqual(sleep.call_count, 2)

    def test_timeout(self):
        args = access.arguments(["request", "/home/ubuntu/project", "ro"])
        with patch.object(access, "mounted", return_value=set()), patch.object(access.time, "sleep") as sleep, patch("builtins.print"):
            with self.assertRaises(ValueError):
                access.request(args)
            self.assertEqual(sleep.call_count, 300)


if __name__ == "__main__":
    unittest.main()
