# Personal RC7.2.1 compatibility

CLI 0.2.4 extends 0.2.3 (7a5a9ccebdf2da85c6c023cecee5b68939a48cb5). Preserve all published binaries and tags. Publication and Latest selection require separate authorization.

The exact version 1.1.0-rc.7.2.1 is admitted alongside the existing RC syntax. Each of RC7.1, RC7.2 and RC7.2.1 has a separate root, owner and version-bound fresh-only marker. Partial roots also block unversioned candidate removal. Keep all previous profiles. No CLI update, retry or recovery.

Verify both manifests and the pinned runtime. Fresh installation is limited to Ubuntu 22.04 x64 glibc with working Chromium sandbox. Windows x64 verification is read-only. CLI does not manage Ollama or GPU selection.

Use TestRC71LocalPair with SIAAS_TEST_PERSONAL_DIR set to a verified asset directory and SIAAS_TEST_PERSONAL_SHA set to the full matching Git commit. Repeat with RC7.2 for backward compatibility. See [Personal #97](https://github.com/siaas-software/siaas-personal/issues/97).
