import { createEchoHost } from './host.mjs'
const host = await createEchoHost()
print('READY '+host.api)
try {
 for (;;) {
   const line=readLine()
   if(line===null)break
   try { print(host.handle(line)) } catch (_) { print('INVALID') }
 }
} finally { await host.close() }
