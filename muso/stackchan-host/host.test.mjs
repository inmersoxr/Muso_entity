import {test} from 'node:test'
import assert from 'node:assert/strict'
import {createEchoHost} from './host.mjs'
import {defineMod} from './mod-kit.mjs'
test('original Host dispatches touch through defineMod; never masks speaking',async()=>{
 const host=await createEchoHost()
 assert.equal(host.handle('1 idle 0 neutral 1 0 16'),'1 react 0 neutral 1 0 16')
 assert.equal(host.handle('2 speak .5 oh 1 0 16'),'2 speak .5 oh 1 0 16')
 await host.close()
 assert.throws(()=>host.handle('3 idle 0 neutral 0 0 16'))
})
test('reject incompatible host generation and invalid frame',async()=>{
 const host=await createEchoHost({api:8})
 assert.equal(host.active,false)
 assert.equal(host.handle('1 idle 0 neutral 1 0 16'),'1 idle 0 neutral 1 0 16')
 assert.throws(()=>host.handle('0 idle 0 neutral 1 0 16'))
 await host.close()
})
test('upstream onClose drains resources before closing',async()=>{
 let drained=false
 const behavior=defineMod({setup(ctx){ctx.lifecycle.onClose(()=>{drained=true})}})
 const host=await createEchoHost({behavior})
 await host.close()
 assert.equal(drained,true)
})
