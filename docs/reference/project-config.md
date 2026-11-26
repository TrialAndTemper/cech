# Project configuration

The project commits `.cech/config.toml` with the release pins and enabled plugins for its managed marketplaces ([ADR 19](../adr/0019-per-project-plugin-enablement.md)).
[`cech init`](cli.md#cech-init) creates one pin and an empty enable list.

```toml
[marketplaces.cech]
source = "https://github.com/TrialAndTemper/cech.git"
ref = "v0.1.0"
commit = "abcdef0123456789abcdef0123456789abcdef01"

[enable]
cech = []
```

| Key | Value |
| --- | --- |
| `marketplaces.<namespace>.source` | Git repository URL without credentials, a query or a fragment |
| `marketplaces.<namespace>.ref` | Catalogue release tag in the form `vX.Y.Z` or `vX.Y.Z-rc.N`, with no leading zeros and `N` starting at 1 |
| `marketplaces.<namespace>.commit` | The 40-character lowercase hexadecimal commit ID the tag pointed to when pinned |
| `enable.<namespace>` | Array of unique plugin names with the matching namespace prefix, empty when none is enabled |

Each marketplace table uses its unversioned [namespace](marketplace.md#names).
Each pin requires all three fields and a matching key under `enable`.
An `enable` key requires a matching pin.
The reader rejects unknown, misplaced, missing and invalid keys.

Supported Git sources use one of these forms.

- HTTPS, such as `https://example.com/acme/marketplace.git`.
- SSH with `ssh://`, `git+ssh://` or `ssh+git://`, such as `ssh://git@example.com/acme/marketplace.git`.
- SCP-style `[user@]host:path`, such as `git@example.com:acme/marketplace.git`.
  For a single-letter host, include a username or use an SSH URL.
- An absolute `file:///` URL with no host, such as `file:///path/to/marketplace.git`.

SSH sources may include a username.
Git uses the machine's configuration to reach the source.
The project also commits the rendered entries in `.claude/settings.json` and `.codex/config.toml`.
These files declare the marketplace under its versioned catalogue name and hold the enabled state of each of its plugins.
They also disable those plugins under the bare namespace so a copy from user settings does not load beside the pin.
