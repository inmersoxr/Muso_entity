# Arquitectura vigente de MUSO

MUSO funciona como interfaz física de los servicios oficiales de ChatGPT, Dot y Codex, con navegador residente y activación local. Esta dirección sustituye el uso predeterminado de OAuth como proveedor conversacional. Conservar el puente OAuth como código histórico desactivado. El acceso cotidiano debe funcionar en el Echo y respetar los permisos y límites de cada servicio.

Firefox ESR está instalado y su arranque y renderizado aislado se han verificado. El árbol persistente vive en /data/techo5-linux/muso/browser. El sistema raíz sigue en solo lectura y echod permanece activo. La prueba de about:blank produjo una captura. La prueba de carga de ChatGPT todavía requiere diagnóstico y validación en pantalla. El motor gráfico del Echo es framebuffer, sin /dev/dri.

Se encontró techo5-browser en el catálogo upstream. Implementa panel1, Xorg sobre fbdev, táctil y salida de audio por socket del daemon. Su runtime aarch64 puede ejecutar Chromium sobre el kernel de este dispositivo, incluso con espacio de usuario ARMv7. Evaluar su reutilización para integrar Firefox y como alternativa compatible si Firefox falla. El permiso de captura del micrófono y la voz web siguen pendientes. El add-on upstream declara panel, pero todavía no mic.listen.

El siguiente paso requiere habilitar la página de configuración en el dispositivo y permitir el navegador para instalar Browser por el catálogo oficial. Después validar el renderizado real de los servicios, micrófono, reproducción, WebRTC y consumo. Solo después integrar Hey Muso y navegación local determinista entre servicios. La creación o autorización de cuentas exige intervención del usuario.

---
# MUSO — Master Engineering and Implementation Plan

## 1. META

Transformar un Amazon Echo Show 5 de segunda generación en Muso, un robot social autónomo inspirado en Stack-chan, utilizando Linux como sistema operativo y aprovechando todos los componentes físicos existentes.

Muso debe tener presencia, personalidad, memoria persistente, comportamiento autónomo, percepción audiovisual y capacidad de mantener conversaciones naturales mediante inteligencia artificial externa.

No será simplemente un asistente de voz ni una interfaz de chatbot.

El sistema deberá funcionar permanentemente como un organismo computacional con comportamiento propio, independientemente de su conexión con servicios de inteligencia artificial.

## 2. ESTADO ACTUAL DEL PROYECTO

### Hardware

- Amazon Echo Show 5 de segunda generación.
- Codename: `cronos`.
- Firmware original: build 8851.
- Procesador MediaTek MT8163.
- Pantalla táctil de 960 × 480.
- Cámara frontal.
- Micrófonos integrados.
- Altavoz integrado.
- Wi-Fi y Bluetooth.
- Botones físicos y controles de privacidad.

### Estado del dispositivo

- Bootloader reportado como desbloqueado.
- TWRP instalado.
- Dispositivo accesible físicamente.
- Instalación de Linux pendiente.

### Trabajo realizado anteriormente por Dot

- Preparación de TECHO5 v1.6.79.
- Descarga de LineageOS 18.1 v0.4 para cronos.
- Descarga y preparación de herramientas ADB y Fastboot.
- Preparación de archivos de instalación.
- Diagnóstico inicial de comunicación USB.
- Instalación de Ubuntu en la computadora Windows.

Los archivos existentes se encuentran presumiblemente en:

```text
%USERPROFILE%\Downloads\Muso-TECHO5
```

Inspeccionar y reutilizar estos recursos. No descargar nuevamente archivos que ya estén disponibles y sean válidos.

### Problema pendiente

Windows reconoce el Echo Show como una interfaz Android Composite ADB Interface, pero el servidor ADB no consigue listar el dispositivo.

El comando utilizado anteriormente fue:

```powershell
& "$HOME\Downloads\Muso-TECHO5\platform-tools\adb.exe" -P 5075 devices
```

Resultado:

```text
List of devices attached
```

Sin dispositivos conectados.

También existe un registro anterior con `unlock_status=false`, aunque posteriormente se consiguió acceder a TWRP.

Verificar el estado efectivo del dispositivo antes de escribir particiones.

No asumir que el problema está en el firmware. Diagnosticar primero la comunicación USB.

