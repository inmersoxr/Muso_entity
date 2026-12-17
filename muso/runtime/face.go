package main

const faceHTML = `<!doctype html><html lang="es"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Muso</title><style>html,body{margin:0;background:#071112;width:100%;height:100%;overflow:hidden}canvas{width:100%;height:100%;object-fit:contain;touch-action:none}</style><canvas width="960" height="480" aria-label="Rostro de Muso"></canvas><script>
const canvas=document.querySelector('canvas'),c=canvas.getContext('2d');
let state={expression:'awake',gaze_x:0,gaze_y:0},x=0,y=0,lastBlink=0,blinkUntil=0,nextBlink=2;
async function poll(){try{const r=await fetch('/api/state');if(r.ok)state=await r.json()}catch(e){}setTimeout(poll,200)}poll();
canvas.addEventListener('pointerdown',()=>fetch('/api/event',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({kind:'touch'})}));
function draw(ms){const t=ms/1000,sleep=state.expression==='sleep',rest=state.expression==='rest';x+=(state.gaze_x*32-x)*.06;y+=(state.gaze_y*26-y)*.06;if(t>nextBlink){blinkUntil=t+.16;nextBlink=t+2+Math.random()*5}let h=sleep?5:rest?24:84;if(t<blinkUntil)h=5;if(state.expression==='surprise')h=105;const bob=sleep?Math.sin(t)*3:Math.sin(t*1.4)*4;c.fillStyle='#071112';c.fillRect(0,0,960,480);c.fillStyle=state.expression==='speaking'?'#a7f4ca':'#80e2ca';for(const ex of [330,630]){c.beginPath();c.roundRect(ex-51+x,205-h/2+y+bob,102,h,Math.min(45,h/2));c.fill()}if(state.expression==='happy'||state.expression==='speaking'){c.beginPath();c.lineWidth=8;c.strokeStyle='#80e2ca';c.arc(480,270,24+Math.sin(t*12)*3,0,Math.PI);c.stroke()}requestAnimationFrame(draw)}requestAnimationFrame(draw);
</script></html>`
