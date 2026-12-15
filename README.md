# Offline RPV Player

A free, open-source hobby project for preserving historical Ultima Online Razor Packet Videos (RPVs) through offline playback and MP4 export. Developed with AI assistance and extensive historical playback and Windows acceptance testing.

**[Download Offline RPV Player 1.0.4 for Windows x64](https://github.com/ksinelli/Ultima-Online-RPV-Player/releases/tag/v1.0.4)**

Choose `Offline_RPV_Player_Setup_1.0.4.exe` under Assets. The same release includes SHA-256 checksums, third-party notices and the matching source archive. The optional [collection of 131 historical recordings](https://github.com/ksinelli/Ultima-Online-RPV-Player/releases/tag/v1.0.3) remains on the 1.0.3 release.

The installer is unsigned. Please read the [security notes](SECURITY_VERIFICATION.md) before installing.

## Changes in 1.0.4

Open a recording before selecting your game assets, seek without replaying old book sounds or mount movement, and inspect equipment using in-game labels. This update also improves older recording compatibility and handles retained settings and renderer data during reinstallation.

## Video demonstration

[![Watch the Offline RPV Player demonstration on YouTube](https://img.youtube.com/vi/7FDTTNiMoiQ/hqdefault.jpg)](https://www.youtube.com/watch?v=7FDTTNiMoiQ)

[Watch the demonstration on YouTube](https://www.youtube.com/watch?v=7FDTTNiMoiQ) — a short walkthrough of the desktop interface and RPV playback features.

## Features of the tested application

- Offline playback using separately supplied compatible Ultima Online assets.
- Movable interface elements, minimap, pause and seeking.
- MP4 export with synchronized audio, selectable time ranges and four quality modes.
- Standard and Advanced Windows installation with automatic dependency provisioning and ownership-aware cleanup.
- Historical Defiance UOR playback as the primary fidelity target.

## Run standalone source tests

The [standalone recording-integrity and export components](docs/STANDALONE_TOOLS.md) can be inspected and tested separately from the desktop application. They include synthetic fixtures and do not require game assets or private recordings. See the [public Actions results](https://github.com/ksinelli/Ultima-Online-RPV-Player/actions) for test status. These historical v220 components do not reproduce the 1.0.4 installer.

## Review and security

Browse the [selected source and notices](source-preview/README.md), including the installer, runtime provisioning, cleanup, playback and export code. The preview is not a full buildable distribution.

For the matching 1.0.4 build materials, download `Offline_RPV_Player_1.0.4_Source.zip` from the release assets. The repository preview covers earlier work.

Original project contributions are licensed under GPL-3.0-only; third-party components retain their respective licenses. Original game client assets are not bundled. The historical recording collection is a separate optional release asset. This is an unofficial project, not affiliated with Ultima Online, Razor or ClassicUO. There is no charge for the project.

Feedback and independent review are welcome.
