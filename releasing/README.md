# Releasing

[release page]: /../../releases
[GitHub Actions]: /../../actions
[Google Cloud Build]: https://cloud.google.com/cloud-build
[semver]: https://semver.org
[Go modules]: https://github.com/golang/go/wiki/Modules
[multi-module repo]: https://github.com/go-modules-by-example/index/blob/master/009_submodules/README.md
[semver review]: #semver-review
[semver release]: #semver-review
[`cloudbuild_kustomize_image.yaml`]: cloudbuild_kustomize_image.yaml
[`release.yaml`]: ../.github/workflows/release.yaml
[`create-release.sh`]: create-release.sh
[kustomize repo release page]: https://github.com/kubernetes-sigs/kustomize/releases
[OpenAPI Readme]: ../kyaml/openapi/README.md
[the build status for container image]: https://console.cloud.google.com/cloud-build/builds?project=k8s-staging-kustomize
[build history of GitHub Actions job]: /../../actions

This document describes how to perform a [semver release]
of one of the several [Go modules] in this repository.

In this repo, releasing a module is accomplished by applying
a tag to the repo and pushing it upstream. A minor release
branch is also created as necessary to track patch releases.

A properly formatted tag (described below) contains the module name and version.

Pushing the tag upstream will trigger [GitHub Actions] to build a release and make it available on the [release page].
[GitHub Actions] reads its instructions from the [`release.yaml`] file in `.github/workflows` directory.

And, container image contains `kustomize` binary will build [Google Cloud Build] that instructions from [`cloudbuild_kustomize_image.yaml`] file triggered by tags contain `kustomize` and release versions.

We use `releasing/release-all.sh` to make the tagging and branch
creation process less error prone.

See this [multi-module repo] tagging discussion
for an explanation of the path-like portion of these tags.

#### semver review

Go's [semver]-compatible version tags take the form `v{major}.{minor}.{patch}`:

|     major     |       minor       |         patch          |
| :-----------: | :---------------: | :--------------------: |
|  API change   |   enhancements    |       bug fixes        |
| manual update | maybe auto-update | auto-update encouraged |

- If there are only bug fixes or refactors, increment `patch` from whatever it is now.
- If there are new features, increment `minor`.
- If there's an API change (either the Go API or the CLI behavior with respect to CLI arguments and flags), increment `major`.

## Release sequence

The dependencies determine the release order:

| module                             | depends on            |
| ---------------------------------- | --------------------- |
| `sigs.k8s.io/kustomize/kyaml`      | no local dependencies |
| `sigs.k8s.io/kustomize/cmd/config` | `kyaml`,              |
| `sigs.k8s.io/kustomize/api`        | `kyaml`               |
| `sigs.k8s.io/kustomize/kustomize`  | `cmd/config`, `api`   |

Thus, do `kyaml` first, then `cmd/config`, etc.

**⚠️ IMPORTANT:** The full release sequence should always be completed unless there is a really compelling reason not to AND the new release is fully backwards compatible with the latest released versions of our modules that depend on it (this is not detected by our CI, as we develop against the head versions of all modules). If we end up with a situation where the latest kyaml is not compatible with the latest api, for example, it causes end user confusion, particularly when automation attempts to upgrade kyaml for them.

## Prep work

### ⚠️ IMPORTANT: Check for [release-blocking issues](https://github.com/kubernetes-sigs/kustomize/issues?q=label%3Arelease-blocker+is%3Aopen)

We use the `release-blocker` tag to track issues that need to be solved before the next release. Typically, this would be a new regression introduced on the master branch and not present in the previous release. If any such issues exist, the release should be delayed.

