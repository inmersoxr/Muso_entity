package assistant

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

type musoIntent struct {
	action string
	n      int
	name   string
}

var musoAccents = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u")
var musoVerb = "(?:pon|ponme|pone|coloca|configura|ajusta|establece|inicia|programa)"
var musoTimerSet = regexp.MustCompile("^" + musoVerb + " (?:un |el )?(?:temporizador|timer|cuenta regresiva)(?: de| por)? (.+)$")
var musoTimerParts = regexp.MustCompile("^(.+?) (segundos?|minutos?|horas?)(?: (?:y )?(.+))?$")
var musoAlarmSet = regexp.MustCompile("^(?:" + musoVerb + " (?:una |la )?alarma|despiertame)(?: a las?| para las?) (.+)$")
var musoVolumeSet = regexp.MustCompile("^(?:" + musoVerb + " )?(?:el )?volumen (?:al? )?(.+?)( por ciento| %|%)?$")
var musoRadioPlay = regexp.MustCompile("^(?:pon|ponme|pone|prende|sintoniza|reproduce|enciende) (?:la )?(?:radio|emisora)(?: (.+))?$")
var musoMusicPlay = regexp.MustCompile("^(?:pon|ponme|pone|toca|reproduce) (?:la )?(?:musica|cancion|album|playlist)(?: (.+))?$")
var musoVolumeDelta = regexp.MustCompile("^(sube|baja)(?:le)? (?:el )?volumen(?: (\\d+) (?:puntos?|niveles?))?$")
var musoAlarmClock = regexp.MustCompile(`^([\pL\d ]+?)(?::(\d{2})| y ([\pL\d ]+?))?(?: (am|pm|a m|p m|a\.m\.|p\.m\.|de la mañana|de la tarde|de la noche))?$`)

func musoNormalize(s string) string {
	return strings.Join(strings.Fields(musoAccents.Replace(strings.ToLower(strings.TrimFunc(s, func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune("¿?!¡.,;:", r) })))), " ")
}

var musoUnits = strings.Fields("cero uno dos tres cuatro cinco seis siete ocho nueve diez once doce trece catorce quince dieciseis diecisiete dieciocho diecinueve veinte veintiuno veintidos veintitres veinticuatro veinticinco veintiseis veintisiete veintiocho veintinueve")

