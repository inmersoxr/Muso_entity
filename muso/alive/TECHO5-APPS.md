# Aplicaciones nativas y Muso

Muso toma únicamente el lugar de la vista de reposo. El sistema operativo y las aplicaciones siguen siendo TECHO5. Los vídeos, cámaras, ajustes, alarmas, llamadas y reproducción pueden ocupar la pantalla con sus propias interfaces; Muso vuelve cuando ceden el primer plano. Las funciones se piden por voz, sin un botón de Muso. Se conserva el cajón nativo de TECHO5 como parte del sistema.

| Capacidad | Ruta prevista/observada |
|---|---|
| Cámaras | Acceso al cajón nativo de Cámaras; no se aprovisionan cámaras ni se abre ninguna transmisión por una orden desde el modelo. |
| Alarmas y temporizadores | Pantalla nativa de Alarmas y comandos deterministas a los servicios de TECHO5. La pantalla de alarma conserva prioridad. |
| Radio | Cajón o emisoras nativas; transporte de audio y ajustes de volumen propios de TECHO5. |
| Spotify | El proceso Spotify Connect está activo en el Echo. Cuenta, reproducción real y búsquedas por voz no verificadas. TECHO5 admite Spotify Connect como receptor y búsqueda por voz cuando Music Assistant y su proveedor están configurados. |
| Vídeo / YouTube | Se conserva el reproductor nativo y la ruta soportada de TECHO5 Cast. Browser oficial está instalado y su proceso estaba activo; eso no demuestra que un vídeo o una sesión de YouTube funcione. No se promete Google Cast ni una API de YouTube en el Echo. |
| Browser y otros add-ons | El cajón nativo lista los complementos disponibles. Muso no introduce navegador obligatorio; el Browser instalado es una aplicación separada. |

Fuentes: [documentación TECHO5 v1.6.79, Multimedia y conexiones](https://github.com/HuskerMinion/techo5/blob/v1.6.79/docs/setup.md) · [TECHO5 Cast](https://github.com/HuskerMinion/techo5/blob/v1.6.79/docs/cast.md).

En el inventario físico se observaron Browser y el proceso Spotify Connect, sin abrir sesiones, cámaras ni contenido privado. Las rutas nuevas para «abre las aplicaciones», «abre las cámaras», «abre alarmas» y «abre el navegador» son solicitudes a la pantalla de TECHO5, no acciones inferidas por el LLM. Para vídeo y Spotify hay que comprobar una reproducción real usando los mecanismos existentes; no se sustituirán con un segundo reproductor.
