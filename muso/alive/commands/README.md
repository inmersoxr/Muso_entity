# Deterministic TECHO5 voice commands (Muso)

Place `muso_local_parse.go`, `muso_local_techo5.go` and `muso_local_parse_test.go` in TECHO5 v1.6.79 `echod/internal/feature/assistant`. In `(*Assistant).Think` after `handledHere(heard)`, before Brain, conversation history, tools, or provider calls, insert the following:

    if reply, matched := musoLocal(ctx, heard); matched {
        return reply, nil
    }

The code consumes the original Spanish transcript only. Do not invoke on cloud output or forward recognized local commands or their results to the provider. For unmatched remote conversation, use the independently tested provider and no device tool definitions. With a missing network/model, the native speech pipeline must still route to Think; keep a configured loopback Brain entry so TECHO5 doesn't disable this lane. A blank reply can be deliberate (mute or media transport) and still means the intent was consumed.

Examples: “¿Qué hora es?”, “pon radio Tomebamba”, “pausa la música”, “quita el silencio”, “pon el volumen al 30 por ciento”, “pon un temporizador de una hora y cinco minutos”, “cancela el temporizador”, “pon una alarma a las siete de la mañana”. The device's local clock and timezone determine the time reported and alarms. Ambiguous alarm hours need AM/PM; no recurring or arbitrary date promise. No named alarm deletion. Explicit cancel-all skips external, add-on and silent/automation timers. Radio can use TECHO5's existing discovery/streams and needs internet to play; it does not call an LLM. Named music needs Music Assistant already configured, not required for radio or Muso. Brightness is not changed: live display requires a separate approved callback (writing the settings file alone is not an applied hardware action).

Native contract: source pinned at TECHO5 v1.6.79 `assistant/gate.go`, `assistant/tools.go`, `assistant/radio.go`, `assistant/music.go`, `media`, `timer` and `config`. No guessed HTTP endpoints or new shell commands. The typed stdlib parser can be tested separately from TECHO5 using `go test muso_local_parse.go muso_local_parse_test.go`; native integration should also be run in the pinned module on a supported GOOS/GOARCH. Neither proves physical audio or radio on the Echo.
