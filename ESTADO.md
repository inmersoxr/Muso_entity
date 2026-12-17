# Estado de MUSO

El paso 1 sigue abierto. Windows enumera el Echo Show con VID:PID `18d1:4ee2`, BUSID observado `2-2` y estado `Shared`. ADB para Windows no presentó dispositivos. Los registros anteriores confirman Ubuntu 24.04 en WSL2 y un fallo de adjunto `Device in error state`. En esta sesión `wsl` devuelve `Wsl/E_ACCESSDENIED` y `usbipd attach` falla al acceder al administrador de servicios de Windows.

El instalador local de TECHO5 v1.6.79 acepta `--lineage-zip`, `--boot`, `--rootfs`, `--amazon-logo` y `--dry-run`. La prueba con los archivos locales se detuvo en la detección ADB. No se escribieron particiones. La versión de TWRP y el desbloqueo efectivo siguen pendientes de verificar.

## Archivos comprobados

El ZIP de LineageOS superó la prueba de lectura y declara `pre-device=cronos`. El tar del sistema raíz superó la prueba de lectura. Los SHA-256 siguientes corresponden a las copias locales. Falta cotejarlos con valores publicados por sus distribuidores.

| Archivo | SHA-256 local |
| --- | --- |
| `lineage-18.1-20260904-UNOFFICIAL-cronos.zip` | `4c355998061a454792128d4b730932b47ed05a3d2a6d2628599218f44cc84678` |
| `rootfs-v1.6.79.tar.gz` | `de02ced9bfe2a01adde2a36d963ba8e2b2481ddd5cd06a6856e253af016af01b` |
| `techo5-boot-v1.6.79.img` | `795b56326fe11a266b0dc0cc888063f7c8af43dbb4aa5fbdaef3d792a545c531` |

## Reanudación

Comprueba la pantalla de TWRP y su versión. Si está en ADB Sideload, vuelve al menú principal. Reconecta el cable de datos a un puerto directo y vuelve a identificar el BUSID. Prueba el adjunto desde la sesión interactiva de Windows con Ubuntu abierto. Si se repite el fallo de adjunto, prueba Linux nativo para aislar USB/IP. El criterio para continuar es una sesión ADB estable en recovery con shell y confirmación de identidad.

La documentación de TECHO5 confirma LineageOS v0.4 del 4 de septiembre de 2026 para `cronos` y explica que un desbloqueo antiguo puede reportar `unlock_status: false`. Comprueba la versión efectiva antes de decidir si hace falta intervenir en el bootloader. [Instalación TECHO5 v1.6.79](https://github.com/HuskerMinion/techo5/blob/v1.6.79/docs/install.md)

El instalador cambia de ADB a Fastboot y después a consola serie USB. Comprueba cómo manejar los cambios de interfaz en el host elegido antes de iniciar la instalación. [Conexión USB en WSL2](https://learn.microsoft.com/en-us/windows/wsl/connect-usb)

## Instalación completada

La instalación oficial finalizó correctamente. TECHO5 v1.6.79 arrancó desde slot a y el instalador confirmó echod activo. El slot se confirma automáticamente tras cinco minutos saludables, todavía pendiente de comprobar. Wi-Fi aún pendiente. La clave SSH pública exclusiva de MUSO fue aprovisionada.


La conexión ADB en Windows funcionó al desactivar MTP en TWRP. USB/IP presentó errores recurrentes. El instalador se ejecutó directamente desde Windows. Tras formatear userdata, el reinicio pasó por bootloader y se recuperó con fastboot reboot recovery. El usuario autorizó modificaciones en TWRP y desactivó MTP otra vez cuando fue necesario. Se mantuvo el logo existente mediante --amazon-logo para evitar una modificación adicional del bootloader.

El siguiente paso es conectar Wi-Fi desde Settings → Connections → Wi-Fi en la pantalla del Show, comprobar la dirección IP y verificar acceso SSH con la clave de <clave-local>. Después registrar especificaciones, validar periféricos e inspeccionar interfaces de echod antes de implementar el runtime. Las etapas de Muso Runtime y posteriores siguen pendientes.

## Administración y periféricos

SSH verificado con la clave dedicada en <IP-DEL-ECHO>. Kernel aarch64 4.9.337-g8d928c5176cc, espacio de usuario Alpine armv7, 966 MB de RAM y aproximadamente 2.4 GB libres en el store. El usuario confirmó pruebas físicas de micrófono, sonido y táctil en el asistente inicial. Los logs muestran captura de micrófono, salida de altavoz, detección local de Alexa y ejecución de cancelación de eco. Esto verifica actividad de AEC, su calidad todavía requiere prueba simultánea de conversación.

El daemon anuncia el nombre de red muso, mientras hostname del sistema sigue siendo techo5. SSH está activo mediante Dropbear con autenticación por clave. La cámara expone las interfaces MediaTek /dev/kd_camera_hw y /dev/camera-isp, sin V4L2. No se ha validado todavía una captura física. La enumeración de estos nodos no cuenta como prueba de cámara.

La confirmación automática del slot sigue pendiente, última lectura trial 2. No reiniciar repetidamente antes de diagnosticar su criterio de salud. Busybox init y /data/techo5-linux/rc.local son el mecanismo de arranque, no OpenRC. La API upstream dispone de screen.face, voice y eventos de dispositivo. Inspeccionarla antes de implementar el runtime.

El usuario confirmó la cámara funcional. El slot a se confirmó automáticamente como good. Se agregó compatibilidad con Spotify al plan maestro PLAN.md. Spotify sigue pendiente de configurar y validar.
Cambio vigente a navegador residente. Puente OAuth detenido y retirado del script de arranque, código y credenciales conservados. Firefox ESR 153.8.0esr instalado en árbol separado con 183 paquetes, 541.3 MiB. Un postinstall de PulseAudio falló por ausencia inicial de passwd, pendiente de completar. Se crearon usuarios dentro del árbol y Firefox produjo captura de about:blank. La prueba ChatGPT no produjo captura y se cerró para diagnosticar. echod sigue activo. /data conserva aproximadamente 3.0 GB libres. Pendiente habilitación física de Web setup para instalar Browser oficial y probar panel1.
