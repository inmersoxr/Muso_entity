# Entity en Echo Show (Muso)

Prototipo local de Doctor Brown Labs para el Echo Show 5 de segunda generación. **Entity** es el nombre actual del asistente; el código existente aún utiliza **Muso** para el runtime y los nombres de archivos. El Echo es la interfaz física. Se prevé usar el Redmi como servidor. Entity Core no es un requisito del prototipo.

- **Runtime local**: comportamiento, rostro y estado persistente en el dispositivo.
- **Voz**: prototipo local separado del navegador.
- **Navegador**: acceso a los sitios oficiales de ChatGPT, Dot y Codex. No incluye sesiones iniciadas.
- **Puente anterior**: fuente experimental conservada en el directorio bridge; está desactivado en el dispositivo y no es necesario para usar el navegador.

## Continuar el trabajo

- PLAN.md y ESTADO.md contienen el plan y las notas técnicas históricas de Codex. El último registro del trabajo documenta TECHO5 instalado y el navegador oficial del add-on abriendo ChatGPT. La voz web y el inicio de sesión aún no están validados.
- muso/runtime, muso/speech y muso/bridge son módulos Go independientes. Para verificar cada uno, entra a su directorio y ejecuta go test ./... y go build ./...
- muso/scripts y tools contienen utilidades del prototipo. Revisar los requisitos de TECHO5 antes de ejecutarlas; no ejecutar los scripts operativos en el PC anfitrión.
- Los archivos de sistema y las dependencias deben obtenerse desde sus respectivas distribuciones oficiales. No se incluyen imágenes de firmware, claves, perfiles del navegador, binarios generados, modelos, grabaciones ni respaldos del dispositivo.
