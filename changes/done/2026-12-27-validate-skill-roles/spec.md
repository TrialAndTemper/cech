# Validate skill role metadata

Implemented 2026-12-27; not maintained: the code and its tests are current.

Plugin authors can declare the roles a skill fills and uses and check those declarations with `cech validate`.
See [issue #120](https://github.com/TrialAndTemper/cech/issues/120).

## Acceptance criteria

1. A CECH skill can declare roles from its marketplace, and an extension skill can declare its own roles and valid names outside its namespace.
   Test: `TestValidateCECHRoleMetadata` and `TestValidateExtensionRoleMetadata/both_keys`.
2. A skill can omit either or both keys.
   Test: `TestValidateExtensionRoleMetadata/fills_only`, `TestValidateExtensionRoleMetadata/uses_only` and `TestValidatePasses`.
3. If a CECH skill names a role its marketplace does not define, or an extension skill names an undefined role in its own namespace, validation fails with a skill finding.
   Test: `TestValidateCECHRoleMetadata`, `TestValidateExtensionRoleMetadata/undefined_local_role` and `TestValidateRoleMetadataWithoutDefinedRoles`.
4. If a declaration is empty, contains a malformed name or a reserved `cech-` name, or uses a YAML sequence, validation fails with a skill finding.
   Test: `TestValidateExtensionRoleMetadata` cases `empty_value`, `whitespace_only`, `comma-separated_names`, `reserved_prefix` and `YAML_sequence`.
5. If a role occurs more than once in one key or occurs in both keys, validation fails with a skill finding.
   Test: `TestValidateExtensionRoleMetadata` cases `duplicate_fill`, `duplicate_use` and `fills_and_uses_same_role`.
6. If the marketplace data fails to load, validation reports the source error and still checks the declaration without using the unavailable vocabulary.
   Test: `TestValidateRoleMetadataWithoutMarketplaceData`.
7. The [CLI reference](../../../docs/reference/cli.md#cech-validate) states the role rules, and the [plugin guide](../../../docs/guides/add-a-plugin.md#declare-roles) and [extension guide](../../../docs/guides/start-an-extension-marketplace.md#roles-and-term-lists) show how to declare roles.
   Test: by hand on 2026-12-27, matched the reference to the CLI tests, checked that the plugin guide's YAML matches the passing CECH fixture, and confirmed the extension guide describes the local vocabulary check.

## Out of scope

- Project role checks, role rendering and binding, and checking role names against the pinned CECH release.
