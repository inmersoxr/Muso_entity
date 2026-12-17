import { copyFileSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { execFileSync } from 'node:child_process'
import { stripTypeScriptTypes } from 'node:module'
import { resolve, dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const source = resolve(process.argv[2])
const out = resolve(process.argv[3])
const pin = 'f9ae0b926377f8a68a08015152adc80b7ed3cb25'
const here = dirname(fileURLToPath(import.meta.url))
if (execFileSync('git', ['-C', source, 'rev-parse', 'HEAD'], {encoding:'utf8'}).trim() !== pin) throw Error('Unexpected StackChan firmware revision')
mkdirSync(out, {recursive:true})
const files = {
 'app-behavior': 'app/app-behavior.ts', 'app-behavior-resolver':'app/app-behavior-resolver.ts',
 'app-launch':'app/app-launch.ts', 'mod-kit':'app/mod-kit.ts', 'context-scope':'app/context-scope.ts',
 'owned-resources':'app/owned-resources.ts', 'result':'modules/util/result.ts',
 'voice-scope':'modules/voice/scope.ts',
}
const specifiers = new Map(Object.keys(files).map(n=>[n,n]))
specifiers.set('stackchan-result','result')
specifiers.set('stackchan/voice/scope','voice-scope')
for (const [name,path] of Object.entries(files)) {
 // Obtain exact tracked source instead of using any uncommitted code.
 const text = execFileSync('git',['-C',source,'show',pin+':firmware/host/'+path],{encoding:'utf8'})
 const js = stripTypeScriptTypes(text,{mode:'strip'}).replace(/(from\s+)['"]([^'"]+)['"]/g, (all,p,s)=>{
   if (!specifiers.has(s)) throw Error('Unexpected runtime import '+s+' in '+name)
   return p+"'./"+specifiers.get(s)+".mjs'"
 })
 writeFileSync(join(out,name+'.mjs'),js)
}
writeFileSync(join(out,'mod-host-api.mjs'),execFileSync('git',['-C',source,'show',pin+':firmware/host/app/mod-host-api.js']))
writeFileSync(join(out,'LICENSE.stack-chan'),execFileSync('git',['-C',source,'show',pin+':LICENSE']))
for(const name of ['host.mjs','echo-mod.mjs','resident.mjs','host.test.mjs']) copyFileSync(join(here,name),join(out,name))
