# Offline RPV Player

A free, open-source hobby project for preserving historical Ultima Online Razor Packet Videos (RPVs) through offline playback and MP4 export. Developed with AI assistance and extensive historical playback and Windows acceptance testing.

**Status: source-only community review preview.** The Windows application has been built and tested privately. The executable is not yet available for public download. This is a partial, non-buildable source preview, not the final corresponding-source distribution.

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

The [standalone recording-integrity and export components](docs/STANDALONE_TOOLS.md) can be inspected and tested separately from the desktop application. They include synthetic fixtures and do not require game assets or private recordings. See the [public Actions results](https://github.com/ksinelli/Ultima-Online-RPV-Player/actions) for test status. These historical v220 components do not reproduce the 1.0.3 installer.

## Review and security

Browse the [selected source and notices](source-preview/README.md), including the installer, runtime provisioning, cleanup, playback and export code. The preview is not a full buildable distribution.

See [Security verification](SECURITY_VERIFICATION.md) for the exact candidate hash, public VirusTotal reports, independent sandbox findings and limitations. The unsigned installer may encounter Windows reputation-based warnings or application-control blocks; antivirus detections are a separate matter. Three antivirus labels remain under investigation. No universal security certification is claimed.

Original project contributions are licensed under GPL-3.0-only; third-party components retain their respective licenses. No original game assets, private recordings, or executable download is included in this preview. This is an unofficial project, not affiliated with Ultima Online, Razor or ClassicUO. There is no charge for the project.

Feedback and independent review are welcome.
