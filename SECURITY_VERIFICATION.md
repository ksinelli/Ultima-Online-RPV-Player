# Security verification for Offline RPV Player

## 1.0.4 for Windows x64

The installer is unsigned. SHA-256 for `Offline_RPV_Player_Setup_1.0.4.exe` is

```
32c36c4f21ac11c90d408c306df282f8ff2adfc8514c9ef5ecdf5269587c0d9f
```

The installer matched its build log and checksum list. All 306 payload files matched the embedded manifest. These checks establish file identity. They cannot establish that the software is safe.

Five of 67 antivirus engines flagged an earlier 1.0.4 test build, including Microsoft. Its behavior report also contained a certificate-store alert of undetermined origin. Those findings remain unresolved. That build had a different hash. No current antivirus verdict is reported for the installer above. Keep security protections enabled and investigate any warnings before running the file.

## Archived 1.0.3 results

**Status: published unsigned release; unresolved security findings.** The project owner elected to publish despite the remaining detections. This is not independent security clearance. Windows security behavior depends on the system's configuration.

### Exact file reviewed

- Published file: Offline_RPV_Player_Setup_1.0.3.exe (original tested filename: Offline_RPV_Player_Setup_1.0.3_ReinstallFix_TEST.exe; identical bytes)
- Size: 16,736,250 bytes
- SHA-256: `216fa9b7d36664fc9adfc6c7f0a9641e9ff3e1dbb7d0a60f42648e4314ef5054`
- [VirusTotal detection report](https://www.virustotal.com/gui/file/216fa9b7d36664fc9adfc6c7f0a9641e9ff3e1dbb7d0a60f42648e4314ef5054/detection)
- [VirusTotal behavior report](https://www.virustotal.com/gui/file/216fa9b7d36664fc9adfc6c7f0a9641e9ff3e1dbb7d0a60f42648e4314ef5054/behavior)

### Results as of December 3, 2026

| Assessment | Result |
| --- | --- |
| Defender, three targeted reviews with real-time protection enabled | No detections reported |
| VirusTotal antivirus scan | 3/69 vendors flagged the file |
| Flagging vendors | Google (Detected), Ikarus (Trojan.WinGo.Agent), Skyhigh (BehavesLike.Win32.ObfuscatedPoly.wc) |
| Zenbox sandbox | Non Malicious, score 3/100 |
| Jujubox | No malicious behavior reported in startup-only analysis |
| CAPE | Observed application installation and prerequisite preparation; some alerts remain unattributed |
| Targeted source review | No matches for selected direct certificate-store modification, injection or Defender-disable operations; not exhaustive |

The exact sample was matched by SHA-256. The owner's exported reports were reviewed. VirusTotal's underlying vendors and sandboxes are not four independent certifications. The 3/69 figure is not a probability of malware, and a sandbox score is not a safety guarantee.

The grouped behavior report includes two medium Sigma rule matches (executable creation and certificate-store activity) and MITRE mappings including process injection. Zenbox reports low confidence for its process-injection mapping. The grouped export does not identify the actual certificate or responsible process. The expected Python and .NET provisioning activity is visible; the remaining alerts and three antivirus labels have not been conclusively attributed. An earlier Microsoft Bearfoos detection remains unresolved and has not been matched to this exact file. No false-positive vendor determination has been received.

### What the project does

The installer checks for existing compatible Python and .NET runtimes, installs missing dependencies and creates a user-owned application directory. Vendor downloads are hash-pinned. The player is designed for offline playback using separately supplied game assets and recordings. The automated Windows acceptance tests completed with Defender real-time protection enabled; other security configurations may block the unsigned software.

### Review and disclosure

We welcome independent source review and reproducible findings. Please identify the exact file SHA-256, security product, detection name and relevant event details. Do not attach personal recordings, credentials or quarantined files to public issues. Further security evidence will be added as available, including unfavorable findings. The project is free and open source; paid signing is not a release prerequisite. Unsigned software may be blocked by Windows. The installer is publicly available; the owner reported that a repeat VirusTotal analysis still flagged the same three vendors. No vendor confirmation of false positives has been received.


### Focused certificate-store investigation — December 3, 2026

An isolated Windows GitHub Actions job verified the exact installer hash, confirmed Defender real-time protection, scanned it, installed and uninstalled it. Both processes returned exit code 0; Defender reported no detections.

The downloaded evidence artifact was independently verified against its published SHA-256. The CurrentUser and LocalMachine Root, CA, AuthRoot, TrustedPublisher, Disallowed and My certificate stores showed **zero certificate additions or removals** at the measured before-scan, before-install, after-install and final checkpoints.

The 282 recorded Windows CAPI2 events were attributed to pwsh.exe (252), MsMpEng.exe (13), python.exe (12) and lsass.exe (5). All four explicit CertificateStore events were Python read-only requests for ROOT or CA stores and returned invalid-parameter errors. This is evidence against unauthorized persistent certificate installation in this test, not a definitive explanation of CAPE's original alert. It cannot exclude transient activity or establish process-injection attribution.

No new executable was built. The three antivirus detections remain unexplained by vendor determinations. Additional vendor review is appropriate; code signing is not a substitute for security review.

Public [standalone source tests](https://github.com/ksinelli/Ultima-Online-RPV-Player/actions/runs/47158065141) passed all 15 tests, including four encoder quality modes. These are historical component tests, not a security certification of the complete desktop installer.

The developer's test records and public report links are supplied for independent review. GitHub's published asset digest matches the tested installer SHA-256 above. This verifies identity, not safety.
