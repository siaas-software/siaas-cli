# Personal RC8 compatibility

CLI 0.2.5 is a proposed patch to [v0.2.4](https://github.com/siaas-software/siaas-cli/tree/v0.2.4). Neither this change nor the local checks authorize publication, installation from a PR or profile reuse.

Only the exact Personal version `1.1.0-rc.8` joins the isolated set. The CLI verifies the release identity, source ZIP, checksums, both x64 manifests and pinned Node 24.24.0 runtime metadata. Windows x64 supports read-only verification. A successful manifest check does not qualify the machine for installation.

New installation requires Ubuntu 22.04 x64 glibc, a working Chromium sandbox and the original account home. The directory `.siaas-personal-1.1.0-rc.8` must be absent. Preserve existing RC7.1, RC7.2 and RC7.2.1 installations separately. Never link, copy, migrate, upgrade or roll back profiles across releases. Do not set installation or data path overrides. If interrupted, preserve the entire directory for review. The CLI refuses retries and unversioned candidate removal even for partial roots.

For local verification use `TestRC71LocalPair` with `SIAAS_TEST_PERSONAL_DIR` pointing to one verified local inventory and `SIAAS_TEST_PERSONAL_SHA` set to its full Git commit. Repeat separately for each supported isolated release. The fixture checks the production audit path offline without launching Personal.
