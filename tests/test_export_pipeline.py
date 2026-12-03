import json
import shutil
import subprocess
import tempfile
import unittest
from fractions import Fraction
from pathlib import Path
from replay.export_pipeline import Encoder, ExportSpec


class FrameClockTests(unittest.TestCase):
    def test_exact_timestamps(self):
        spec = ExportSpec(123, 1124, 32, 24, 30)
        self.assertEqual(spec.frame_count, 31)
        self.assertEqual(spec.timestamp(1), Fraction(469, 3))
        self.assertEqual(spec.packet_cutoff_ms(1), 156)
        self.assertLess(spec.timestamp(30), spec.end_ms)
        with self.assertRaises(IndexError):
            spec.timestamp(31)

    def test_monotone_preroll(self):
        spec = ExportSpec(100, 300, 32, 24, 60)
        steps = list(spec.simulation_steps())
        self.assertEqual(steps[0], (Fraction(0), None))
        self.assertTrue(all(a[0] < b[0] for a, b in zip(steps, steps[1:])))
        self.assertEqual([t for t, i in steps if i is not None],
                         [spec.timestamp(i) for i in range(spec.frame_count)])

    def test_invalid_options(self):
        for kwargs in ({'end_ms': 0}, {'fps': 29}, {'width': 4097}, {'quality': 'unknown'}, {'height': True}):
            with self.subTest(kwargs=kwargs), self.assertRaises(ValueError):
                ExportSpec(**({'start_ms': 0, 'end_ms': 100, 'width': 32, 'height': 24} | kwargs))


def encoder_available():
    if not shutil.which('ffmpeg') or not shutil.which('ffprobe'):
        return False
    result = subprocess.run(['ffmpeg', '-hide_banner', '-encoders'], capture_output=True, text=True, timeout=15)
    return result.returncode == 0 and 'libx264 ' in result.stdout


@unittest.skipUnless(encoder_available(), 'FFmpeg with libx264 and ffprobe required')
class EncoderTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)

    def encode(self, quality, output, overwrite=False):
        spec = ExportSpec(100, 300, 31, 23, 15, quality)
        with Encoder(spec, output, overwrite=overwrite) as encoder:
            for i in range(spec.frame_count):
                encoder.submit(i, bytes((i * 50, 120, 200, 255)) * (spec.width * spec.height))
            self.assertEqual(encoder.finish(), output)
        result = subprocess.check_output(['ffprobe', '-v', 'error', '-select_streams', 'v:0', '-show_streams', '-of', 'json', str(output)])
        return json.loads(result)['streams'][0]

    def test_quality_modes(self):
        for quality in ('standard', 'sharp', 'extra-sharp', 'full-color'):
            with self.subTest(quality=quality):
                stream = self.encode(quality, self.root / (quality + '.mp4'))
                self.assertEqual((stream['width'], stream['height']), (32, 24))
                self.assertEqual(stream['codec_name'], 'h264')
                self.assertEqual(stream['pix_fmt'], 'yuv444p' if quality == 'full-color' else 'yuv420p')
                self.assertEqual(int(stream['nb_frames']), 3)

    def test_no_clobber_and_explicit_overwrite(self):
        output = self.root / 'existing.mp4'
        output.write_bytes(b'original')
        with self.assertRaises(FileExistsError):
            Encoder(ExportSpec(0, 100, 32, 24), output)
        self.assertEqual(output.read_bytes(), b'original')
        self.encode('sharp', output, overwrite=True)
        self.assertNotEqual(output.read_bytes(), b'original')

    def test_incomplete_and_invalid_frames_cleanup(self):
        output = self.root / 'incomplete.mp4'
        spec = ExportSpec(0, 200, 32, 24, 15)
        with Encoder(spec, output) as encoder:
            with self.assertRaises(ValueError):
                encoder.submit(1, bytes(spec.frame_bytes))
            with self.assertRaises(ValueError):
                encoder.submit(0, b'bad')
            encoder.submit(0, bytes(spec.frame_bytes))
            with self.assertRaises(ValueError):
                encoder.finish()
        self.assertFalse(output.exists())
        self.assertEqual(list(self.root.glob('.rpv-export-*')), [])

    def test_destination_race_preserves_existing_file(self):
        output = self.root / 'race.mp4'
        spec = ExportSpec(0, 100, 32, 24, 15)
        with Encoder(spec, output) as encoder:
            for i in range(spec.frame_count):
                encoder.submit(i, bytes(spec.frame_bytes))
            output.write_bytes(b'new external file')
            with self.assertRaises(FileExistsError):
                encoder.finish()
        self.assertEqual(output.read_bytes(), b'new external file')
        self.assertEqual(list(self.root.glob('.rpv-export-*')), [])


if __name__ == '__main__':
    unittest.main()