## 3. REFERENCIAS TÉCNICAS

TECHO5:

https://github.com/HuskerMinion/techo5

Documentación de instalación:

https://github.com/HuskerMinion/techo5/blob/main/docs/install.md

Documentación inicial:


Releases:

https://github.com/HuskerMinion/techo5/releases





Stack-chan:

https://github.com/stack-chan/stack-chan

USB sobre WSL2:

https://learn.microsoft.com/en-us/windows/wsl/connect-usb

Inspeccionar las versiones actuales, documentación, código fuente, incidencias y procedimientos de instalación.

Verificar todas las instrucciones contra la versión concreta del software utilizado.

## 4. ARQUITECTURA GENERAL

Muso estará compuesto por tres capas principales.

### Infraestructura física

- Echo Show 5.
- TECHO5.
- Alpine Linux.
- Controladores y servicios existentes.
- Gestión de periféricos.

### Inteligencia residente

- Muso Runtime.
- Sistema conductual.
- Personalidad.
- Memoria persistente.
- Percepción ambiental.
- Expresión visual.
- Gestión de estados.
- Respuestas locales básicas.

### Inteligencia ampliada

- Conversación natural.
- Razonamiento generativo.
- Comprensión multimodal.
- Acceso futuro a agentes y herramientas.
- Proveedores de inteligencia intercambiables.

No instalar OpenClaw, Entity, Node.js ni modelos de lenguaje locales como dependencias de esta primera implementación.

La integración futura con Entity y OpenClaw deberá ser posible sin reconstruir el sistema.

## PASO 1 — Preparar Ubuntu y resolver la comunicación USB

Ubuntu ya está instalado en la computadora.

Determinar si se trata de WSL2 o de una instalación nativa.

Desde Windows, comprobar:

```powershell
wsl --list --verbose
```

Si Ubuntu funciona mediante WSL2, verificar la disponibilidad de `usbipd-win`.

```powershell
usbipd list
```

Instalar y configurar `usbipd-win` si es necesario.

Identificar inequívocamente el dispositivo USB correspondiente al Echo Show.

Detener los servidores ADB de Windows que puedan interferir, incluyendo el servidor que utiliza el puerto 5075.

Compartir el dispositivo USB con Ubuntu utilizando su BUSID real:

```powershell
usbipd bind --busid BUSID
usbipd attach --wsl --busid BUSID
```

Utilizar permisos administrativos cuando corresponda.

Desde Ubuntu, instalar las dependencias necesarias:

```bash
sudo apt update
sudo apt install -y adb fastboot git python3 python3-pip python3-venv usbutils curl unzip
```

Comprobar la detección:

```bash
lsusb
adb kill-server
adb start-server
adb devices -l
```

Utilizar ADB nativo de Linux, no el ejecutable de Windows.

Inspeccionar las variables de entorno relacionadas con ADB y posibles configuraciones que redirijan la comunicación al servidor anterior.

Si ADB no detecta el dispositivo, diagnosticar sistemáticamente:

- Enumeración USB.
- Identificadores USB.
- Interfaces expuestas por TWRP.
- Permisos y reglas udev.
- Servicio adbd.
- Modo recovery.
- Modo sideload.
- Estado de MTP.
- Conflictos entre servidores ADB.
- Reconexiones durante cambios de modo.
- Cable y puerto USB.
- Compatibilidad de las versiones de ADB.

No repetir indefinidamente comandos que ya han fallado.

Aislar las causas mediante pruebas independientes.

No confundir el funcionamiento de MTP con el funcionamiento de ADB.

Si WSL2 no proporciona comunicación estable, evaluar alternativas en Windows y Linux nativo mediante Live USB.

No reinstalar TWRP ni repetir el desbloqueo como primera medida de diagnóstico.

**Resultado requerido:** comunicación ADB funcional y estable con el Echo Show desde la computadora.

## PASO 2 — Verificar TWRP y preparar la instalación

Una vez establecida la comunicación, comprobar:

- Identidad del dispositivo.
- Codename.
- Estado de recovery.
- Acceso mediante ADB shell.
- Estado efectivo del desbloqueo.
- Particiones disponibles.
- Capacidad de almacenamiento.
- Compatibilidad con el instalador de TECHO5.

Inspeccionar los archivos descargados anteriormente.

Verificar que las imágenes corresponden exclusivamente a cronos.

