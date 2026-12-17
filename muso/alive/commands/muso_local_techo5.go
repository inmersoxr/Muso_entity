package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/feature/home"
	"github.com/HuskerMinion/techo5/echod/internal/feature/media"
	"github.com/HuskerMinion/techo5/echod/internal/feature/ring"
	"github.com/HuskerMinion/techo5/echod/internal/feature/timer"
	"github.com/HuskerMinion/techo5/echod/internal/lib/llm"
)

// musoLocal is only called with speech from this user turn, never provider output.
func musoLocal(ctx context.Context, heard string) (string, bool) {
	i, ok := musoParse(heard)
	if !ok {
		return "", false
	}
	if ctx.Err() != nil {
		return "", true
	}
	return musoExecute(i), true
}

func musoTool(name string, params map[string]any) (string, bool) {
	arg, err := json.Marshal(params)
	if err != nil {
		return "", false
	}
	if params == nil {
		arg = []byte("{}")
	}
	var call llm.ToolCall
	call.Type = "function"
	call.Function.Name = name
	call.Function.Arguments = string(arg)
	gate := NewTurnGate()
	out := gate.Run(call)
	gate.EndRound()
	return out, strings.TrimSpace(out) != "" && !strings.HasPrefix(out, "error:")
}

func musoExecute(i musoIntent) string {
	switch i.action {
	case "time":
		return "Son las " + time.Now().Format("15:04") + "."
	case "timer_help":
		return "Dime cuánto tiempo, por ejemplo: pon un temporizador de cinco minutos."
	case "alarm_help":
		return "Dime una hora exacta, por ejemplo: pon una alarma a las siete de la mañana."
	case "volume_help":
		return fmt.Sprintf("Dime un nivel entre cero y %d, o un porcentaje entre cero y cien.", media.VolumeSteps)
	case "brightness_unavailable":
		return "Por ahora, cambia el brillo desde los controles de la pantalla."
	case "volume_get", "volume_step", "volume_delta", "volume_percent":
		p := media.Get()
		if i.action == "volume_get" {
			if p.Muted() {
				return "El parlante está silenciado."
			}
		} else {
			level := i.n
			switch i.action {
			case "volume_percent":
				level = int(math.Round(float64(i.n*media.VolumeSteps) / 100))
			case "volume_delta":
				level = max(0, min(media.VolumeSteps, p.Volume()+i.n))
			}
			if level > media.VolumeSteps {
				return fmt.Sprintf("El máximo es %d. También puedes darme un porcentaje.", media.VolumeSteps)
			}
			if _, ok := musoTool("set_volume", map[string]any{"level": level}); !ok {
				return "No pude cambiar el volumen."
			}
		}
		return fmt.Sprintf("Volumen %d de %d.", p.Volume(), media.VolumeSteps)
	case "mute", "unmute":
		muted := i.action == "mute"
		media.Get().Mute(muted)
		if muted {
			return ""
		} // No spoken acknowledgement through a speaker we just muted.
		return "Sonido activado."
	case "timer_set":
		if _, ok := musoTool("start_timer", map[string]any{"seconds": i.n}); !ok {
			return "No pude iniciar el temporizador."
		}
		return "Temporizador de " + musoSeconds(i.n) + " iniciado."
	case "timers":
		var own []string
		for _, t := range timer.Get().List(time.Now()) {
			if t.Silent || t.Owner != "" {
				continue
			}
			text := musoSeconds(int(math.Ceil(t.Left.Seconds())))
			if !t.Active {
				text += " en pausa"
			}
			own = append(own, text)
			if len(own) == 4 {
				break
			}
		}
		if len(own) == 0 {
			return "No tienes temporizadores activos."
		}
		return "Temporizadores: " + strings.Join(own, "; ") + "."
	case "timerone", "timerclear":
		p := timer.Get()
		var ids []string
		for _, t := range p.List(time.Now()) {
			if !t.Silent && t.Owner == "" && t.Local {
				ids = append(ids, t.ID)
			}
		}
		if len(ids) == 0 {
			return "No tienes temporizadores locales para cancelar."
		}
		if i.action == "timerone" && len(ids) != 1 {
			return "Hay varios temporizadores. Para borrar todos, di: cancela todos los temporizadores."
		}
		n := 0
		for _, id := range ids {
			if p.Cancel(id) {
				n++
			}
		}
		if n == 0 {
			return "No cancelé ningún temporizador."
		}
		if n == 1 {
			return "Cancelé un temporizador."
		}
		return fmt.Sprintf("Cancelé %d temporizadores.", n)
	case "alarm_set":
		if _, ok := musoTool("set_alarm", map[string]any{"time": musoPreciseAlarmTime(i.name), "days": "once"}); !ok {
			return "No pude poner la alarma."
		}
		return "Alarma puesta para la próxima vez que sean las " + i.name + "."
	case "alarms":
		var alarms []string
		for _, a := range config.Get().Alarms.List {
			if !a.On || a.Remind {
				continue
			}
			alarms = append(alarms, fmt.Sprintf("%02d:%02d", a.Hour, a.Minute))
			if len(alarms) == 5 {
				break
			}
		}
		if len(alarms) == 0 {
			return "No tienes alarmas activas."
		}
		return "Alarmas activas a las " + strings.Join(alarms, ", a las ") + "."
	case "radio":
		if i.name == "" {
			saved, _ := musoTool("list_stations", nil)
			i.name = musoChooseRadio(saved, home.Get().Radio().Stations)
			if i.name == "" {
				return "Dime qué emisora quieres escuchar."
			}
		}
		result, ok := musoTool("play_radio", map[string]any{"station": i.name})
		if !ok {
			return "No pude sintonizar esa emisora."
		}
		played := strings.TrimPrefix(result, "playing ")
		if actual, _, different := strings.Cut(played, " instead ("); different {
			return "No pude sintonizar la que pediste. Se inició " + actual + " en su lugar."
		}
		played, _, _ = strings.Cut(played, " (its first stream")
		return "Sintonizando " + played + "."
	case "station_list":
		s, ok := musoTool("list_stations", nil)
		if !ok || strings.HasPrefix(s, "no stations") {
			return "No tienes emisoras guardadas."
		}
		stations := strings.Split(s, "; ")
		return "Emisoras guardadas: " + strings.Join(stations[:min(len(stations), 6)], ", ") + "."
	case "music":
		if i.name == "" {
			return "Dime qué canción, artista o álbum quieres escuchar."
		}
		if !config.Get().MusicAssistant.Set() {
			return "No tienes un servicio de música configurado. Sí puedes pedir una emisora."
		}
		if _, ok := musoTool("play_music", map[string]any{"query": i.name, "kind": "any"}); !ok {
			return "No pude iniciar esa música en tu servicio."
		}
		return "Inicié la reproducción."
	case "media_stop":
		media.Get().Transport(media.TransportStop)
		return ""
	case "ring_stop":
		if ring.End() {
			return "Dejé de sonar."
		}
		return "No hay ninguna alarma sonando."
	case "stop":
		if _, ok := musoTool("stop", nil); !ok {
			return "No pude detener la reproducción."
		}
		return "Listo."
	case "pause", "resume", "next", "prev":
		p := media.Get()
		playing, paused := p.Playing()
		if !playing && !paused && i.action != "resume" {
			return "No hay nada sonando."
		}
		switch i.action {
		case "pause":
			p.Transport(media.TransportPause)
		case "resume":
			p.Transport(media.TransportPlay)
		case "next":
			p.Transport(media.TransportNext)
		case "prev":
			p.Transport(media.TransportPrevious)
		}
		return "" // Transport only requests the action; do not guarantee success on remote media.
	}
	return ""
}

