import importlib.util
import pathlib
import tempfile
import wave
import struct
import unittest

spec = importlib.util.spec_from_file_location("lecture_asr", pathlib.Path(__file__).resolve().parents[1] / "internal" / "lecture" / "transcribe.py")
asr = importlib.util.module_from_spec(spec)
spec.loader.exec_module(asr)

class TestPCM(unittest.TestCase):
    def test_normalize(self):
        with tempfile.TemporaryDirectory() as d:
            p = str(pathlib.Path(d) / "test.wav")
            with wave.open(p, "wb") as w:
                w.setparams((1,2,16000,0,"NONE","not compressed"))
                w.writeframes(struct.pack("<hhh", -32768, 0, 16384))
            self.assertEqual(asr.load_pcm(p).tolist(), [-1.0,0.0,0.5])
    def test_reject_stereo(self):
        with tempfile.TemporaryDirectory() as d:
            p = str(pathlib.Path(d) / "test.wav")
            with wave.open(p, "wb") as w:
                w.setparams((2,2,16000,0,"NONE","not compressed"))
                w.writeframes(b"\x00\x00"*2)
            with self.assertRaises(ValueError):
                asr.load_pcm(p)

if __name__ == "__main__":
    unittest.main()