La versión de LineageOS identificada anteriormente es:

```text
lineage-18.1-20260904-UNOFFICIAL-cronos.zip
```

Corresponde a LineageOS 18.1 v0.4.

Confirmar que esta versión es efectivamente la requerida por la versión seleccionada de TECHO5.

Verificar la integridad de los archivos mediante los mecanismos disponibles.

Identificar y preservar los procedimientos de recuperación.

No modificar el bootloader ni las particiones fuera del procedimiento oficial de instalación.

**Resultado requerido:** dispositivo identificado, recovery funcional y archivos de instalación compatibles.

## PASO 3 — Instalar TECHO5 / Alpine Linux

Reutilizar el repositorio descargado anteriormente.

Si no está disponible:

```bash
git clone https://github.com/HuskerMinion/techo5
cd techo5
```

Inspeccionar el instalador y sus argumentos reales:

```bash
python3 tools/install-show.py --help
```

Si la versión disponible admite una comprobación no destructiva, ejecutarla:

```bash
python3 tools/install-show.py --dry-run
```

Utilizar el procedimiento de instalación desde TWRP documentado por TECHO5.

El comando identificado anteriormente es:

```bash
python3 tools/install-show.py \
  --lineage-zip /ruta/lineage-18.1-20260904-UNOFFICIAL-cronos.zip \
  --wifi "SSID"
```

Verificar y adaptar este comando a la versión real del instalador.

No asumir que los argumentos permanecen idénticos entre versiones.

LineageOS deberá utilizarse como fuente de los componentes y controladores requeridos por TECHO5, siguiendo el procedimiento oficial.

Evitar arrancar Android como paso intermedio si el instalador admite directamente la instalación desde TWRP.

Gestionar las reconexiones USB que puedan producirse durante el proceso, especialmente bajo WSL2.

Mantener el dispositivo conectado a su fuente de alimentación durante la instalación.

No interrumpir escrituras activas de particiones.

**Resultado requerido:** Echo Show arrancando directamente en Alpine Linux, sin dependencia operativa de Fire OS ni Alexa.

## PASO 4 — Configurar acceso y administración

Configurar:

- Wi-Fi.
- SSH mediante claves.
- Hostname: `muso`.
- Acceso desde la computadora de desarrollo.
- Identificación estable dentro de la red.
- Servicios de arranque automático.
- Logs persistentes.
- Sincronización horaria.
- Herramientas de diagnóstico.
- Recuperación ante desconexiones.

Registrar las especificaciones reales del sistema:

- Arquitectura del kernel.
- Arquitectura del espacio de usuario.
- Memoria RAM total y disponible.
- Almacenamiento.
- Procesador.
- Temperatura.
- Consumo de CPU.
- Servicios activos.

Conservar TWRP y los mecanismos de recuperación y actualización disponibles en TECHO5.

**Resultado requerido:** dispositivo Linux administrable remotamente sin necesidad de mantenerlo conectado mediante USB.

## PASO 5 — Validar todos los periféricos

Realizar pruebas reales e independientes de:

- Pantalla.
- Pantalla táctil.
- Cámara frontal.
- Micrófonos.
- Altavoz.
- Captura de audio.
- Reproducción de audio.
- Captura y reproducción simultánea.
- Cancelación de eco.
- Wi-Fi.
- Bluetooth.
- Botones físicos.
- Controles de privacidad.
- Reconocimiento local de palabra de activación.

Inspeccionar el servicio `echod` y sus interfaces.

Identificar qué funcionalidades proporciona directamente TECHO5 y cuáles requieren desarrollo adicional.

No desarrollar controladores nuevos cuando los existentes funcionen correctamente.

Registrar las pruebas y sus resultados.

No considerar un periférico funcional únicamente porque aparece enumerado por el sistema operativo.

**Resultado requerido:** plataforma audiovisual validada mediante pruebas sobre el dispositivo físico.

## PASO 6 — Crear Muso Runtime

Desarrollar un runtime ligero, preferentemente en Go, compatible con la arquitectura real del sistema instalado.

Inspeccionar previamente `echod` y determinar si Muso debe implementarse como:

- Extensión del servicio existente.
- Add-on.
- Servicio independiente.
- Adaptador de sus interfaces.

