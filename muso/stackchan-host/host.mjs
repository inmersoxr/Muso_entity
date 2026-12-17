import { resolveAppBehaviors } from './app-behavior-resolver.mjs'
import { runContextCreatedBehaviors } from './app-behavior.mjs'
import { prepareAppLaunch } from './app-launch.mjs'
import { createContextLifecycle } from './context-scope.mjs'
import { STACKCHAN_HOST_API_VERSION, isModHostApiCompatible } from './mod-host-api.mjs'
import mod from './echo-mod.mjs'

const modes=new Set(['idle','attend','listen','think','speak','react','sleep','error'])
const visemes=new Set(['neutral','ah','oh','ee'])
const faceModes=['idle','error','error','react','sleep','think','attend','attend']
export async function createEchoHost({api=9,behavior=mod}={}) {
 let closed=false, input, frame, modeOverride
 const subscriptions=new Set()
 const voiceSubscriptions=new Set()
 const build=()=> {
   const {lifecycle,register}=createContextLifecycle()
   const subscribe = set => listener=>{
      if (lifecycle.closed || typeof listener!=='function') return ()=>{}
      const fn=e=>{if(!lifecycle.closed) listener(e)}
      set.add(fn)
      return register(()=>set.delete(fn))
   }
   return {
      lifecycle,
      input:{touch:{subscribe:subscribe(subscriptions)}},
      face:{
         setEmotion(value){ if(!lifecycle.closed && Number.isInteger(value) && faceModes[value]) modeOverride=faceModes[value] },
      },
      // Echo extension: publishes only state, never microphone audio or transcripts.
      echo:{voicePhase:{subscribe:subscribe(voiceSubscriptions)}},
   }
 }
 const base={createScopedContext:build}
 const allowed=isModHostApiCompatible(STACKCHAN_HOST_API_VERSION,api)
 const behaviors=resolveAppBehaviors({has:k=>allowed&&k==='mod',importNow:()=>({default:behavior})},{})
 const launch=await prepareAppLaunch(behaviors,()=>base)
 if (launch.shouldCreateContext) await runContextCreatedBehaviors(behaviors,base,{config:{}})
 return {
  active:allowed&&launch.shouldCreateContext, api:STACKCHAN_HOST_API_VERSION,
  handle(line) {
   if(closed||typeof line!=='string'||line.length>128) throw Error('invalid frame')
   const v=line.trim().split(/\s+/), ms=Number(v[0]), rms=Number(v[2])
   if(v.length!==7||!Number.isSafeInteger(ms)||ms<0||(frame&&ms<frame.ms)||!modes.has(v[1])||!Number.isFinite(rms)||rms<0||rms>1||!visemes.has(v[3])||!/^[01]$/.test(v[4])||!/^[01]$/.test(v[5])||!/^([0-9]|1[0-9]|2[0-3])$/.test(v[6])) throw Error('invalid frame')
   if (v[1]!==input){ input=v[1]; for(const notify of voiceSubscriptions) notify({phase:input}) }
   if (v[4]==='1'){ for(const notify of subscriptions) notify({kind:'tap',at:ms}) }
   // Never mask listening, thinking or speaking with a MOD's idle expression.
   if(modeOverride&&v[1]==='idle') v[1]=modeOverride
   modeOverride=undefined
   frame={ms}
   return v.join(' ')
  },
  async close() {
    if(closed)return
    closed=true
    for(const b of behaviors) await b.onClose?.()
  }
 }
}
