"""Headless contract tests for the native Echo face geometry worker."""
import json
import subprocess
import sys
import unittest
worker=sys.argv.pop(1)
def frames(data):
    raw=subprocess.run([worker,"--seed","7"],input=data,text=True,capture_output=True,check=True,timeout=12)
    assert not raw.stderr, raw.stderr
    return [json.loads(row) for row in raw.stdout.splitlines()]
class FaceTests(unittest.TestCase):
    def test_idle_breath_blink_and_gaze(self):
        a=frames("".join(f"{t} idle 0 neutral 0 0 12\n" for t in range(1,15001,33)))
        self.assertTrue(all(row["left"]["cx"] < row["right"]["cx"] for row in a))
        self.assertGreater(max(row["breathY"] for row in a)-min(row["breathY"] for row in a),0.05)
        self.assertGreater(a[-1]["blinkCount"],0)
        self.assertGreater(a[-1]["saccadeCount"],0)
    def test_audio_and_touch(self):
        data="".join(f"{t} speak {0.75 if 1000<t<2300 else 0} ah 0 0 12\n" for t in range(1,3001,33))
        data+="3100 idle 0 neutral 1 0 12\n"
        a=frames(data)
        self.assertGreater(max(row["mouth"]["open"] for row in a[35:68]),0.2)
        self.assertGreater(max(row["mouth"]["open"] for row in a[35:68]),max(row["mouth"]["open"] for row in a[10:30])+0.07)
        self.assertEqual(a[-1]["mode"],6) # upstream CharacterMode::React
    def test_sleep_then_wake(self):
        data="".join(f"{t} idle 0 neutral 0 0 2\n" for t in range(1,800000,100))
        a=frames(data+"800000 listen 0 neutral 0 0 2\n")
        self.assertTrue(any(row["mode"]==7 for row in a))
        self.assertEqual(a[-1]["mode"],3) # wake phrase rouses from sleep
    def test_fails_closed_on_invalid_contract(self):
        a=frames("2 idle 0 neutral 0 0 12\n3 idle nan neutral 0 0\n1 idle 0 neutral 0 0\n4 nope 0 neutral 0 0\n5 idle 0 neutral 0 0 12\n")
        self.assertEqual(sum("error" in r for r in a),3)
        self.assertNotIn("error",a[-1])
if __name__=="__main__": unittest.main()