Evitar conflictos de acceso concurrente a pantalla, cámara, micrófonos y altavoces.

El runtime deberá contener los siguientes subsistemas:

### Behavior Engine

Gestiona el comportamiento autónomo y los estados internos.

### Expression Engine

Controla el rostro, las animaciones y las expresiones.

### Perception Engine

Procesa estímulos visuales, auditivos y ambientales.

### Memory Engine

Gestiona identidad, preferencias, eventos y memoria persistente.

### Voice Engine

Gestiona escucha, activación, captura y reproducción de audio.

### Intelligence Bridge

Conecta Muso con servicios externos de inteligencia.

### Device Manager

Gestiona recursos, periféricos, configuración y diagnóstico.

### Event Bus

Coordina la comunicación entre los subsistemas.

El runtime deberá ejecutarse automáticamente al arrancar Linux.

**Resultado requerido:** servicio residente de Muso funcionando permanentemente.

## PASO 7 — Sistema expresivo

Desarrollar un rostro animado fullscreen utilizando la resolución nativa del dispositivo.

La referencia conceptual es Stack-chan.

El rostro debe constituir la interfaz principal del robot.

No utilizar un dashboard convencional como pantalla principal.

Implementar animaciones procedurales para:

- Movimiento de ojos.
- Parpadeos.
- Mirada dirigida.
- Atención.
- Curiosidad.
- Escucha.
- Pensamiento.
- Conversación.
- Sorpresa.
- Alegría.
- Reposo.
- Sueño.
- Despertar.
- Reacciones ambientales.

Las animaciones deberán ser fluidas, ligeras y coherentes entre sí.

Evitar reproducir continuamente videos pregrabados como mecanismo principal de expresión.

Implementar transiciones procedurales entre estados.

Sincronizar las expresiones con eventos del sistema conductual y de voz.

Crear un simulador que permita desarrollar y probar el rostro desde la computadora sin depender constantemente del dispositivo físico.

**Resultado requerido:** Muso presenta una identidad visual expresiva y comportamiento gráfico continuo.

## PASO 8 — Comportamiento autónomo

Implementar un sistema conductual independiente de cualquier modelo de lenguaje.

Muso debe mantener estados internos computacionales relacionados con:

- Atención.
- Curiosidad.
- Sociabilidad.
- Actividad.
- Reposo.
- Nivel de estimulación.
- Presencia humana.
- Tiempo desde la última interacción.
- Rutinas.
- Disponibilidad de inteligencia externa.

Los estados deberán evolucionar mediante eventos, temporizadores y estímulos ambientales.

Implementar reacciones espontáneas y transiciones naturales.

Muso no debe permanecer estático esperando instrucciones.

Debe poder:

- Observar.
- Reaccionar.
- Mostrar atención.
- Entrar en reposo.
- Despertar.
- Buscar interacción mediante expresiones.
- Responder a estímulos.
- Mantener rutinas básicas.

Este sistema deberá funcionar permanentemente, incluso sin Internet.

Las variables conductuales representan estados computacionales, no emociones conscientes reales.

No utilizar un LLM como dependencia del Behavior Engine.

**Resultado requerido:** comportamiento autónomo permanente sin dependencia de inteligencia generativa.

## PASO 9 — Memoria persistente y personalidad

Implementar almacenamiento local ligero mediante SQLite o una alternativa compatible.

La memoria deberá almacenar:

- Identidad del dispositivo.
- Nombre.
- Personalidad.
- Preferencias.
- Rutinas.
- Configuración.
- Eventos relevantes.
- Interacciones recientes.
- Información aprendida.
- Estado conductual persistente.
- Historial básico de actividad.

La memoria deberá sobrevivir a reinicios, desconexiones y fallos del proveedor externo.

Implementar recuperación contextual básica mediante mecanismos deterministas.

No depender de embeddings ni modelos generativos para acceder a información sencilla.

Permitir que los servicios externos reciban contexto relevante cuando sea necesario.

No almacenar grabaciones continuas de audio o video por defecto.

Implementar mecanismos de consulta, modificación y eliminación de información almacenada.

**Resultado requerido:** Muso conserva identidad, personalidad e información entre sesiones.

## PASO 10 — Infraestructura conversacional

Reutilizar las capacidades de audio de TECHO5.

Inspeccionar primero las integraciones conversacionales que el proyecto ya proporciona.

