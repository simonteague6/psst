"""Validate the squash-merge commit subject supplied by a pull request title."""

import os
import re
import sys


TITLE = re.compile(
    r"(?:fix|feat|chore|docs|style|refactor|perf|test|build|ci|revert)"
    r"(?:\([A-Za-z0-9][A-Za-z0-9._/-]*\))?!?: [^\s\r\n][^\r\n]*\Z"
)


def valid_title(title: str) -> bool:
    return TITLE.fullmatch(title) is not None


def main() -> int:
    title = os.environ.get("PR_TITLE", "")
    if valid_title(title):
        print("PR title follows Conventional Commits.")
        return 0
    print(
        "PR title must be type(scope)!: description (scope and ! optional); "
        "type: fix, feat, chore, docs, style, refactor, perf, test, build, ci, revert.",
        file=sys.stderr,
    )
    return 1


if __name__ == "__main__":
    sys.exit(main())
