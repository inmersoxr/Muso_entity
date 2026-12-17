import array
import wave

with wave.open('work/speech-test.wav', 'rb') as source:
    rate = source.getframerate()
    samples = array.array('h', source.readframes(source.getnframes()))
converted = array.array('h', (samples[min(int(i * rate / 16000), len(samples) - 1)]
                             for i in range(int(len(samples) * 16000 / rate))))
with wave.open('work/stt-test.wav', 'wb') as target:
    target.setparams((1, 2, 16000, 0, 'NONE', 'not compressed'))
    target.writeframes(converted.tobytes())
