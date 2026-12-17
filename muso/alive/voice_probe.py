import pathlib, socket, time, subprocess, sys, json, wave, os
p=pathlib.Path(sys.argv[1])
host=(p/'known_hosts').read_text().split()[0].split(',')[0]
port=25173
ssh=subprocess.Popen(['ssh','-NT','-o','BatchMode=yes','-o','StrictHostKeyChecking=yes','-o','ExitOnForwardFailure=yes','-o','ConnectTimeout=5','-o',f'UserKnownHostsFile={p/"known_hosts"}','-i',str(p/'muso_ed25519'),'-L',f'127.0.0.1:{port}:127.0.0.1:10300','root@'+host],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
def connect():
 return socket.create_connection(('127.0.0.1',port),timeout=3)
def event(w,t,data=None,p=b''):
 h={'type':t,'data':data or {},'payload_length':len(p)}
 w.write(json.dumps(h).encode()+b'\n'+p)
def get(r):
 line=r.readline(4096)
 if not line: raise RuntimeError('closed')
 h=json.loads(line); n=h.get('data_length',0)
 if n: h['data']={**(h.get('data') or {}),**json.loads(r.read(n))}
 return h,r.read(h.get('payload_length',0))
try:
 for i in range(24):
  try:
   s=connect();break
  except OSError: time.sleep(.25)
 else: raise RuntimeError('forward unavailable')
 with s:
  s.settimeout(8)
  w=s.makefile('wb'); r=s.makefile('rb')
  event(w,'describe');w.flush(); h,_=get(r)
  for label in ('asr','tts'):
   print(label, bool(h.get('data',{}).get(label)))
 voices=p/'stt-test.wav'
 with wave.open(str(voices),'rb') as wav:
  pcm=wav.readframes(min(wav.getnframes(),wav.getframerate()*8))
  rate=wav.getframerate(); width=wav.getsampwidth(); ch=wav.getnchannels()
 if (rate,width,ch)!=(16000,2,1): print('No STT: fixture metadata mismatch')
 else:
  with connect() as s:
   s.settimeout(35); w=s.makefile('wb');r=s.makefile('rb')
   fmt={'rate':rate,'width':width,'channels':ch}
   event(w,'transcribe',{'language':'es'});event(w,'audio-start',fmt)
   for i in range(0,len(pcm),3200): event(w,'audio-chunk',fmt,pcm[i:i+3200])
   event(w,'audio-stop');start=time.monotonic();w.flush()
   h,_=get(r)
   print('STT', h['type'], 'nonempty',bool(h.get('data',{}).get('text')), 'seconds',round(time.monotonic()-start,2))
 with connect() as s:
  s.settimeout(15);w=s.makefile('wb');r=s.makefile('rb')
  event(w,'synthesize',{'text':'Hola, estoy listo para conversar.'});start=time.monotonic();w.flush();n=0;first=None
  for _ in range(500):
   h,data=get(r)
   if h['type']=='audio-chunk':
    if first is None:first=round(time.monotonic()-start,2)
    n+=len(data)
   if h['type']=='audio-stop':break
  print('TTS PCM bytes',n,'first audio seconds',first,'complete seconds',round(time.monotonic()-start,2))
finally:
 ssh.terminate()
 try: ssh.wait(timeout=4)
 except subprocess.TimeoutExpired: ssh.kill()