Implementar o adaptar:

- Activación mediante el nombre Muso.
- Detección de actividad vocal.
- Captura de audio.
- Cancelación de eco.
- Streaming bidireccional.
- Reproducción de respuestas.
- Interrupciones naturales.
- Gestión de sesiones.
- Sincronización entre voz y expresiones.
- Recuperación ante errores de conexión.

El sistema deberá distinguir claramente entre:

- Reposo.
- Atención.
- Escucha.
- Procesamiento.
- Respuesta.
- Interrupción.
- Finalización de conversación.

No desarrollar desde cero funcionalidades ya resueltas por TECHO5.

La prioridad es obtener una conversación natural con la menor complejidad técnica posible.

**Resultado requerido:** infraestructura conversacional funcional y preparada para conectar inteligencia externa.

## PASO 11 — Intelligence Bridge

Implementar una interfaz independiente del proveedor de inteligencia.

La primera integración deberá utilizar la alternativa funcional más sencilla para conversar mediante inteligencia artificial de OpenAI.

Evaluar las capacidades existentes de TECHO5 antes de desarrollar adaptadores adicionales.

Alternativas:

### ChatGPT

Investigar mecanismos oficialmente soportados que permitan establecer una integración conversacional externa.

### Dot

Evaluar si existe una interfaz oficialmente accesible para interactuar con el agente persistente del usuario.

Dot ya fue utilizado como agente de desarrollo durante la preparación del dispositivo.

No convertir su disponibilidad como proveedor conversacional en una dependencia del proyecto.

### OpenAI Realtime API

Evaluar su integración directa para conversación bidireccional, procesamiento de audio y capacidades multimodales.

### Proveedores alternativos

Mantener la posibilidad de conectar otros servicios compatibles con la infraestructura existente.

Separar conceptualmente:

- Reconocimiento de voz.
- Inteligencia conversacional.
- Síntesis de voz.
- Procesamiento visual.
- Memoria local.
- Ejecución futura de herramientas.

No asumir que OAuth de Codex permite utilizar Realtime, acceder a conversaciones de ChatGPT o interactuar directamente con Dot.

No utilizar endpoints privados ni extraer cookies de sesión.

Solicitar autorización antes de habilitar servicios con costes adicionales.

Mantener las credenciales protegidas y fuera del repositorio.

Preparar interfaces para futuras integraciones con Entity y OpenClaw, pero no implementar esas plataformas todavía.

**Resultado requerido:** Muso mantiene conversaciones naturales mediante un proveedor externo funcional.

## PASO 12 — Percepción visual

Integrar la cámara con el sistema conductual.

Implementar, según los recursos reales disponibles:

- Detección de presencia.
- Detección de movimiento.
- Detección de rostros sin identificación biométrica.
- Seguimiento visual.
- Dirección de la mirada.
- Atención hacia estímulos.
- Captura de imágenes bajo demanda.
- Consultas visuales a modelos multimodales.

Priorizar procesamiento local ligero para eventos sencillos.

Utilizar inteligencia externa cuando sea necesario comprender escenas, objetos o situaciones más complejas.

Evitar la transmisión continua de imágenes a servicios externos.

Respetar los controles físicos de privacidad.

El sistema expresivo deberá reaccionar a los eventos producidos por la percepción visual.

**Resultado requerido:** Muso observa su entorno y adapta su comportamiento a estímulos visuales.

## PASO 13 — Funcionamiento offline

Desconectar Internet y comprobar que Muso mantiene:

- Identidad.
- Personalidad.
- Memoria.
- Rostro animado.
- Comportamiento autónomo.
- Reacciones ambientales.
- Rutinas.
- Estados internos.
- Reconocimiento local de activación, si está disponible.
- Respuestas básicas mediante recursos locales.

Cuando la inteligencia externa no esté disponible, Muso deberá comunicarlo mediante expresiones y respuestas predefinidas.

La ausencia de Internet no debe provocar que el dispositivo quede inutilizado, estático o bloqueado.

No instalar un modelo de lenguaje local como requisito.

La conversación generativa avanzada puede depender de Internet, de manera semejante a otros asistentes comerciales.

La autonomía conductual deberá permanecer siempre activa.

**Resultado requerido:** Muso continúa funcionando como robot social sin conexión a servicios externos.

