# StackChan en el Echo: qué se porta y qué se adapta

| Origen | Reutilización en Muso | No confundir con |
|---|---|---|
| [Stack-chan original](https://github.com/stack-chan/stack-chan/tree/f9ae0b926377f8a68a08015152adc80b7ed3cb25), Apache-2.0 | Contrato Host/MOD: capacidades explícitas, callbacks y limpieza al descargar. Su simulador WASM es referencia para pruebas de comportamiento. | Los módulos Moddable de Host API 9 y el firmware ESP32 no son binarios ejecutables en TECHO5. |
| [StackChan comercial](https://github.com/m5stack/StackChan) | Referencia de interacción táctil, control remoto y catálogo de aplicaciones. | No depender del firmware de fábrica, su emparejamiento BLE, app o infraestructura comercial. |
| [Stackchan: Alive](https://github.com/RobVanProd/stackchan_alive/tree/a47c4919eb28502245ff1e551ab613678a97673b), Apache-2.0 | Reutilización real de Persona, IntentEngine, EmotionModel, IdleLife, BreathRhythm, GazeTracker, FaceAnimator, ProceduralFace y packs YAML. | No se copian los drivers ESP32, firmware, voz RVC ni el puente de PC. |
| [StackChan Agent](https://github.com/onehumanbeing/stackchan-agent) | Referencia para comandos estructurados, estado y eventos del cuerpo por separado. | No ejecutar su controlador de PC, ni dar control abierto de cámara, micrófono o ejecución de comandos. |
| [TECHO5 v1.6.79](https://github.com/HuskerMinion/techo5/tree/v1.6.79), MIT | Pantalla y tacto nativos, audio, estado de voz, transcripción local, privacidad y capacidades operativas existentes. | Sin instalar firmware ajeno ni habilitar red o micrófono por fuera de las protecciones del dispositivo. |

Un MOD nativo declara capacidades requeridas y opcionales y solicita solo esas capacidades. El Host no cargará ejecutables arbitrarios, ni anunciará funciones ausentes como servos o IMU. El registro de operaciones del Echo debe ser la misma fuente de verdad para el intérprete de voz local y un futuro adaptador de herramientas autenticadas de Entity.

## Lo comprobado en hardware

El daemon de prueba pintó la cara en el framebuffer físico; se leyeron tres cuadros distintos y TECHO5 registró `idle screen: muso`. El binario estático original-adaptado de Stackchan ejecutó reposo, escucha y apertura de boca en ARM. Esto aún no equivale a verificar mirada natural, tacto físico ni sincronía conversacional completa.

La ruta Wyoming 10300 alcanza un satélite que **envía transcripción al Redmi**; los primeros 2,11 s en esa ruta no son una medición local del Echo. La ruta 10301 sí confirmó STT y TTS en el Echo con archivos de prueba: 14,52 s hasta la transcripción y 0,11 s hasta el primer bloque de voz. El STT, no la síntesis ni el render facial, es el cuello de botella para comandos sin Redmi.

Daemon TECHO5 con pantalla: 62.356 KiB RSS y aproximadamente 53% de un núcleo durante una ventana posterior a la prueba de voz. El trabajador facial consumió menos del 1% de un núcleo durante esa ventana, medido por ticks de proceso. No representa el máximo ni el coste aislado sobre el daemon original. El puente de prueba mantuvo 3.060 KiB RSS; el paquete persistente preliminar de cara/puente ocupó 9,1 MiB y el montaje/pruebas del daemon usaron unos 80 MiB en `/run`. La pantalla de prueba se ejecuta localmente sin depender de la PC, pero el montaje actual no sobrevive un reinicio de fábrica ni un reinicio normal. No se observó aún el arranque persistente.

## Despertar

No se encontró un modelo local «Entity» ya instalado. TECHO5 tiene [entrenamiento e instalación oficiales de una palabra personalizada](https://github.com/HuskerMinion/techo5/blob/v1.6.79/docs/training-wake-word.md). Se conserva la activación actual hasta validar el modelo microWakeWord para la pronunciación elegida, aciertos a distancias reales y falsos positivos. No confundir un detector textual de la palabra con un modelo que despierta desde el micrófono.

## Segunda ronda

El perfil local para frases cortas reutiliza los mismos archivos de la voz y transcribe en otro puerto local, sin sustituir el servicio original. El mismo WAV se transcribió en 2,56 s vía Wyoming (antes 14,52 s). Esto es una muestra, no una medición de conversación ni una garantía de exactitud. En la prueba de contexto crudo, 128 empeoró marcadamente la salida y se descartó; el decodificador rápido se reserva para hasta cinco segundos, y el largo conserva sus parámetros.

La prueba de texto desde el Echo por el satélite existente no obtuvo respuesta HTTP después de 35 s. No se reinició ni reconfiguró el Redmi. El puerto del satélite abierto no implica que su conversación esté operativa.
