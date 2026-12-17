# Muso en el Echo: rama de integración nativa

Muso es el cuerpo físico de Entity. El Echo mantiene la cara y el comportamiento sin red. El reconocimiento y la voz siguen en Wyoming local; solo sale el texto de una intervención al proveedor configurado. Windows es un mecanismo de desarrollo/instalación, no un servicio de producción. No se reemplaza el firmware ni se necesita el Redmi.

## Compilar sin tocar el dispositivo

- TECHO5: fuente fijada a v1.6.79. `sh build.sh /ruta/techo5-v1.6.79 /ruta/salida` prueba la lectura de streaming y construye el daemon ARMv7. La preparación modifica una copia temporal, no el checkout original.
- Stackchan: ver `face/README.md`. El animador, la geometría y los estados vienen del código upstream. El renderizador usa la misma salida física y táctil de TECHO5.
- Puente: ver `conversation/README.md`. Comparación inicial: GLM-5.3 Free es el candidato gratuito que figura con ruta ZDR. Gemini 3.1 Flash Lite y GPT-5.4 Nano son alternativas de pago, no se activan automáticamente. El servicio StT local es el predeterminado; Whisper Turbo remoto queda como opción posterior si una prueba física demuestra que el local no basta y se autoriza enviar audio.
- Rangos, retrasos, disponibilidad y términos de uso de un proveedor varían. Referencias oficiales: https://openrouter.ai/api/v1/endpoints/zdr y https://openrouter.ai/docs.

## Cargar y probar en el Echo

1. Usar el acceso SSH ya administrado con validación de host. No copiar credenciales ni el contenido de la configuración a la rama. Colocar solo `face`, `muso-conversation` y un descriptor de estilo local en un directorio dedicado `/data/techo5-linux/muso-alive`. El daemon de prueba va en `/run`.
2. La opción de cara al arrancar se activa con el archivo marcador `show-on-boot` en ese directorio. El daemon de prueba se instala exclusivamente vía el montaje temporal documentado por TECHO5 en [building.md](https://github.com/HuskerMinion/techo5/blob/v1.6.79/docs/building.md): la copia original no se reemplaza. Retirar el montaje o reiniciar vuelve al daemon original. No tocar particiones, bootloader, SSH, micrófono de privacidad ni el desarrollo de OpenClaw.
3. Provisión de la clave mediante `Provision-OpenRouter.ps1`, entrada local enmascarada por el propietario, transferencia cifrada a un archivo 0600 del Echo. El puente escucha en `127.0.0.1:8791`. Arrancar con la lista de proveedores estricta y modelo gratuito, sin modo pago. El punto de acceso de voz nativa es `http://127.0.0.1:8791/v1`: no usa la web.
4. Una comprobación local de salud solo prueba que el puente responde. La aceptación exige conversación física en español, tacto, silencio, animación, fallo y recuperación de Wi-Fi, reinicio automático y dos turnos con la PC y el Redmi apagados. No marcar aceptación sin esos resultados.

El cliente nativo recibe tokens por SSE y solo presenta a la voz una respuesta que terminó correctamente. La síntesis comienza al completar el texto: no se anuncia audio por frases mientras aún llegan tokens. La boca responde a la actividad y espectro del audio que sale del altavoz; los visemas son aproximados, no alineación fonética exacta.

## Evidencia previa a la instalación

- Echo Show accesible por SSH, Alpine 3.24.2, kernel 4.9, usuarios ARMv7 de 32 bits. Aproximadamente 800 MB disponibles; framebuffer y táctil Goodix presentes. Se verificó salida TLS a OpenRouter desde el propio Echo consultando su catálogo público, sin transmitir voz ni usar una clave.
- Wyoming existente 10300: reconocimiento de un WAV español de prueba en 2.11 s; síntesis con 102,994 bytes PCM y primer bloque en 0.30 s. Esta prueba de archivos no equivale a una conversación con micrófono/altavoz físicos.