func musoNum(s string) (int, bool) {
	if n, e := strconv.Atoi(s); e == nil {
		return n, n >= 0 && n <= 86400
	}
	switch s {
	case "un", "una":
		return 1, true
	case "cien":
		return 100, true
	case "veintiun", "veintiuna":
		return 21, true
	}
	for i, k := range musoUnits {
		if k == s {
			return i, true
		}
	}
	for i, t := range strings.Fields("treinta cuarenta cincuenta sesenta setenta ochenta noventa") {
		if t == s {
			return (i + 3) * 10, true
		}
		if strings.HasPrefix(s, t+" y ") {
			for j := 1; j < 10; j++ {
				if strings.TrimPrefix(s, t+" y ") == musoUnits[j] {
					return (i+3)*10 + j, true
				}
			}
		}
	}
	return 0, false
}
func musoDuration(s string) (int, bool) {
	total, last := 0, 4
	for i := 0; s != "" && i < 3; i++ {
		m := musoTimerParts.FindStringSubmatch(s)
		if m == nil {
			return 0, false
		}
		n, ok := musoNum(m[1])
		if !ok || n <= 0 {
			return 0, false
		}
		level, mult := 1, 1
		if strings.HasPrefix(m[2], "minuto") {
			level, mult = 2, 60
		}
		if strings.HasPrefix(m[2], "hora") {
			level, mult = 3, 3600
		}
		if level >= last || n > 86400/mult {
			return 0, false
		}
		total += n * mult
		last = level
		s = m[3]
	}
	return total, s == "" && total >= 1 && total <= 86400
}
func musoClock(s string) (string, bool) {
	s = musoNormalize(s)
	m := musoAlarmClock.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	h, ok := musoNum(m[1])
	if !ok || h > 23 {
		return "", false
	}
	min := 0
	if tok := m[2] + m[3]; tok != "" {
		if tok == "media" {
			min = 30
		} else if tok == "cuarto" {
			min = 15
		} else if min, ok = musoNum(tok); !ok || min > 59 {
			return "", false
		}
	}
	suffix := strings.NewReplacer(".", "", " ", "").Replace(m[4])
	switch suffix {
	case "am", "delamañana":
		if h < 1 || h > 12 {
			return "", false
		}
		h %= 12
	case "pm", "delatarde", "delanoche":
		if h < 1 || h > 12 {
			return "", false
		}
		h = h%12 + 12
	case "":
		// A bare spoken "a las siete" is ambiguous. "07:00", "19" or "medianoche" are not.
		if h >= 1 && h <= 12 && !(len(m[1]) == 2 && m[2] != "") {
			return "", false
		}
	default:
		return "", false
	}
	return fmt.Sprintf("%02d:%02d", h, min), true
}
func musoParse(heard string) (musoIntent, bool) {
	if len(heard) > 400 {
		return musoIntent{}, false
	}
	s := musoNormalize(heard)
	for _, prefix := range []string{"oye muso ", "muso, ", "muso ", "oye entity ", "entity, ", "entity "} {
		s = strings.TrimPrefix(s, prefix)
	}
	s = strings.TrimSpace(strings.TrimSuffix(s, " por favor"))
	i := musoIntent{}
	switch s {
	case "que hora es", "dime la hora", "me dices la hora", "la hora":
		i.action = "time"
	case "que temporizadores tengo", "lista los temporizadores", "cuanto falta en el temporizador", "cuanto falta para el temporizador", "cuanto queda en el temporizador", "lista los timers":
		i.action = "timers"
	case "cancela el temporizador", "cancela el timer", "quita el temporizador":
		i.action = "timerone"
	case "cancela todos los temporizadores", "cancela todos los timers":
		i.action = "timerclear"
	case "que alarmas tengo", "lista las alarmas", "muestra las alarmas":
		i.action = "alarms"
	case "deten la reproduccion", "para la reproduccion", "deten la musica", "para la musica", "para la radio", "apaga la radio", "deten la radio":
		i.action = "media_stop"
	case "para la alarma", "apaga la alarma", "deten la alarma":
		i.action = "ring_stop"
	case "para", "parate", "detente":
		i.action = "stop"
	case "pausa", "pausa la musica", "pausa la reproduccion", "pausa la radio":
		i.action = "pause"
	case "continua la musica", "continua la reproduccion", "reanuda", "reanuda la musica", "reanuda la reproduccion", "reanuda la radio":
		i.action = "resume"
	case "siguiente cancion", "siguiente pista", "pasa a la siguiente cancion":
		i.action = "next"
	case "cancion anterior", "pista anterior", "vuelve a la cancion anterior":
		i.action = "prev"
	case "silencia", "silencia el parlante", "silencia el volumen", "silencia la musica", "quita el sonido":
		i.action = "mute"
	case "activa el sonido", "quita el silencio", "deja de silenciar", "desilencia":
		i.action = "unmute"
	case "que volumen tienes", "dime el volumen", "a que volumen estas":
		i.action = "volume_get"
	case "que radios tienes", "que emisoras tienes", "lista las emisoras", "lista las estaciones":
		i.action = "station_list"
	case "pon una alarma", "programa una alarma", "despiertame":
		i.action = "alarm_help"
	case "pon un temporizador", "ponme un temporizador", "programa un temporizador":
		i.action = "timer_help"
	case "sube el brillo", "baja el brillo", "sube el brillo de la pantalla", "baja el brillo de la pantalla":
		i.action = "brightness_unavailable"
	}
	if i.action != "" {
		return i, true
	}
	if m := musoVolumeDelta.FindStringSubmatch(s); m != nil {
		n := 1
		if m[2] != "" {
			var ok bool
			n, ok = musoNum(m[2])
			if !ok || n < 1 || n > 10 {
				return musoIntent{action: "volume_help"}, true
			}
		}
		if m[1] == "baja" {
			n = -n
		}
		return musoIntent{action: "volume_delta", n: n}, true
	}
	if m := musoVolumeSet.FindStringSubmatch(s); m != nil {
		if n, ok := musoNum(m[1]); ok && n <= 100 {
			if m[2] != "" {
				return musoIntent{action: "volume_percent", n: n}, true
			}
			return musoIntent{action: "volume_step", n: n}, true
		}
		// A bare "volumen alto durante una canción" isn't an instruction.
		if strings.HasPrefix(s, "volumen ") || strings.HasPrefix(s, "el volumen ") {
			return musoIntent{}, false
		}
		return musoIntent{action: "volume_help"}, true
	}
	if m := musoTimerSet.FindStringSubmatch(s); m != nil {
		if n, ok := musoDuration(m[1]); ok {
			return musoIntent{action: "timer_set", n: n}, true
		}
		return musoIntent{action: "timer_help"}, true
	}
	if m := musoAlarmSet.FindStringSubmatch(s); m != nil {
		st := strings.ReplaceAll(m[1], "a.m", "am")
		st = strings.ReplaceAll(st, "p.m", "pm")
		if c, ok := musoClock(st); ok {
			return musoIntent{action: "alarm_set", name: c}, true
		}
		return musoIntent{action: "alarm_help"}, true
	}
	if m := musoRadioPlay.FindStringSubmatch(s); m != nil {
		return musoIntent{action: "radio", name: m[1]}, true
	}
	if m := musoMusicPlay.FindStringSubmatch(s); m != nil {
		return musoIntent{action: "music", name: m[1]}, true
	}
	return musoIntent{}, false
}

// The upstream assistant interprets 01-03 without a suffix as afternoon.
// Our parser already resolved the time; make early morning explicit at the tool boundary.
func musoPreciseAlarmTime(s string) string {
	if strings.HasPrefix(s, "01:") || strings.HasPrefix(s, "02:") || strings.HasPrefix(s, "03:") {
		return s + " am"
	}
	return s
}