func musoSeconds(n int) string {
	var pieces []string
	if h := n / 3600; h > 0 {
		if h == 1 {
			pieces = append(pieces, "una hora")
		} else {
			pieces = append(pieces, fmt.Sprintf("%d horas", h))
		}
	}
	if m := (n % 3600) / 60; m > 0 {
		if m == 1 {
			pieces = append(pieces, "un minuto")
		} else {
			pieces = append(pieces, fmt.Sprintf("%d minutos", m))
		}
	}
	if s := n % 60; s > 0 || len(pieces) == 0 {
		if s == 1 {
			pieces = append(pieces, "un segundo")
		} else {
			pieces = append(pieces, fmt.Sprintf("%d segundos", max(0, s)))
		}
	}
	return strings.Join(pieces, " y ")
}

// Prefer existing favorites; don't invent a station or use the model to choose one.
func musoChooseRadio(saved string, current []string) string {
 saved = strings.TrimSpace(saved)
 if saved != "" && !strings.HasPrefix(saved, "no stations") && !strings.HasPrefix(saved, "error:") {
  if first, _, _ := strings.Cut(saved, "; "); strings.TrimSpace(first)!="" { return strings.TrimSpace(first) }
 }
 for _,name:=range current { if name=strings.TrimSpace(name); name!="" { return name } }
 return ""
}
