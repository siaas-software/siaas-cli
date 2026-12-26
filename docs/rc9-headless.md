# Personal RC9.1 installed controller

Use the verified CLI 0.3.0 executable with Personal 1.1.0-rc.9.1. Check its explicit path and version before using the commands below. Generic installers select Latest. Keep 0.2.5 separate. See [version selection](releases/v0.3.0.md). Use one desktop window at a time. New consent requires an interactive destination and remains unverified on installed systems.

Initialize the selected profile in its desktop first. MCP defaults to off. Settings alone controls the certificate, clients, grants and listener. Disable before editing the port, save while disabled, then enable and start separately. Close that desktop before taking headless ownership. Another slot can remain open.

The direct installer accepts `--instance secondary` on Linux or `-Instance secondary` on Windows. CLI provisioning remains primary only. Use each installation’s own launch-rc script. Omitted lifecycle selectors always target primary. No discovery, automatic fallback, path arguments or migration. The two slots isolate state under a trusted account. A process with that account’s authority can access both.

```sh
siaas start personal --headless
siaas status personal --json
siaas restart personal
siaas stop personal

siaas start personal --headless --instance secondary
siaas status personal --instance secondary --json
siaas restart personal --instance secondary
siaas stop personal --instance secondary
```

All support one optional `--json`. The schemaVersion 1 envelope adds `headless` with protocol 1, Personal version, selected instance and state. A status query reports running, stopped or disabled. A second start fails. Restart requires the existing headless owner and replaces its listener in place. Stop is idempotent when already inactive. No command starts Electron or Ollama or changes grants. Exit 0 confirms the result, 1 indicates an output error, 2 invalid syntax, 3 an unsupported platform, 4 unverifiable installation and 5 a lifecycle refusal or failure. A busy desktop profile or failed authentication can return unavailable. Check status after interruption before retrying.

Only the original account's isolated `.siaas-personal-1.1.0-rc.9.1` and its fixed `-secondary` sibling are eligible. Linux x64 and Windows x64 retain the existing distribution boundaries. Windows uses the direct installer. CLI source installation still requires Ubuntu 22.04 x64. No path overrides, automatic migration or fallback to earlier versions. No macOS lifecycle support.

The controller checks path ownership, installation and profile receipts, the direct activation journal or Linux CLI owner, pinned Node 24.24.0 bytes and the packaged service digest before spawning a fixed helper with a minimal environment. Personal revalidates the profile and controls its own SQLite lease, authenticated loopback control channel and MCP listener. The CLI bounds responses and kills only a helper it started before handoff. It never trusts a recorded PID. Preserve suspect installations for inspection. Local integrity checks assume a trusted account and private installation ACLs. Native Windows ACL, reparse-point, process supervision and installer testing remain required.