## PASO 14 — Extensibilidad

Preparar una arquitectura que permita incorporar posteriormente:

- Entity Core.
- OpenClaw.
- Otros proveedores de inteligencia.
- Agentes especializados.
- Memoria distribuida.
- Herramientas externas.
- Comunicación con otros dispositivos.
- Nuevos sensores.
- Actuadores.
- Bases motorizadas.
- ESP32.
- Servomotores.
- Movimiento horizontal y vertical.

No implementar estos componentes como requisitos de la primera versión.

Separar el comportamiento de las interfaces físicas para permitir que Muso pueda utilizar otros cuerpos en el futuro.

**Resultado requerido:** arquitectura reutilizable y extensible sin dependencias innecesarias.

## PASO 15 — Estabilidad y entrega

Realizar pruebas prolongadas sobre el dispositivo físico.

Comprobar:

- Arranque automático.
- Reinicios.
- Recuperación de errores.
- Reconexión Wi-Fi.
- Reconexión con proveedores externos.
- Consumo de memoria.
- Consumo de CPU.
- Temperatura.
- Estabilidad gráfica.
- Estabilidad de audio.
- Cancelación de eco.
- Funcionamiento de cámara.
- Persistencia de memoria.
- Comportamiento offline.
- Recuperación ante fallos.
- Funcionamiento continuo.

Identificar fugas de memoria, procesos bloqueados y conflictos de acceso a periféricos.

Preparar scripts de compilación, instalación, actualización y recuperación.

Mantener las modificaciones propias separadas del firmware upstream siempre que sea técnicamente conveniente.

## 5. STACK TECNOLÓGICO

- Hardware: Amazon Echo Show 5, segunda generación.
- Recovery: TWRP.
- Firmware: TECHO5.
- Sistema operativo: Alpine Linux.
- Infraestructura de hardware: echod.
- Runtime: Go, preferentemente.
- Expresión: renderizado 2D ligero.
- Comportamiento: sistema de eventos y estados.
- Memoria: SQLite o almacenamiento ligero compatible.
- Audio: infraestructura existente de TECHO5.
- Percepción: controladores existentes y procesamiento ligero.
- Inteligencia: proveedores externos intercambiables.
- Administración: SSH.
- Servicios persistentes: OpenRC o mecanismo utilizado por TECHO5.
- Entorno de desarrollo: Windows y Ubuntu.
- Comunicación USB: ADB, Fastboot y usbipd cuando corresponda.
- Desarrollo y mantenimiento: Codex y Git.

Verificar la compatibilidad de cada componente antes de incorporarlo.

## 6. GESTIÓN DEL PROYECTO

Inspeccionar y reutilizar el workspace existente.

Mantener una estructura de proyecto organizada que separe:

- Firmware y dependencias upstream.
- Runtime.
- Comportamiento.
- Expresión.
- Percepción.
- Memoria.
- Voz.
- Integraciones de inteligencia.
- Simulador.
- Scripts de despliegue.
- Pruebas.
- Documentación.

Mantener documentos independientes para:

- Contexto general.
- Arquitectura.
- Estado actual.
- Decisiones técnicas.
- Instalación.
- Diagnóstico.
- Recuperación.
- Continuidad para otros agentes.

Crear un `AGENTS.md` que permita a futuros agentes comprender el proyecto y continuar el desarrollo sin tener que recuperar todas las conversaciones anteriores.

Registrar únicamente información relevante, decisiones vigentes y resultados comprobados.

## 7. AUTORIDAD DE EJECUCIÓN

Tienes autoridad para:

- Inspeccionar.
- Investigar.
- Descargar dependencias.
- Configurar el entorno.
- Diagnosticar.
- Implementar.
- Compilar.
- Desplegar.
- Ejecutar pruebas.
- Autocorregir.
- Documentar.

Trabajar autónomamente.

Ejecutar los pasos secuencialmente, verificando cada resultado antes de continuar.

No detenerte simplemente porque falle un comando.

Investigar las causas y ejecutar alternativas razonables.

No repetir indefinidamente procedimientos fallidos.

No solicitar confirmaciones innecesarias entre operaciones reversibles.

Solicitar intervención humana únicamente cuando sea necesaria:

