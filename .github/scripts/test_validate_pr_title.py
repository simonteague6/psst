import os
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

from validate_pr_title import valid_title


SCRIPT = Path(__file__).with_name("validate_pr_title.py")
WORKFLOW = SCRIPT.parent.parent / "workflows" / "pr-title.yml"


class PullRequestTitleTests(unittest.TestCase):
    def test_conventional_titles_include_release_pr_and_breaking_changes(self):
        for title in (
            "fix: handle empty input",
            "feat(cli)!: change flags",
            "chore(main): release 0.1.0",
            "docs: explain installation",
            "style: format source",
            "refactor(parser): simplify matching",
            "perf: reduce allocations",
            "test: cover search",
            "build: pin Go version",
            "ci: run checks",
            "revert: undo bad change",
        ):
            with self.subTest(title=title):
                self.assertTrue(valid_title(title))

    def test_invalid_titles_are_rejected(self):
        for title in (
            "", "Update README", "feature: add search", "Feat: add search",
            "fix: ", "fix:no space", "fix(): empty scope", "fix: line one\nfeat: line two",
        ):
            with self.subTest(title=title):
                self.assertFalse(valid_title(title))

    def test_untrusted_title_is_data_not_shell_code(self):
        with tempfile.TemporaryDirectory() as temp:
            marker = Path(temp) / "executed"
            title = f"fix: $(touch {marker})"
            result = subprocess.run(
                [sys.executable, str(SCRIPT)],
                env={**os.environ, "PR_TITLE": title},
                capture_output=True,
                text=True,
            )
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertFalse(marker.exists())

    def test_workflow_checks_title_edits_with_metadata_only(self):
        workflow = WORKFLOW.read_text()
        self.assertIn("pull_request_target:", workflow)
        for event in ("opened", "reopened", "synchronize", "edited", "ready_for_review"):
            self.assertIn(event, workflow)
        self.assertIn("contents: read", workflow)
        self.assertIn("PR_TITLE: ${{ github.event.pull_request.title }}", workflow)
        self.assertNotIn("github.event.pull_request.head", workflow)


if __name__ == "__main__":
    unittest.main()
