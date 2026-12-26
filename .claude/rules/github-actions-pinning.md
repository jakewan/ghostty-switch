---
paths:
  - ".github/workflows/*.yml"
---

# GitHub Actions Pinning

Pin every `uses:` action to a full commit SHA, with the version as a trailing comment:

```yaml
- uses: <owner>/<repo>@<full commit SHA> # vX.Y.Z
```

This holds for GitHub's own actions and third-party ones alike: a tag can be repointed, a commit SHA cannot. Dependabot updates the SHA and the comment together.

To add or update one by hand, resolve the tag to its SHA:

```sh
gh api repos/<owner>/<repo>/commits/<tag> --jq '.sha'
```
