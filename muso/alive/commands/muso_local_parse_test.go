package assistant

import "testing"

func TestMusoLocalParser(t *testing.T) {
	cases := []struct {
		said, action, name string
		n                  int
	}{
		{"¿Qué hora es?", "time", "", 0}, {"Muso, dime la hora por favor.", "time", "", 0},
		{"Sintoniza Radio Tomebamba.", "radio", "tomebamba", 0}, {"Pon la emisora La Voz del Tomebamba", "radio", "la voz del tomebamba", 0},
		{"Pon música Soda Stereo", "music", "soda stereo", 0}, {"Apaga la radio", "media_stop", "", 0}, {"Apaga la alarma", "ring_stop", "", 0},
		{"Pausa la música", "pause", "", 0}, {"Reanuda la música", "resume", "", 0}, {"siguiente canción", "next", "", 0},
		{"Bájale el volumen", "volume_delta", "", -1}, {"sube el volumen dos puntos", "", "", 0},
		{"Sube el volumen 2 puntos", "volume_delta", "", 2}, {"Pon el volumen al treinta por ciento", "volume_percent", "", 30},
		{"ajusta el volumen al 45%", "volume_percent", "", 45}, {"volumen 5", "volume_step", "", 5},
		{"Pon un temporizador de cinco minutos", "timer_set", "", 300},
		{"Ponme un timer de una hora y veinte minutos y tres segundos.", "timer_set", "", 4803},
		{"Pon el temporizador por treinta y dos segundos", "timer_set", "", 32},
		{"Pon un temporizador de noventa horas", "timer_help", "", 0},
		{"Cancela el temporizador", "timerone", "", 0}, {"Cancela todos los temporizadores", "timerclear", "", 0},
		{"Pon una alarma a las siete y media de la mañana", "alarm_set", "07:30", 0},
		{"Programa una alarma a las 19:15", "alarm_set", "19:15", 0},
		{"Pon una alarma a las 12:00", "alarm_set", "12:00", 0},
		{"Despiértame a la una p.m.", "alarm_set", "13:00", 0},
		{"Pon una alarma a las siete", "alarm_help", "", 0},
		{"Pon una alarma a las siete mañana", "alarm_help", "", 0},
		{"Dime qué radio puedo escuchar", "", "", 0}, {"No pongas la radio", "", "", 0},
		{"¿Cómo funciona una alarma?", "", "", 0}, {"¿Por qué la música está tan alta?", "", "", 0},
	}
	for _, c := range cases {
		t.Run(c.said, func(t *testing.T) {
			got, match := musoParse(c.said)
			if match != (c.action != "") || got.action != c.action || got.n != c.n || got.name != c.name {
				t.Fatalf("got %+v match=%v; want %+v", got, match, c)
			}
		})
	}
}

func TestMusoPreciseAlarmTime(t *testing.T) {
	if got := musoPreciseAlarmTime("02:17"); got != "02:17 am" {
		t.Fatal(got)
	}
	if got := musoPreciseAlarmTime("14:17"); got != "14:17" {
		t.Fatal(got)
	}
}
