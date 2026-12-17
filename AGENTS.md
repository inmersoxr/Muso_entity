# MUSO

MUSO es un robot social residente para el Echo Show 5 de segunda generación (`cronos`). Sigue el orden del plan de implementación y valida cada fase en el equipo físico antes de pasar a la siguiente. El comportamiento, la expresión y la memoria deben funcionar sin Internet.

## Continuidad

- Consulta [el estado de la instalación](ESTADO.md) antes de actuar sobre el dispositivo.
- Reutiliza los archivos de `%USERPROFILE%\Downloads\Muso-TECHO5`. Mantén los cambios propios separados de TECHO5.
- Verifica la identidad, el recovery, el desbloqueo efectivo y la estabilidad de USB antes de escribir particiones. Conserva la recuperación y usa el instalador de la versión fijada. Mantén la alimentación conectada durante la instalación.
- Inspecciona las interfaces de `echod` antes de decidir cómo integrar el runtime. Valida cada periférico en uso real. Mantén credenciales y copias de particiones fuera del repositorio.
- Solicita autorización antes de activar un proveedor de pago. La primera versión prescinde de OpenClaw, Entity, Node.js y modelos de lenguaje locales.

El plan maestro vigente se conserva en PLAN.md e incluye Spotify en la primera implementación. Validar reproducción real con la cuenta del usuario y coordinarla con audio, voz y expresiones.
