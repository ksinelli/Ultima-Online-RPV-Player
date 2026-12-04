# Version 1.0.3 release

The public repository currently contains a selected source preview, standalone tools, synthetic tests and a [security verification report](../SECURITY_VERIFICATION.md). The corresponding-source archive and installer are attached to the [published v1.0.3 release](https://github.com/ksinelli/Ultima-Online-RPV-Player/releases/tag/v1.0.3). The tested application is unchanged.

## Tested desktop application

- Offline Razor packet recording playback with resizable viewport, movable interface elements, pause, seeking and minimap.
- Synchronized MP4 audio, selectable recording ranges and four export-quality modes.
- Unified Standard/Advanced Windows x64 installer; automatic Python and .NET provisioning, hash-pinned dependencies, ownership-aware uninstallation and reinstallation.
- Defiance UOR historical playback compatibility is the primary fidelity target. Original game assets and recordings are supplied separately by users.

## Published assets

| File | SHA-256 |
| --- | --- |
| Offline_RPV_Player_1.0.3_Inno_Migration_Source.zip (45,936,438 bytes) | `7cb61754f6120245000f9cd9d6ea27e508060b2d56babff57e685e07f33570e0` |
| Offline_RPV_Player_Setup_1.0.3.exe (exact tested installer; 16,736,250 bytes) | `216fa9b7d36664fc9adfc6c7f0a9641e9ff3e1dbb7d0a60f42648e4314ef5054` |

The source ZIP contains 393 entries including its checksum manifest. Its extracted source verification passes all 296 prepared payload entries and four upstream archives. Original source and build recipes are retained, with updated build documentation and supplemental notices. Historical source includes a small number of in-game character aliases. Independent component builds succeeded but 10/12 output hashes differed from the exact accepted inputs; no claim of byte-for-byte reproducibility.

The source package retains unchanged embedded resources from the pinned ClassicUO and FNA upstream trees with their notices. All 20 original resource identities were matched to upstream. The pinned ClassicUO BSD-2-Clause license is the proposed redistribution basis; separate origins and licensing for eight font atlases were not independently established. The project owner elected to publish despite this unresolved resource-specific licensing question. No independent legal clearance is claimed.

## Current security review

The exact installer passed owner-reported functional acceptance and automated Windows lifecycle tests. Three targeted Defender reviews reported no detections. VirusTotal reported 3/69 detections, Zenbox classified it non-malicious (3/100), and a focused certificate-store investigation observed no changes at measured checkpoints. The original CAPE alerts are not fully attributable. No vendor has confirmed that the three detections are false positives.

The project owner elected to publish the executable despite the outstanding antivirus findings. GitHub's release asset digest matches the exact tested installer. Source availability is distinct from binary release approval. No paid code signing is planned; the application is unsigned.

See [Security verification](../SECURITY_VERIFICATION.md) for full limitations and direct analysis links.