It is also a good idea to scan any [untriaged issues](https://github.com/kubernetes-sigs/kustomize/issues?q=is%3Aissue+is%3Aopen+label%3Aneeds-triage) for potential blockers we haven't labelled yet before proceeding.

### Consider updating the built-in OpenAPI union

Kustomize embeds an OpenAPI union with one pinned source for every Kubernetes
minor in its covered range. When advancing the newest minor, append one
`v1.N.0` entry to `kyaml/openapi/kubernetesapi/builtin-versions.json`, then run
`make -C kyaml/openapi generate`. Do not remove older entries; removed API
versions must remain available to Kustomize users. The generator resolves and
peels a tag only for the new version, and downloads source documents as needed.
Existing sources remain locked by the Git commit and SHA-256 recorded in the
checked-in bundle, and raw Kubernetes OpenAPI documents are not committed to
this repository.

Do not update a source merely because a new patch release exists. A non-zero
patch is used only for a documented compatibility baseline or a confirmed
upstream correction to OpenAPI information consumed by Kustomize. Follow the
selection, download cache, provenance, generation, and offline verification
instructions in the [OpenAPI Readme].

Under the normal policy, the Kubernetes OpenAPI data changes once per
Kubernetes minor release, roughly three times per year. A confirmed OpenAPI
correction is the exceptional case. You can check the current builtin version
that kustomize is using with the following command.

```
kustomize openapi info
```

Generation and cache instructions can be found in the [OpenAPI Readme].

### Set up the release tools

#### Prepare your source directory

The release scripts expect Kustomize code to be cloned at a path ending in `sigs.k8s.io/kustomize`. Run all commands from that directory unless otherwise specified.

#### Authenticate to github using [gh](https://github.com/cli/cli) (version [1.8.1](https://github.com/cli/cli/releases/tag/v1.8.1) or higher).

```
gh auth login
```

## Release

The recommended release path is to automate the process from `Release kyaml` through `Return the repo to development mode` with [`release-all.sh`](./release-all.sh).

```bash
releasing/release-all.sh \
  --module-bump patch \
  --kustomize-bump patch
```

Without `--do-it`, the script runs in dry-run mode and prints the commands it would run. Add `--do-it` to create the release branch, push tags, push the final branch, and open the PR.

The automation releases from `upstream/master`; it requires an `upstream` remote and does not support selecting a different remote or base branch.

The script prints the target versions at the start. If a run fails after the
release branch has been pushed, fix the cause and re-run the same command with
`--resume` and those versions:

```bash
releasing/release-all.sh \
  --module-bump patch \
  --kustomize-bump patch \
  --module-version vX.Y.Z \
  --kustomize-version vX.Y.Z \
  --resume --do-it
```

Every step is safe to re-run: an existing tag is skipped only when it is on the
release branch, and pins, commits, pushes, and the final PR are no-ops when they
are already done. The script never deletes or replaces a tag.

There is no rollback. Once `make verify-kustomize-repo` has run against a pushed
tag, the Go module proxy has cached that version, so deleting and re-creating the
tag would break users with a checksum mismatch. If a pushed tag is wrong, stop and
plan a corrective release with the release owners instead of resuming.

The script does not decide the semver bumps for you, review changelogs, or undraft GitHub releases. Major releases are not supported by the script; use the manual flow below.

<details>
<summary>Manual release flow</summary>

The manual flow uses the same single release branch as `release-all.sh`. Each module is released by tagging the head of the release branch and pushing the tag. The PR is created only after the final `unpin + LATEST_RELEASE` step.

### Load helper functions

```
source releasing/helpers.sh
```

### Set release variables

```
versionModule=v0.10.20         # EDIT THIS! kyaml, cmd/config, and api release version
versionKustomize=v5.8.2        # EDIT THIS!
releaseBranch=release-$versionKustomize
```

### Release `kyaml`

#### Establish clean state

```
refreshMaster && testKustomizeRepo
```

Create the release branch from master:

```
git checkout -b "$releaseBranch" && git push upstream "$releaseBranch"
```

While you're waiting for the tests, review the commit log:

```
releasing/compile-changelog.sh kyaml HEAD
```

Based on the changes to be included in this release, decide whether a patch, minor or major version bump is needed: [semver review].

kyaml has no intra-repo deps, so if the tests pass, it can just be released.

#### Release it

```
git tag -a "kyaml/$versionModule" -m "Release kyaml/$versionModule on branch $releaseBranch" && git push upstream "kyaml/$versionModule"
```

See the process of the [build history of GitHub Actions job].

Undraft the release on the [kustomize repo release page]:

- Make sure the version number is what you expect.
- Remove references to commits that aren't relevant to end users of this module (e.g. test commits, refactors).
- Make sure each commit left in the release notes includes a PR reference.

### Release `cmd/config`

#### Pin to the most recent kyaml

```
go tool gorepomod pin kyaml "$versionModule" --doIt --local
```

Commit the pin update on the release branch:

```
git commit -am "Update kyaml to $versionModule"
git push upstream "$releaseBranch"
```

Run paranoia test again:

```
testKustomizeRepo
```

While you're waiting for the tests, review the commit log:

```
releasing/compile-changelog.sh cmd/config HEAD
```

Based on the changes to be included in this release, decide whether a patch, minor or major version bump is needed: [semver review].

#### Release it

```
git tag -a "cmd/config/$versionModule" -m "Release cmd/config/$versionModule on branch $releaseBranch" && git push upstream "cmd/config/$versionModule"
```

See the process of the [build history of GitHub Actions job].

Undraft the release on the [kustomize repo release page]:

- Make sure the version number is what you expect.
- Remove references to commits that aren't relevant to end users of this module (e.g. test commits, refactors).
- Make sure each commit left in the release notes includes a PR reference.

### Release `api`

This is the kustomize API, used by the kustomize CLI.

#### Pin to the new cmd/config

```
go tool gorepomod pin cmd/config "$versionModule" --doIt --local
```

Commit the pin update on the release branch:

```
git commit -am "Update cmd/config to $versionModule"
git push upstream "$releaseBranch"
```

Run paranoia test again:

```
testKustomizeRepo
```

While you're waiting for the tests, review the commit log:

```
releasing/compile-changelog.sh api HEAD
```

Based on the changes to be included in this release, decide whether a patch, minor or major version bump is needed: [semver review].

#### Release it

```
git tag -a "api/$versionModule" -m "Release api/$versionModule on branch $releaseBranch" && git push upstream "api/$versionModule"
```

See the process of the [build history of GitHub Actions job].

Undraft the release on the [kustomize repo release page]:

- Make sure the version number is what you expect.
- Remove references to commits that aren't relevant to end users of this module (e.g. test commits, refactors).
- Make sure each commit left in the release notes includes a PR reference.

### Release the kustomize CLI

#### For major releases: increment the module version

Update `module sigs.k8s.io/kustomize/kustomize/vX` in `kustomize/go.mod` to the version you're about to release, and then update all the `require` statements across the module to match.

Search for uses of the version number across the codebase and update them as needed.

Example: https://github.com/kubernetes-sigs/kustomize/pull/5021

#### Pin to the new API

```
go tool gorepomod pin api "$versionModule" --doIt --local
```

Commit the pin update on the release branch:

```
git commit -am "Update api to $versionModule"
git push upstream "$releaseBranch"
```

Run paranoia test again:

```
testKustomizeRepo
```

While you're waiting for the tests, review the commit log:

```
releasing/compile-changelog.sh kustomize HEAD
```

Based on the changes to be included in this release, decide whether a patch, minor or major version bump is needed: [semver review].

#### Release it

```
git tag -a "kustomize/$versionKustomize" -m "Release kustomize/$versionKustomize on branch $releaseBranch" && git push upstream "kustomize/$versionKustomize"
```

See the process of the [build history of GitHub Actions job].

And check the process of [the build status for container image].

Undraft the release on the [kustomize repo release page]:

- Make sure the version number is what you expect.
- Remove references to commits that aren't relevant to end users of the CLI (e.g. test commits, refactors, changes that only surface in Go).
- Make sure each commit left in the release notes includes a PR reference.

### Confirm the kustomize binary is correct

[installation instructions]: https://kubectl.docs.kubernetes.io/installation/kustomize/binaries/

- Follow the [installation instructions] to install your new release and make sure it reports the expected version number.

  If not, something is very wrong.

- Visit the [release page] and edit the release notes as desired.

### Return the repo to development mode

Go back into development mode, where all modules depend on in-repo code:

```
go tool gorepomod unpin api --doIt --local && go tool gorepomod unpin cmd/config --doIt --local && go tool gorepomod unpin kyaml --doIt --local
```

[Makefile]: https://github.com/kubernetes-sigs/kustomize/blob/master/Makefile

Edit the `prow-presubmit-target` in the [Makefile]
to test examples against your new release. For example:

```
sed -i "" "s/LATEST_RELEASE=.*/LATEST_RELEASE=v5.0.0/" Makefile
```

Create the final PR:

```
sed -i "" "s/LATEST_RELEASE=.*/LATEST_RELEASE=$versionKustomize/" Makefile
git commit -am "Back to development mode after $versionKustomize"
git push upstream "$releaseBranch"
gh pr create --base master --head "$releaseBranch" --title "Release $versionKustomize"
```

Review the resulting PR and get a collaborator to LGTM. Wait for CI to pass.

Once the PR merges, get back on master and do paranoia test:

```
refreshMaster && testKustomizeRepo
```

</details>

## Publish Official Docker Image

[k8s.io]: https://github.com/kubernetes/k8s.io
[k8s-staging-kustomize]: https://console.cloud.google.com/gcr/images/k8s-staging-kustomize?project=k8s-staging-kustomize

Fork and clone the [k8s.io] repo.

Checkout a new branch.

Edit file `registry.k8s.io/images/k8s-staging-kustomize/images.yaml`
to add the new kustomize version and the image sha256.

Image sha256 can be found in the image registry in the GCP project [k8s-staging-kustomize].

Commit and push your changes. Then create a PR to [k8s.io] to promote
the new image.

## Update kustomize-in-kubectl

[kubernetes/kubernetes]: https://github.com/kubernetes/kubernetes
[kustomize release]: https://github.com/kubernetes-sigs/kustomize/releases

To update the version of kustomize shipped with kubectl, first
fork and clone the [kubernetes/kubernetes] repo.

In the root of the [kubernetes/kubernetes] repo, run the following command:

```bash
./hack/update-kustomize.sh
```

When prompted, review the list of suggested module versions and make sure it matches the versions used in the latest [kustomize release]. If `kyaml`, `cmd/config` or `api` has been released more recently than `kustomize/v4`, **do not** use the more recent version.


If code used by the kustomize attachment points has changed, kubectl will fail to compile and you will need to update them. The code you'll need to change is likely in the `staging/src/k8s.io/cli-runtime/pkg/resource` and/or `staging/src/k8s.io/kubectl/pkg/cmd/kustomize` packages.


Here are some example PRs:

https://github.com/kubernetes/kubernetes/pull/103419

https://github.com/kubernetes/kubernetes/pull/106389

# Testing changes to the release pipeline

You can test the release script locally by running [`create-release.sh`].
See each of those files for more details on their usage.
