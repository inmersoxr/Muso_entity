# StackChan original Host en Echo

Este adaptador usa el código de producción de [StackChan, firmware 2.1.0](https://github.com/stack-chan/stack-chan/tree/f9ae0b926377f8a68a08015152adc80b7ed3cb25), fijado a `f9ae0b926377f8a68a08015152adc80b7ed3cb25`. No instala un firmware ESP32, ni arranca dentro de un navegador. El proceso ARM embebe el motor XS de Moddable y pasa las decisiones de comportamiento al renderer C++ de Alive. TECHO5 conserva el framebuffer, el táctil, el reconocimiento y la voz.

`prepare.mjs` extrae del commit original el resolvedor de MODs, el ciclo de inicio y cierre, `mod-kit`, el ámbito de recursos y el comprobador de generación Host API 9. Solo quita los tipos de TypeScript y adapta rutas de importación. Las licencias se conservan en el paquete. El MOD de muestra se registra con el `defineMod` original y recibe eventos de tacto y fase de voz desde el adaptador local del Echo. El adaptador por ahora expone las operaciones que realmente implementa: expresiones de Alive y entrada táctil, más el evento local de fase de voz. No expone al MOD una cámara, micrófono, archivos, shell ni red.

El arranque de la aplicación completa de referencia (`firmware/host/app/main.ts`), Piu, el lanzador original y la instalación de archivos `.xsa` de terceros no se implementan por inferencia. Reusar el SDK XS y la API de ciclo de vida no convierte el Echo en un CoreS3 ni equivale a compatibilidad binaria con esos archivos. Esta etapa no completa el despertar «Entity» ni el enlace a OpenClaw, y no cambia el proyecto del Redmi.

## Preparación y pruebas

- Desarrollo: `node prepare.mjs /ruta/a/stack-chan /ruta/salida`; `node --test /ruta/salida/host.test.mjs`.
- Usar la fuente de Moddable SDK 10.5.0 con el parche local acotado a entrada/salida privada (documentación del parche en este directorio).
- Compilar puente: `GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o bridge bridge.go`.
- La activación requiere la versión de Muso sin botones ya comprobada. Copiar solo el runtime de confianza a un directorio de preparación, validar un ensayo ARM de tres mensajes y después activar. Si no se confirma el proceso activo y la cara visible, se recupera el ejecutable anterior. No se cambian particiones, arranque de TECHO5, puertos de red ni credenciales.

## Verificación en Echo Show 5

- En el sistema físico, XS ARMv7 imprimió `READY 9`, procesó reposo y devolvió `react` al emitir un toque de prueba. El puente encadenó esas órdenes al ejecutable real de Alive y produjo tres salidas de geometría válidas, incluida una de habla. Es una prueba sintética del evento y del renderizador, no una prueba con alguien tocando o hablando al Echo.
- Tras activar la integración, se observaron los procesos residentes XS y Alive y el framebuffer físico volvió a pintar la cara sin el botón Apps. Se confirmó el montaje de prueba de TECHO5, que aún no sobrevive al reinicio. La versión anterior del renderizador quedó guardada para reversión.
- Una muestra de cinco segundos en reposo: XS 34.592 KiB RSS y 1,2% de un núcleo; puente 2.092 KiB y 1,6%; proceso Alive reportado por Linux 4 KiB y 0,6%. La lectura RSS de Alive se incluye tal como la reportó Linux, no como estimación de todas sus páginas. El paquete del Host ocupó 2.092 KiB en disco, sin contar el puente ni Alive. No se cuantificó una tasa de cuadros física ni la latencia de la voz en esta iteración.
- Moddable fijado a `5ecb509b60e88d3313044f8f2c725e4d14c06b88`; `xst` es una herramienta GPL-3.0-o-posterior y la máquina virtual contiene runtime LGPL y componentes Apache. Se incluyen avisos, el parche y el procedimiento de compilación; GitHub no incluye binarios producidos localmente. Los módulos de StackChan conservan Apache-2.0.