- Una acción física sobre el dispositivo.
- Una credencial.
- Permisos administrativos que no puedan obtenerse.
- Autorización de costes.
- Una operación irreversible no cubierta por la instalación autorizada.

No repetir el desbloqueo del bootloader sin evidencia de que sea necesario.

No utilizar el formateo de particiones como mecanismo de diagnóstico.

No instalar componentes innecesarios.

No limitarte a generar documentación o instrucciones para el usuario.

Ejecutar la implementación real.

## 8. CRITERIO FINAL DE ÉXITO

Muso es un robot social funcional que:

- Arranca directamente en Linux.
- No depende de Alexa ni Fire OS.
- Utiliza los periféricos existentes del Echo Show.
- Tiene un rostro animado y expresivo.
- Posee identidad y personalidad persistentes.
- Mantiene memoria local.
- Percibe su entorno.
- Reacciona a estímulos.
- Presenta comportamiento autónomo.
- Mantiene conversaciones naturales mediante inteligencia artificial externa.
- Continúa funcionando conductualmente sin Internet.
- Puede administrarse remotamente.
- Es estable y recuperable.
- Está preparado para integrarse posteriormente con Entity y OpenClaw.

El resultado debe ser un robot funcional, no una demostración gráfica ni una colección de documentos.

## 9. ACCIÓN INMEDIATA

Comenzar por inspeccionar el estado actual de Ubuntu, los archivos preparados por Dot y la conexión USB del Echo Show.

Resolver la comunicación ADB con TWRP.

Una vez resuelto este bloqueo, proceder con la instalación de TECHO5 / Alpine Linux.

Continuar secuencialmente con el resto del plan hasta completar la implementación de Muso.
## 10. COMPATIBILIDAD CON SPOTIFY

Incorporar Spotify a la primera implementación de MUSO como fuente de música. Reutilizar la integración Spotify Connect de TECHO5 y verificar su comportamiento en v1.6.79 con la cuenta real del usuario antes de elegir componentes adicionales.

### Reproducción y control

- Presentar el dispositivo como Muso en Spotify Connect cuando el servicio esté habilitado.
- Validar descubrimiento desde la aplicación Spotify, selección del dispositivo, reproducción real de varias pistas, pausa, reanudación, cambio de pista y volumen.
- Integrar los controles que la interfaz real de TECHO5 y Spotify permita. Verificar por separado cualquier búsqueda o selección de música solicitada por voz y los permisos necesarios para implementarla.
- Recibir estado de reproducción y metadatos disponibles mediante las interfaces existentes, evitando que dos procesos intenten controlar el altavoz simultáneamente.

### Coordinación con MUSO

- Asociar el estado de reproducción con el sistema conductual y las expresiones del rostro, manteniendo su identidad visual durante la música cuando la integración gráfica lo permita.
- Coordinar activación por voz, cancelación de eco, conversación, interrupciones y recuperación del volumen o reproducción al terminar la interacción.
- Mantener controles físicos de volumen y privacidad funcionales.
- Manejar desconexiones de red, pérdida de sesión, fallos de reproducción y reinicios sin bloquear el comportamiento autónomo ni la memoria.
- Verificar que MUSO conserva su funcionamiento local cuando Spotify no está disponible.

### Cuenta, compatibilidad y validación

La documentación incluida con TECHO5 v1.6.79 indica Spotify Premium para Spotify Connect y advierte que algunas cuentas pueden recibir rechazos de claves de audio al usar librespot. Comprobar reproducción audible con la cuenta del usuario, además del descubrimiento y la conexión. Registrar el resultado real y cualquier restricción encontrada.

Si la integración incluida falla, investigar una alternativa oficialmente accesible y compatible. La documentación upstream menciona Music Assistant con Soloist y Sendspin como opción a evaluar. Su incorporación requiere revisar las dependencias y el alcance antes de añadirla a la implementación.

Solicitar al usuario el inicio de sesión cuando sea necesario. Proteger credenciales y tokens fuera del repositorio. Obtener autorización antes de contratar o habilitar servicios con costes adicionales.

### Criterio de aceptación

MUSO reproduce música de Spotify de forma verificable y estable mediante la integración seleccionada, responde a los controles disponibles y coordina música, voz y expresiones sin conflictos de audio. Las pruebas de estabilidad incluyen reinicio, reconexión Wi-Fi, pérdida de sesión y conversación durante la reproducción.
