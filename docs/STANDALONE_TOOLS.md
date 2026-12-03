# Standalone source components

These independently runnable historical v220 modules are published for inspection and testing. They are not the full 1.0.3 desktop player and are not claimed to reproduce its final installer.

- `python tools/rpv_integrity.py path/to/recording.rpv` checks a local Razor recording's container structure. It does not display chat or player names or modify the input. It does not establish that an RPV is safe to replay.
- `replay/export_pipeline.py` consumes raw frames, not RPV packets. It schedules frames with a rational clock and writes MP4 through a separately installed FFmpeg with libx264.
- `python -m unittest discover -s tests -v` runs synthetic test fixtures. FFmpeg/ffprobe are needed for the encoder integration tests; no actual UO recordings or assets are required.

The project's complete desktop renderer and installer remain under distribution review.
