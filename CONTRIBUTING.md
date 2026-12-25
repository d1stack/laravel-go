# Contributing

Thank you for helping improve Laravel Go! The best way to contribute is to open an [issue](https://github.com/laravel/go/issues). You may report a bug you've run into or suggest a change you'd like to see.

This repository holds the starter application that new Laravel for Go applications are created from. If you've found a bug in the framework itself, such as in routing, validation, or models, please open the issue on [laravel/go-framework](https://github.com/laravel/go-framework/issues) instead.

## How an issue becomes a change

This repository doesn't accept pull requests from outside contributors. Instead, every change starts as an issue:

1. You open an issue that describes a bug or a feature idea.
2. The issue is automatically labeled `bug` or `enhancement`. Once a bug is confirmed, it also gets a priority, from `p1` for the most urgent to `p3`.
3. When the Laravel team labels the issue `approved`, an agent picks it up and labels it `in progress`. The agent makes the change and opens a pull request that links back to your issue, so you can follow along there.

If we need more details before we can act on an issue, we'll ask in its comments.

## Reporting bugs

A good bug report lets someone else see the problem for themselves without guessing. Please include:

- The steps to reproduce the bug, starting from a new application, such as the page you visited or the command you ran.
- What you expected to happen.
- What happened instead, including the full error message, panic output, or a screenshot.
- The versions of `go.laravel.com` and Go you're using.

Before you open a new issue, search the existing issues to see whether someone has already reported the bug. If they have, you may add your details to that issue instead.

## Suggesting features

When you suggest a feature, start with the problem you're trying to solve. For example, rather than asking for a new page or package, describe what you expected a new application to include and why. If you have an idea of how the change could work, describe it or show the code you'd like to write.

## Branches and releases

The starter comes in two variants, each on its own branch:

- `0.x` is the default starter, with an Inertia, React, and Vite frontend. It's the source of truth: every change lands here first.
- `0.x-no-node` is a variant without Node.js. It has no Inertia, React, Vite, or npm, renders its pages with views in `resources/views`, and runs [air](https://github.com/air-verse/air) through a `tool` directive in `go.mod` (`go tool air`). The branch only receives merges from `0.x` plus its own commits that remove the frontend. Never merge it back into `0.x`.

Each release `vX.Y.Z` on `0.x` has a companion tag `vX.Y.Z-no-node` on `0.x-no-node`, which `laravel new --go` downloads when you choose an application without Node.js.

To release the companion tag, merge the release into the variant branch:

```shell
git checkout 0.x-no-node
git merge vX.Y.Z
```

While resolving conflicts:

- Keep the frontend deletions (`package.json`, `resources/js`, `vite.config.ts`, and so on).
- Port any change to the welcome or error pages into their views in `resources/views`.
- In `go.mod` and `go.sum`, take the requirements from `0.x`, keep the `tool github.com/air-verse/air` line, then run `go mod tidy`.

Then check the result, tag it, and push both:

```shell
go vet ./... && go test ./...
git tag vX.Y.Z-no-node
git push origin 0.x-no-node vX.Y.Z-no-node
```

The welcome page's artwork in `resources/views/components/go-artwork.html` is a static copy of the trace that `resources/js/welcome/artwork.tsx` draws. When that component changes, regenerate the SVG from its new geometry.

## Security vulnerabilities

If you discover a security vulnerability, please don't open an issue. Instead, follow [our security policy](https://github.com/laravel/go/security/policy) to report it privately.

## The no-Node.js variant

The `0.x-no-node` branch holds a variant of the starter without Node.js: no Inertia, React, Vite, or npm, with server-rendered views in `resources/views` instead. Each release `vX.Y.Z` of `0.x` has a companion tag `vX.Y.Z-no-node`, which the Laravel installer downloads when asked for an application without Node.js.

To release the companion tag, merge the release into the branch, keep the frontend deletions while resolving conflicts, and port any change to the welcome or error pages into their views:

```shell
git checkout 0.x-no-node
git merge vX.Y.Z
go vet ./... && go test ./...
git tag vX.Y.Z-no-node
git push origin 0.x-no-node vX.Y.Z-no-node
```

The welcome page's artwork in `resources/views/components/go-artwork.html` is a static copy of the trace that `resources/js/welcome/artwork.tsx` draws on `0.x`. If that component changes, regenerate the SVG from its new geometry.
