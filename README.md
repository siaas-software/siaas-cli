# SIAAS CLI

## CLI 0.3.1 for Personal 1.1.0-rc.9.5

Only Ubuntu 22.04 x64 is in scope. After publication use siaas-cli_0.3.1_linux_amd64 from the exact v0.3.1 prerelease. Check the publisher and match its filename, size and SHA-256 against cli-release-v1.txt and SHA256SUMS. Keep the executable separate and invoke it by explicit path. Confirm `--version` reports 0.3.1 before using lifecycle commands. Both bootstrap scripts follow Latest even when downloaded from a specific tag. CLI 0.2.5 cannot control RC9.5.

Use synthetic data and a fresh profile. Only Ubuntu 22.04 x64 with sandbox supports CLI provisioning of the primary. Use the direct Ubuntu installer for a secondary. Windows is excluded from RC9.5 and stays on RC8. Use one window at a time. Installed peer consent remains unverified. See [0.3.1 notes](docs/releases/v0.3.1.md) and [controller instructions](docs/rc9-headless.md).

**Italiano.** Usa il binario 0.3.1 verificato per Linux amd64 e richiamalo con il percorso completo. Controlla la versione prima di procedere. Gli script generici seguono Latest. Solo Ubuntu 22.04 x64 con sandbox consente di installare la principale tramite CLI. Su Ubuntu usa l’installazione diretta per la secondaria. Windows resta su RC8. Usa dati di prova e una finestra alla volta. Il consenso tra installazioni resta da verificare.

The existing verification and installation contract also accepts RC9.1. Unversioned headless commands require exactly one eligible installation per selected slot. Preserve ambiguous roots and use separate accounts.

## Earlier RC8 instructions

**Personal RC8 · isolated testing from source.** CLI 0.2.5 admits [exactly 1.1.0-rc.8](docs/rc8-compatibility.md) and preserves RC7.1, RC7.2 and RC7.2.1. CLI 0.2.4 cannot select RC8. Keep the older release directories intact.

Personal supports fresh managed installations on Windows x64 (PowerShell) and Ubuntu 22.04 x64 glibc (Bash) with a working Chromium sandbox. The CLI installs Personal only on that Ubuntu target. On Windows it can verify manifests only. Manifest verification does not qualify the desktop host. Ubuntu 24.04, other Linux distributions, macOS, Arm64 and standalone Personal packages are excluded.

The installer must create `.siaas-personal-1.1.0-rc.8` under your home directory. Keep all earlier profiles separate. Do not copy, link, import or migrate them, override paths or update in place. If CLI setup stops, preserve the directory, registration, locks and logs for manual review. Do not retry through the CLI or use channel uninstall. Only the matching direct RC8 installer can resume its own verified attempt. Back up profiles and linked folders separately with all instances closed.

**Personal RC8 · prove isolate dai sorgenti.** La CLI 0.2.5 supporta [la versione esatta 1.1.0-rc.8](docs/rc8-compatibility.md) e mantiene il supporto per RC7.1, RC7.2 e RC7.2.1. La CLI 0.2.4 non può selezionare RC8. Conservare le directory delle versioni precedenti.

Personal consente nuove installazioni gestite su Windows x64 (PowerShell) e Ubuntu 22.04 x64 glibc (Bash) con sandbox Chromium funzionante. La CLI installa Personal solo su tale ambiente Ubuntu. Su Windows verifica soltanto i manifest. La verifica dei manifest non qualifica il desktop. Sono esclusi Ubuntu 24.04, le altre distribuzioni Linux, macOS, Arm64 e i pacchetti Personal autonomi.

La cartella `.siaas-personal-1.1.0-rc.8` deve essere assente nella home. Tenere separati i profili precedenti senza copiarli, collegarli, importarli o migrarli. Nessun percorso personalizzato o aggiornamento sul posto. Se la CLI si interrompe, conservare cartella, registrazione, blocchi e log per la verifica manuale. Evitare nuovi tentativi tramite CLI e la disinstallazione per canale. Solo l’installer diretto RC8 può riprendere il proprio tentativo verificato. A programmi chiusi, salvare separatamente profili e cartelle collegate.

### Unsigned 0.2.5 distribution

