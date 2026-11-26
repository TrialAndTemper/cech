# Run the term gate on Betterleaks

Implemented 2026-11-26; not maintained: the code and its tests are current.

Switch the term gate to the latest Betterleaks 1.x release and keep the existing scan targets and CECH rules.

## Acceptance criteria

1. Mise pins Betterleaks 1.10.1 with downloads and checksums for every CI platform.
   Test: `mise lock --check betterleaks` and a locked install on macOS ARM64.
2. The gate runs Betterleaks with the existing scan modes and without unpacking archives, as described in [the term check](../../../docs/reference/term-check.md).
   Test: `test/terms.bats` exercises the gate with the pinned scanner, including staged files, paths, history and the private tier.
   Test: by hand, check a run without the executable reports Betterleaks as missing and exits 2.
   A private term present only inside a staged gzip tar archive leaves the gate clean.
3. Both ignore-file names stop the gate at the root or in the index, and neither scanner allow marker suppresses findings.
   Test: `test/terms.bats` checks both names and both markers.
   By hand, an untracked root `.betterleaksignore` and a nested indexed `.gitleaksignore` also each stopped the gate with exit 2.
4. The default Betterleaks rules report no findings on the tracked tree, or each finding is resolved.
   Test: by hand, export the index into an empty directory with `git checkout-index` and scan it with `betterleaks dir` using the default rules.
   On 2026-11-26, Betterleaks 1.10.1 reported zero findings.
