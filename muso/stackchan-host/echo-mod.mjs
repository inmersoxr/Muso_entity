import { defineMod } from './mod-kit.mjs'
// Built-in mode behavior runs through the real StackChan MOD lifecycle.
export default defineMod({
 setup(ctx) {
   ctx.input.touch.subscribe(event=>{if(event.kind==='tap')ctx.face.setEmotion(3)})
   ctx.echo.voicePhase.subscribe(event=>{if(event.phase==='sleep')ctx.face.setEmotion(4)})
 }
})