The CLI executables and installer scripts are unsigned. macOS builds are not notarized. SmartScreen, Gatekeeper or local policy may warn or block installation. Keep these protections enabled and stop on refusal. Verify the official source and the SHA-256 inventory. A matching checksum cannot establish publisher identity. Interactive warning behavior requires separate checks. Verify the native matrix for this revision separately from the integrated release and published assets.

For Personal RC7.1, RC7.2, RC7.2.1 and RC8, use only a fresh isolated test account with no sensitive data or proxy credentials. Keep logs private. Electron 44.12.2 embeds Node 24.23.0 and its December security coverage is unverified. Inherited proxy settings may expose credentials in errors (CVE-2026-144275). Defer installation if an authenticated proxy is required. These restrictions apply to the Personal preview.

A standalone, local command-line application for managing SIAAS products.

## License

Copyright (c) 2026 Davide Abbatiello. The [MIT License](LICENSE) covers the
original SIAAS CLI source, scripts, documentation and corresponding portions of
the binaries. Go and other third-party material retain their own licenses and
notices, including the [Go runtime notice](internal/cli/NOTICE.txt).

Builds from this revision include both texts in `siaas --help` and
`siaas help --json`. The two bootstrap scripts carry the MIT text as comments.
Keep the applicable notices with redistributed copies. The published v0.2.1 and v0.2.2
assets and their checksums remain unchanged.

## 1. Latest bootstrap and historical 0.2.5 examples

No administrator privileges or Node.js, npm, Electron, Docker, Ollama or Go installation is required to run the CLI.

These historical examples assume Latest is 0.2.5. For RC9.5 follow the version-specific binary instructions above.

### Windows (PowerShell)

PowerShell 5.1 or later. Download and inspect the script before installation or upgrade. Stop if your execution policy blocks it.

```powershell
Invoke-WebRequest -Uri "https://github.com/siaas-software/siaas-cli/releases/download/v0.2.5/install.ps1" -OutFile install-siaas-cli.ps1
```

Review the script and compare its SHA-256 against the release's SHA256SUMS. Then run under your existing execution policy:

```powershell
.\install-siaas-cli.ps1
siaas --version
```

Open a new terminal if necessary. While 0.2.5 is Latest, expect `siaas 0.2.5`. The bootstrap can upgrade the CLI and keeps a backup of the previous executable. It leaves Personal and its data alone.

### Linux and macOS (Bash)

```bash
curl -fsSL https://github.com/siaas-software/siaas-cli/releases/download/v0.2.5/install.sh -o install-siaas-cli.sh
```

Review the script and compare its SHA-256 against the release's SHA256SUMS. Then run:

```bash
bash install-siaas-cli.sh
export PATH="$HOME/.local/bin:$PATH"
siaas --version
```

