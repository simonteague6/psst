#!/bin/sh
# Only a draft release on the merged release PR's exact commit is publishable.
set -eu
if [ "$#" -ne 1 ] || ! printf '%s\n' "$1" | grep -Eq '^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'; then
  echo 'expected a vMAJOR.MINOR.PATCH release tag' >&2
  exit 2
fi
tag=$1
version=${tag#v}
sha=$(git rev-parse --verify "refs/tags/$tag^{commit}")
git merge-base --is-ancestor "$sha" refs/remotes/origin/main
[ "$(git show "$sha:.release-please-manifest.json" | jq -r '.["."]')" = "$version" ]
# A release version must have been introduced by this commit, not inherited by
# an unrelated later commit on main.
if git show "$sha^:.release-please-manifest.json" 2>/dev/null | jq -e --arg v "$version" '.["."] == $v' >/dev/null; then
  echo 'release version was already present in the parent commit' >&2
  exit 1
fi
[ "$(gh release view "$tag" --json isDraft --jq .isDraft)" = true ]
gh api "repos/$GITHUB_REPOSITORY/commits/$sha/pulls" | jq -e --arg sha "$sha" --arg title "chore(main): release $version" '
  any(.[]; .title == $title and .base.ref == "main" and .merged_at != null and .merge_commit_sha == $sha)
' >/dev/null
printf '%s\n' "$sha"
