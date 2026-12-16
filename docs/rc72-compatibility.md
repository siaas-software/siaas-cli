# Personal RC7.2 compatibility candidate

CLI v0.2.3 extends v0.2.2 (eea4970bb98a650ba0bce66335ed119ebde4b3bb). The published v0.2.2 remains the companion for Personal RC7.1. Do not use that binary for RC7.2. Distribution of v0.2.3 requires qualification and explicit maintainer approval. Keep the published v0.2.2 assets unchanged.

The candidate verifies the two source manifests and requires an exact version match for the fresh-only marker. Only fresh Ubuntu 22.04 x64 installation is eligible. Windows verification is read-only. The two versions have separate roots and owner records. The presence of either root, even a partial installation, blocks unversioned candidate removal. Preserve every partial root for manual review. There is no update, retry or recovery path.

Use the local pair test in internal/personal/rc71_pair_test.go with SIAAS_TEST_PERSONAL_DIR set to a verified dist-source directory and SIAAS_TEST_PERSONAL_SHA set to the matching full Git commit. It verifies distribution integrity without installing anything. Coordinated change in [Personal #91](https://github.com/siaas-software/siaas-personal/pull/91).
