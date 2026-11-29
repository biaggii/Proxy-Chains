# Legacy Python Release

- Source baseline: `790a35b` (`feat: finish chain UI and rewrite handover`).
- Maintenance branch: `legacy/python`.
- Build workflow: `.github/workflows/legacy-python-release.yml`.
- Release trigger: push a tag matching `python-legacy-v*`.
- Windows output: portable PyInstaller onedir archive (`ChainPortGateway-Windows-x64.zip`).
- Linux output: portable PyInstaller onedir archive (`ChainPortGateway-Linux-x64.tar.gz`).
- sing-box, Xray and Mihomo binaries are intentionally not bundled. Users select an installed core in Settings.
- Linux CI excludes two tests that require platform-bundled core executables to exist in the checkout; this repository does not distribute those proprietary/runtime binaries. The remaining tests must pass.

This is a preserved compatibility release. Active development continues on the Go + Wails v3 `main` branch.
