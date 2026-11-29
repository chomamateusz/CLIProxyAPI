# Fleet series

- Keep `fleet` as an upstream `vX.Y.Z` release tag plus a linear series, one commit per feature. Never merge above the tag.
- Start each feature subject with one GitMoji, a space and a description of the feature. Write the body as behaviour bullets, then `Files:` grouped by package, then `Tests:`.
- Add a new feature as a new top commit. Change an existing feature with `fixup! <exact feature subject>` and fold it into that feature on the next carry.
- Rebase the series onto a new release; never merge it. Keep the previous head on the fork as `fleet-on-v<base>` before replacing `fleet`.
- Record retirements and renames in `scripts/fleet/retired-features.txt`. Run `scripts/fleet/verify-series.sh` before any push of `fleet`.
- Code comments: default zero. Never comment what code does; only a non-obvious WHY, justified `eslint-disable`/`TODO`. Final comment-by-comment diff pass on every change; propagate this rule verbatim into every worker prompt and check the returned diff. Keep upstream's own comments that arrive with upstream code.
