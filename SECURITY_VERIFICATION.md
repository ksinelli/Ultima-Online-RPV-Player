# Security verification — Offline RPV Player 1.0.3

**Status: review in progress. No claim of universal malware clearance.** The Windows installer is not digitally signed. The exact tested installer has not yet been approved for public binary distribution. Windows security behavior depends on the system's configuration.

## Exact file reviewed

- File: Offline_RPV_Player_Setup_1.0.3_ReinstallFix_TEST.exe
- Size: 16,736,250 bytes
- SHA-256: `216fa9b7d36664fc9adfc6c7f0a9641e9ff3e1dbb7d0a60f42648e4314ef5054`
- [VirusTotal detection report](https://www.virustotal.com/gui/file/216fa9b7d36664fc9adfc6c7f0a9641e9ff3e1dbb7d0a60f42648e4314ef5054/detection)
- [VirusTotal behavior report](https://www.virustotal.com/gui/file/216fa9b7d36664fc9adfc6c7f0a9641e9ff3e1dbb7d0a60f42648e4314ef5054/behavior)

## Results as of December 3, 2026

| Assessment | Result |
| --- | --- |
| Defender, two targeted scans with real-time protection enabled | No detections reported |
| VirusTotal antivirus scan | 3/69 vendors flagged the file |
| Flagging vendors | Google (Detected), Ikarus (Trojan.WinGo.Agent), Skyhigh (BehavesLike.Win32.ObfuscatedPoly.wc) |
| Zenbox sandbox | Non Malicious, score 3/100 |
| Jujubox | No malicious behavior reported in startup-only analysis |
| CAPE | Observed application installation and prerequisite preparation; some alerts remain unattributed |
| Targeted source review | No matches for selected direct certificate-store modification, injection or Defender-disable operations; not exhaustive |

The exact sample was matched by SHA-256. The owner's exported reports were reviewed. VirusTotal's underlying vendors and sandboxes are not four independent certifications. The 3/69 figure is not a probability of malware, and a sandbox score is not a safety guarantee.

The grouped behavior report includes two medium Sigma rule matches (executable creation and certificate-store activity) and MITRE mappings including process injection. Zenbox reports low confidence for its process-injection mapping. The grouped export does not identify the actual certificate or responsible process. The expected Python and .NET provisioning activity is visible; the remaining alerts and three antivirus labels have not been conclusively attributed. An earlier Microsoft Bearfoos detection remains unresolved and has not been matched to this exact file. No false-positive vendor determination has been received.

## What the project does

The installer checks for existing compatible Python and .NET runtimes, installs missing dependencies and creates a user-owned application directory. Vendor downloads are hash-pinned. The player is designed for offline playback using separately supplied game assets and recordings. The automated Windows acceptance tests completed with Defender real-time protection enabled; other security configurations may block the unsigned software.

## Review and disclosure

We welcome independent source review and reproducible findings. Please identify the exact file SHA-256, security product, detection name and relevant event details. Do not attach personal recordings, credentials or quarantined files to public issues. Further security evidence will be added as available, including unfavorable findings. The project is free and open source; paid signing is not a release prerequisite. Unsigned software may be blocked by Windows. The installer remains withheld pending review.
