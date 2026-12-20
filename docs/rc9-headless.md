# Personal RC9 installed controller

Development contract for [issue #9](https://github.com/siaas-software/siaas-cli/issues/9) and [Personal #101](https://github.com/siaas-software/siaas-personal/pull/101). Proposed CLI 0.3.0 adds commands to 0.2.5. No release or upgrade is implied.

Use a separately installed Personal 1.1.0-rc.9 x64 with an initialized profile. Enable the server and approve clients in Personal Settings. Stop the desktop owner before starting headless mode. The RC9 graphical controls and native acceptance remain pending.

```sh
siaas start personal --headless
siaas status personal --json
siaas restart personal
siaas stop personal
```

All support one optional `--json`. The schemaVersion 1 envelope adds `headless` with protocol 1, Personal version and state. A status query reports running, stopped or disabled. A second start fails. Restart requires the existing headless owner and replaces its listener in place. Stop is idempotent when already inactive. No command starts Electron or Ollama or changes grants. Exit 0 confirms the result, 1 indicates an output error, 2 invalid syntax, 3 an unsupported platform, 4 unverifiable installation and 5 a lifecycle refusal or failure. A busy desktop profile or failed authentication can return unavailable. Check status after interruption before retrying.

Only the original account's isolated `.siaas-personal-1.1.0-rc.9` is eligible. Linux x64 and Windows x64 retain the existing distribution boundaries. Windows uses the direct installer. CLI source installation still requires Ubuntu 22.04 x64. No path overrides, automatic migration or fallback to RC8. No macOS lifecycle support.

The controller checks path ownership, installation and profile receipts, the direct activation journal or Linux CLI owner, pinned Node 24.24.0 bytes and the packaged service digest before spawning a fixed helper with a minimal environment. Personal revalidates the profile and controls its own SQLite lease, authenticated loopback control channel and MCP listener. The CLI bounds responses and kills only a helper it started before handoff. It never trusts a recorded PID. Preserve suspect installations for inspection. Local integrity checks assume a trusted account and private installation ACLs. Native Windows ACL, reparse-point, process supervision and installer testing remain required.