See [official releases](https://github.com/siaas-software/siaas-cli/releases). The bootstrap selects the latest stable CLI release and verifies executable size and SHA-256. The versioned URL pins the script, not the installed CLI version. On Unix the PATH change above applies only to the current terminal; add it to your shell configuration for future sessions. The Windows bootstrap keeps the interactive PowerShell session open when evaluated with Invoke-Expression and adds the default verified CLI directory to user and current-process PATH. Artifacts are unsigned; respect OS security policies.

| OS | Architectures | Default executable |
| --- | --- | --- |
| Windows | x64, ARM64 | `%LOCALAPPDATA%\SIAAS CLI\bin\siaas.exe` |
| Linux | x64, ARM64 | `~/.local/bin/siaas` |
| macOS | Intel, Apple Silicon | `~/.local/bin/siaas` |

## 2. Usage

```text
siaas --help
siaas --version
siaas --version --json
```

Installing the CLI does not install SIAAS Personal. See the [current stable release](https://github.com/siaas-software/siaas-cli/releases/latest). Version 0.2.5 adds Personal RC8 verification on Windows x64 and Ubuntu 22.04 x64, with fresh installation only on the latter. Earlier releases retain their own lifecycle rules. Run the installed CLI's help to discover its capabilities.

## 3. Commands

| Command | Purpose | Availability |
| --- | --- | --- |
| `siaas`, `siaas help`, `siaas --help` | Show help | v0.1.0+ |
| `siaas --version` | Show version | v0.1.0+ |
| `siaas install personal --rc --check` | Verify release without installation | v0.2.0+ |
| `siaas update personal --rc --check` | Verify update candidate | v0.2.0+ |
| `siaas install personal --rc --yes` | Install Personal | v0.2.0+ (Linux x64) |
| `siaas update personal --rc --yes` | Update Personal | v0.2.0+ (Linux x64; RC4 → RC5 verified) |
| `siaas uninstall personal --rc --yes` | Uninstall Personal | v0.2.0+ (Linux x64) |

Use `--json` for machine-readable output.

### Published lifecycle details

The commands below span multiple releases. Update and channel removal examples do not apply to isolated Personal RC7.1, RC7.2, RC7.2.1 or RC8 installations. After both releases are verified, check the exact RC8 source with `siaas install personal --version 1.1.0-rc.8 --check --json`.

```text
siaas --help
siaas help
siaas --version
siaas --version --json
siaas --help --json
siaas install personal --check
siaas install personal --rc --check
siaas install personal --version 1.1.0-rc.4 --check --json
siaas install personal --rc --yes --json
siaas update personal --rc --check
siaas update personal --rc --yes --json
siaas uninstall personal --rc --yes --json
```

No arguments displays help. `--json` may precede or follow the command. Duplicate
`--json`, unknown options, ambiguous combinations and unsupported commands fail.
Arguments are never echoed in errors, avoiding accidental disclosure of tokens,
credential-bearing URLs and private paths. Read-only release checks contact
fixed public GitHub HTTPS endpoints and verify source archives in bounded memory.
They do not extract source, provision Node or write installations.
Mutating first-party commands require explicit `--yes`, verified compatible
immutable releases and safe CLI ownership; they execute the reviewed Personal
engine under ordinary user permissions. No arbitrary repository, token, publisher
or endpoint override is accepted.

| Exit | Meaning |
| --- | --- |
| 0 | Help/version, read-only verification or verified completed lifecycle operation |
| 1 | Output/internal failure |
| 2 | Invalid usage / unknown command or options |
| 3 | Unsupported lifecycle capability or reserved command |
| 4 | Release, network or integrity verification failed |
| 5 | Lifecycle operation or postcondition verification failed |

These codes describe completed invocations. OS signals or a closed output pipe
can terminate a process before it writes a result.

Human successes go to stdout and errors to stderr. JSON mode writes one JSON
object to stdout, including errors, with no human prose on stderr. Its stable
envelope has `schemaVersion: 1`, `ok`, `command`, `version`, and either `message`
or `error: {code, message}`. Help also includes the embedded Go runtime copyright
notice; `--version` remains short.

```json
{"schemaVersion":1,"ok":true,"command":"version","version":"0.2.5","message":"siaas 0.2.5"}
```

Mutating Personal commands verify the official first-party capability and
require `--yes` on supported Linux x64 targets. Unsupported legacy releases or
platforms return exit **3** (`unsupported_capability`); invalid options return
**2**. `--yes` never bypasses verification. `--purge` is explicitly rejected.
The [RC9.5 controller contract](docs/rc9-headless.md) describes the four local commands in the 0.3.1 series. They require a unique, verified RC9.5 or RC9.1 installation in the selected slot. Select a second installation with `--instance secondary`. Published CLI 0.2.5 does not provide these controls.

Other commands remain reserved or require additional options:

```text
siaas install personal
siaas install personal --version <version>
siaas update personal
siaas rollback personal
siaas uninstall personal
siaas start personal
siaas doctor personal
siaas list
```

The supported first-party Linux x64 installation/update/uninstall commands
do not imply availability of the reserved rollback/doctor actions.
The [product manifest/API contract](docs/product-manifest-contract.md) remains
reference architecture rather than a generic third-party execution adapter.

A successful `--check` reports verified source integrity and the selected
release's actual `personal.compatible` value. It performs no installation;
`runtimeProvisioned: false` on the audit does not establish that no previous
installation exists. `--dry-run` verifies release availability but currently
returns exit 3 because execution planning is not implemented. A completed
mutating action must additionally verify its local operation receipt, including
the private runtime's persisted checksum after installation. See
[JSON lifecycle reporting](docs/m2-json-reporting.md) for the tested reporting
contract and evidence. Public RC4 → RC5 update acceptance passed; other changed-data-code transitions require independent review. RC3 is not an eligible baseline.

## Personal lifecycle validation status

Linux x64 installation, repeat installation, RC4 → RC5 update, refusal of downgrade and repeated uninstall passed [v0.2.1 acceptance](https://github.com/siaas-software/siaas-cli/actions/runs/45403602878). Personal lifecycle mutations remain Linux x64 only; native GUI acceptance and lifecycle mutations on other platforms are not established. See [native lifecycle evidence](docs/m2-native-success.md) and [issue #2](https://github.com/siaas-software/siaas-cli/issues/2).

## Historical release verification — v0.2.1

- [Native acceptance](https://github.com/siaas-software/siaas-cli/actions/runs/45403602878): all seven jobs passed, including six native targets. Windows x64 and ARM64 passed PowerShell 5.1 and 7.6.10 session/PATH regressions and genuine standard-user acceptance.
- [Asset preparation](https://github.com/siaas-software/siaas-cli/actions/runs/45406881274) and [publication](https://github.com/siaas-software/siaas-cli/actions/runs/45407418952): 12 assets, SHA-256 and anonymous downloads verified; public Linux bootstrap passed. Stable Latest, published 24 November 2026, source commit `c1c5e3ec0d6bbfd86b06f388e1204d231866fdc5`.
- Maintainer acceptance, 24 November 2026: real Windows 11 / PowerShell 7.6.9 public upgrade from v0.2.0 to v0.2.1 using `irm | iex` completed, installer reported previous executable retained and user/process PATH configured, session remained open, and `siaas --version` returned `siaas 0.2.1`. The PATH had already been manually configured for v0.2.0; fresh PATH configuration and repeat-install behavior were separately tested in CI. No fresh real-PC install or post-restart persistence check is claimed here.
- Artifacts remain unsigned and GitHub release immutability is disabled; release tags are protected. OS security policies remain applicable.

## Develop and validate locally

Use the Go version in [.go-version](.go-version), currently **1.27.5**. There are
no third-party Go modules and no package installation step. Bash and standard
Unix utilities are needed for Unix installer tests. Windows installer tests use
Windows PowerShell 5.1 on Windows. The owner-authorized
[native acceptance workflow](docs/native-acceptance.md) uses only free standard
GitHub-hosted runners in this public repository, without artifact uploads or caching.

From the repository root on Unix:

```sh
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOTELEMETRY=off
go test -count=1 -timeout=8m ./...
go vet ./...
bash -n install.sh
go run ./tools/build
./dist/siaas-cli_0.3.1_linux_amd64 --version --json
```

The following Windows build is a source-only developer example outside the CLI 0.3.1 distribution.

```powershell
$env:GOTOOLCHAIN='local'
$env:GOPROXY='off'
$env:GOSUMDB='off'
$env:GOTELEMETRY='off'
go test -count=1 -timeout=8m ./...
go vet ./...
go run ./tools/build
.\dist\siaas-cli_0.3.1_windows_amd64.exe --version --json
```

Tests use temporary directories, a built CLI executable and local release fixtures.
Unix tests inject fake `uname`, `curl` and a rename barrier; they never contact
external services. They cover parsing/output/exits, standalone execution with an
empty PATH, artifact integrity, missing metadata/artifacts, unsupported platforms,
path safety, Unicode/spaces, repeat installs, backups, locking, SIGTERM/SIGKILL
interruption and secret redaction. Native Windows tests are selected only on
Windows; a Linux test pass does not include those tests. The Unix installer suite
now runs on both Linux and macOS. Windows checks require PowerShell 5.1 Desktop
and exercise exclusive file locks and running executable replacement.

## Standalone executable generation

```sh
go run ./tools/build -out dist
go run ./tools/build -targets linux/amd64,linux/arm64,darwin/amd64,darwin/arm64,windows/amd64,windows/arm64 -out dist/cross
```

The build tool pins the compiler, disables cgo, automatic toolchain downloads and
module network access, and uses `-trimpath -buildvcs=false -ldflags="-s -w
-buildid="`. The version comes from `internal/cli/cli.go`; change it intentionally
before preparing a new release. Each requested target yields a raw executable.
The build also writes `cli-release-v1.txt` with version/target/name/SHA-256/size
records and `SHA256SUMS` covering the binaries, `LICENSE`, `GO-LICENSE.txt` and
`README.md`.
There are no archives to unpack during bootstrap. Build only prepares local
artifacts; it does not sign, upload or publish them. `dist/` is ignored by Git.

To check repeatability, build the same target into two fresh output directories
and compare the binaries and metadata. The validation report records an actual
byte-for-byte comparison, binary size and SHA-256. Unsigned repeatability is not
the same as reproducibility after timestamped platform signing.

## Advanced bootstrap and offline installation

The [public-security review](docs/public-release-security-review.md) and [original installation instructions](docs/public-installation.md) describe the historical pre-publication review.

For an offline, locally built installation from this checkout:

```sh
go run ./tools/build
bash ./install.sh --from-dir "$PWD/dist" --install-dir "$HOME/.local/bin"
"$HOME/.local/bin/siaas" --version
```

On Windows, after building on Windows:

```powershell
go run ./tools/build
.\install.ps1 -FromDir (Join-Path $PWD 'dist')
& (Join-Path $env:LOCALAPPDATA 'SIAAS CLI\bin\siaas.exe') --version
```

Review scripts and run them under your existing execution policy; do not disable
PowerShell policy, TLS validation, Gatekeeper or antivirus. `--from-dir` /
`-FromDir` **explicitly trusts that local directory's metadata**. Checksums detect
corruption, not a malicious local publisher who can change both files. Only use
artifacts built or obtained from a source you trust.

For published releases following the
[CLI release contract](docs/cli-release-contract.md), a reviewed bootstrap script
can be run without `--from-dir` / `-FromDir`. It uses the fixed repository's latest
stable release metadata over HTTPS and derives an immutable versioned artifact
path. No application version argument or existing language runtime is required.
Both bootstraps validate every redirect before connecting: HTTPS on port 443,
at most five hops, and only `github.com`, `release-assets.githubusercontent.com`
or `objects.githubusercontent.com`. Userinfo, fragments, control characters,
backslashes and other hosts/ports are refused. Bash ignores ambient curl config.
Private release authentication is not implemented; the scripts fail clearly
instead of requesting or exposing tokens.

| Bootstrap option | Unix | Windows |
| --- | --- | --- |
| Help | `--help` | `-Help` |
| Installation directory | `--install-dir <absolute-path>` | `-InstallDir <absolute-local-drive-path>` |
| PATH configuration | Manual | `-AddToPath` / `-NoPath` |
| Explicit local fixture/release | `--from-dir <directory>` | `-FromDir <directory>` |
| Default destination | `~/.local/bin/siaas` | `%LOCALAPPDATA%\SIAAS CLI\bin\siaas.exe` |
| Environment override | `SIAAS_CLI_INSTALL_DIR` | `SIAAS_CLI_INSTALL_DIR` |

An explicit option overrides the environment. Windows default remote installs add the verified private CLI directory to user and process PATH without duplicating entries; `-NoPath` opts out. Custom directories and offline installs do not modify PATH unless explicitly opted in with `-AddToPath`. Unix does not edit PATH or shell profiles. Neither installer elevates privileges, downloads products, executes downloaded binaries, removes models or accesses application profiles. Unix requires
Bash, standard file utilities, `sha256sum` or `shasum`, and curl only for remote
downloads. Windows needs PowerShell 5.1+ and a local filesystem supporting the
required move/replace operations and NTFS alternate data streams for remote
Internet-origin marking. macOS remote installation additionally requires `xattr`.
Use a private directory under your own account;
shared-writable destinations and concurrent hostile local users are outside the
bootstrap threat model.

Remote installation marks new Windows executables with Internet Zone 3 and new
macOS executables with quarantine, failing safely if marking is unavailable.
Offline copies retain existing origin metadata. Identical-byte installs leave the
existing file and its metadata unchanged. SHA-256 covers file bytes, not ACLs or
origin metadata. These markers preserve OS assessment opportunities; they do not
provide publisher signing or promise that the OS will allow execution.

The installer locks its destination, verifies metadata, stages in that same
directory, checks size and SHA-256, and atomically replaces where supported.
Unix uses same-filesystem rename; Windows uses `File.Replace` with a backup when
a target exists, and refuses delete-then-move fallback. Identical bytes are a
no-op (Unix also ensures executable permissions). A replaced file is retained as
`siaas.backup.*` / `siaas.exe.backup.*`; there is no automatic backup pruning.
Symlink/reparse-point paths and targets, relative paths, traversal and volume
roots are refused. Spaces and Unicode are covered by native offline acceptance.

Installer exits: 0 installed/unchanged, 2 usage/unsupported OS or architecture,
4 locked, 6 filesystem/metadata/integrity failure, 7 missing artifact/download or
prerequisite failure. Unix handles INT/TERM as 130/143 and cleans its own stage.
Native PowerShell interruption codes remain OS/host dependent.

After an error, preserve the current executable and backups. If a force-killed
installer left `.siaas-cli-install.lock` or `.siaas-cli-stage.*`, first confirm that
no installer is active, inspect those exact entries in the selected CLI directory,
then remove only abandoned installer state and retry. Never recursively delete
the install directory or an application data directory. Disk durability through
power loss and recovery from hostile filesystem changes are not guaranteed.

## Historical platform evidence and boundaries (v0.1.0)

| Target | Build | Native CLI/bootstrap acceptance (v0.1.0) |
| --- | --- | --- |
| Linux x64 | Native PASS | PASS on Debian 13.6 and `ubuntu-24.04`; offline fixtures |
| Linux arm64 | Native PASS | PASS on `ubuntu-24.04-arm`; offline fixtures |
| macOS x64 / arm64 | Native PASS | PASS on `macos-15-intel` / `macos-15`; offline fixtures |
| Windows x64 / arm64 | Native PASS | PASS on `windows-2022` / `windows-11-arm`, PowerShell 5.1 Desktop; offline fixtures, exclusive locks and running-image replacement |

The [native acceptance report](docs/native-acceptance.md) links all six successful
jobs, exact tested commit, 378 passing test/subtest events and Windows PowerShell
versions. No real remote Release installation was tested in that historical acceptance. The historical follow-up [public-security review](docs/public-release-security-review.md)
records a historical six-platform PASS, 450 passing events including both genuine
standard-user Windows suites, and OS-policy probes.
Hosted administrator tests alone do not prove standard-user acceptance.
Downloaded-file SmartScreen/Gatekeeper behavior, signing/notarization decisions
and support for older OS versions remain outside this acceptance. No signing
credentials, artifact uploads or paid services were introduced in that historical acceptance.

See the [architecture decision](docs/adr/0001-standalone-runtime.md),
[validation report](docs/validation-m1.md), and [future product contract](docs/product-manifest-contract.md).

For a complete **local unsigned candidate** on a Linux development host with GNU
utilities and the pinned Go compiler, use a fresh output directory:

```sh
bash tools/prepare-release.sh dist/local-candidate
```

This assembles all six target binaries, `SHA256SUMS`, `cli-release-v1.txt`, both
bootstrap scripts, `RELEASE_NOTES.md`, `LICENSE`, `GO-LICENSE.txt` and `README.md`.
The 13 checksums cover every other file in the 14-file directory. The local
[0.3.1 build](docs/releases/v0.3.1.md) is unsigned. Verify each asset independently. Historical native acceptance applies only to the
tested revisions. The
[security review](docs/security-review.md) records fixes, trust assumptions and
remaining historical release gates. The current [public-security review](docs/public-release-security-review.md)
records the historical unsigned distribution decision. The v0.2.1 publication evidence above supersedes its pre-publication status. See the [post-publication smoke and incident procedure](docs/post-publication-smoke-test.md).

Historical review decision: **READY WITH EXPLICIT RISK ACCEPTANCE** for unsigned v0.1.0
distribution. Internet-marked unsigned
PowerShell scripts can be blocked, and macOS Gatekeeper assessment rejected the
candidates. Public downloads and interactive OS acceptance were unverified at the time of that review.
See the security review before authorizing any future release.
