# Install cech

**Problem:** you need the `cech` command on your machine, a released version, without installing Go or mise.

**Solution:** pick a release of the CLI, download its archive for your system and its `SHA256SUMS`, and check the archive against it before you unpack it.
The check shows that the download is complete and matches the release's list; an optional check with the GitHub CLI also shows that the archive is a file of this repository's release.
The archive holds `cech`, its licence and the licences of the code built into it.
`cech version` then prints the version you picked.

## What to prepare

- A terminal: a POSIX shell such as bash or zsh on Linux and macOS, or PowerShell on Windows.
- `curl` on Linux and macOS, which most systems have.
- A system that `cech` runs on, as [CLI releases](../reference/cli-releases.md#files) says.
- Your system's architecture: `amd64` for Intel and AMD processors, `arm64` for ARM ones, such as Apple silicon.
  `uname -m` prints it on Linux and macOS (`x86_64` means `amd64`, and `aarch64` means `arm64`); on Windows, `$env:PROCESSOR_ARCHITECTURE` prints `AMD64` or `ARM64`.

## Pick a version

Open the [releases page](https://github.com/TrialAndTemper/cech/releases) and find the newest release titled `cech X.Y.Z` that is not marked *Pre-release*.
Its tag is `cli/vX.Y.Z`; you need the `X.Y.Z` part.
Releases with other titles are releases of the catalogue, not of the CLI.
If there is no CLI release yet, there is nothing to download; with Go, `go install github.com/TrialAndTemper/cech/cli/cmd/cech@latest` builds the newest commit of `main` instead.

## Download and check it

### Linux and macOS

Set the version, your system (`linux` or `darwin` for macOS) and your architecture, then download the archive and the checksums:

```sh
VERSION=0.1.0
OS=linux
ARCH=amd64
FILE="cech_${VERSION}_${OS}_${ARCH}.tar.gz"
BASE="https://github.com/TrialAndTemper/cech/releases/download/cli/v${VERSION}"
curl -fLO "${BASE}/${FILE}"
curl -fLO "${BASE}/SHA256SUMS"
```

In the same terminal, so that `FILE` is still set, check the archive against its line in `SHA256SUMS`, with `sha256sum` on Linux:

```sh
awk -v f="${FILE}" '$2 == f' SHA256SUMS | sha256sum -c
```

or `shasum` on macOS:

```sh
awk -v f="${FILE}" '$2 == f' SHA256SUMS | shasum -a 256 -c
```

Either prints the archive's name followed by `: OK`; if it does not, stop, and see [Read the result](#read-the-result).
With the [GitHub CLI](https://cli.github.com/) signed in, you can also check the archive against the release's signed attestation:

```sh
gh release verify-asset "cli/v${VERSION}" "${FILE}" -R TrialAndTemper/cech
```

Unpack `cech` into a folder on your `PATH`, such as `~/.local/bin`:

```sh
mkdir -p ~/.local/bin && tar -xzf "${FILE}" -C ~/.local/bin cech
```

Downloaded with `curl`, the file is not quarantined, so macOS runs it.

### Windows

In PowerShell, set the version and your architecture, then download the archive and the checksums:

```powershell
$Version = "0.1.0"
$Arch = "amd64"
$File = "cech_${Version}_windows_$Arch.zip"
$Base = "https://github.com/TrialAndTemper/cech/releases/download/cli/v$Version"
$ProgressPreference = "SilentlyContinue"
Invoke-WebRequest "$Base/$File" -OutFile $File -UseBasicParsing
Invoke-WebRequest "$Base/SHA256SUMS" -OutFile SHA256SUMS -UseBasicParsing
```

In the same terminal, so that `$File` is still set, check the archive against its line in `SHA256SUMS`:

```powershell
$Line = Select-String -Path SHA256SUMS -Pattern "  $([regex]::Escape($File))$"
if (-not $Line) { throw "SHA256SUMS has no line for $File" }
$Want = $Line.Line.Split(" ")[0]
$Got = (Get-FileHash $File -Algorithm SHA256).Hash.ToLower()
if ($Got -eq $Want) { "${File}: OK" } else { throw "${File}: checksum does not match" }
```

It prints the archive's name followed by `: OK`; if it throws instead, stop, and see [Read the result](#read-the-result).
With the [GitHub CLI](https://cli.github.com/) signed in, you can also check the archive against the release's signed attestation:

```powershell
gh release verify-asset "cli/v$Version" $File -R TrialAndTemper/cech
```

Unpack it into a folder of its own and add that folder to your `PATH`, unless it is there from an earlier install.
The commands edit your user `PATH` in the registry without expanding its entries, so that entries such as `%USERPROFILE%\...` keep working, then set and clear `CECH_INSTALL` so that Windows reads the change:

```powershell
$Dir = "$env:LOCALAPPDATA\Programs\cech"
Expand-Archive $File -DestinationPath $Dir -Force
$Key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey("Environment", $true)
$Paths = @($Key.GetValue("Path", "", "DoNotExpandEnvironmentNames") -split ";" | Where-Object { $_ })
if ($Paths -notcontains $Dir) {
  $Key.SetValue("Path", (($Paths + $Dir) -join ";"), [Microsoft.Win32.RegistryValueKind]::ExpandString)
  [Environment]::SetEnvironmentVariable("CECH_INSTALL", "1", "User")
  [Environment]::SetEnvironmentVariable("CECH_INSTALL", $null, "User")
}
$Key.Close()
```

Open a new terminal, so it reads the new `PATH`.

## Read the result

Run:

```sh
cech version
```

- **It prints `cech X.Y.Z`:** the version you picked is installed.
- **The check says `FAILED`, or the PowerShell check throws:** the download is damaged or is not the released file.
  Delete it, download it again, and if it still fails, do not run it; report it as [SECURITY.md](../../SECURITY.md) says.
- **`gh release verify-asset` says `Verification succeeded!`:** the archive is a file of that release; if it says anything else, treat it as a failed check.
- **`curl` says `error: 404`, or PowerShell says `404 (Not Found)`:** no release has that file; check the version, system and architecture you set.
- **`sha256sum` or `shasum` says it found no properly formatted lines, or PowerShell says `SHA256SUMS has no line`:** the file name does not match a line in `SHA256SUMS`; check the version, system and architecture you set.
- **`cech: command not found`, or Windows does not know `cech`:** its folder is not on your `PATH`.
  On Linux and macOS, add `export PATH="$HOME/.local/bin:$PATH"` to your shell's start-up file, such as `~/.bashrc` or `~/.zshrc`, and open a new terminal.
- **macOS says `cech` cannot be opened:** the archive was downloaded with a browser, which quarantines it.
  Run `xattr -d com.apple.quarantine ~/.local/bin/cech`, or download it again with `curl`.

## After a change

To upgrade, repeat every step with the new version; the new `cech` replaces the old one.
To remove `cech`, delete it from the folder you unpacked it into.

If you pass `cech` on to others, pass on `LICENSE`, `NOTICE` and `licences/` from the archive with it.

With Go, `go install` also installs a release from source, as [Tags and versions](../reference/cli-releases.md#tags-and-versions) says.

## Details

- [CLI releases](../reference/cli-releases.md): the tags, the release's files and what each archive holds.
- [The `cech` CLI](../reference/cli.md): what `cech version` and the other commands print.
- [ADR 29](../adr/0029-releasing-the-cech-cli.md): why releases ship as archives with checksums.
