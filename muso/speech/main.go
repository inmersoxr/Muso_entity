package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Event struct {
	Type          string          `json:"type"`
	Data          json.RawMessage `json:"data,omitempty"`
	DataLength    int             `json:"data_length,omitempty"`
	PayloadLength int             `json:"payload_length,omitempty"`
}

func receive(reader *bufio.Reader) (Event, []byte, error) {
	var e Event
	line, err := reader.ReadSlice('\n')
	if err != nil {
		return e, nil, err
	}
	if err = json.Unmarshal(line, &e); err != nil {
		return e, nil, err
	}
	if e.DataLength < 0 || e.DataLength > 65536 || e.PayloadLength < 0 || e.PayloadLength > 1<<20 {
		return e, nil, errors.New("invalid event length")
	}
	if e.DataLength > 0 {
		e.Data = make([]byte, e.DataLength)
		if _, err = io.ReadFull(reader, e.Data); err != nil {
			return e, nil, err
		}
	}
	payload := make([]byte, e.PayloadLength)
	_, err = io.ReadFull(reader, payload)
	return e, payload, err
}

func send(writer io.Writer, kind string, data any, payload []byte) error {
	var raw []byte
	if data != nil {
		var err error
		raw, err = json.Marshal(data)
		if err != nil {
			return err
		}
	}
	header, _ := json.Marshal(Event{Type: kind, DataLength: len(raw), PayloadLength: len(payload)})
	packet := append(header, '\n')
	packet = append(packet, raw...)
	packet = append(packet, payload...)
	_, err := io.Copy(writer, bytes.NewReader(packet))
	return err
}

func wave(pcm []byte, rate int) []byte {
	b := new(bytes.Buffer)
	b.WriteString("RIFF")
	binary.Write(b, binary.LittleEndian, uint32(36+len(pcm)))
	b.WriteString("WAVEfmt ")
	for _, v := range []any{uint32(16), uint16(1), uint16(1), uint32(rate), uint32(rate * 2), uint16(2), uint16(16)} {
		binary.Write(b, binary.LittleEndian, v)
	}
	b.WriteString("data")
	binary.Write(b, binary.LittleEndian, uint32(len(pcm)))
	b.Write(pcm)
	return b.Bytes()
}

func readWave(path string) ([]byte, int, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, err
	}
	if len(raw) < 12 || string(raw[:4]) != "RIFF" || string(raw[8:12]) != "WAVE" {
		return nil, 0, errors.New("invalid wave output")
	}
	rate := 0
	for pos := 12; pos+8 <= len(raw); {
		kind := string(raw[pos : pos+4])
		size := int(binary.LittleEndian.Uint32(raw[pos+4 : pos+8]))
		pos += 8
		if size < 0 || size > len(raw)-pos {
			return nil, 0, errors.New("truncated wave output")
		}
		chunk := raw[pos : pos+size]
		if kind == "fmt " {
			if size < 16 || binary.LittleEndian.Uint16(chunk) != 1 || binary.LittleEndian.Uint16(chunk[2:]) != 1 || binary.LittleEndian.Uint16(chunk[14:]) != 16 {
				return nil, 0, errors.New("unsupported wave format")
			}
			rate = int(binary.LittleEndian.Uint32(chunk[4:]))
		}
		if kind == "data" && rate > 0 {
			return chunk, rate, nil
		}
		pos += size + (size % 2)
	}
	return nil, 0, errors.New("wave audio missing")
}

type Server struct {
	root string
	gate sync.Mutex
}

func (s *Server) recognize(pcm []byte) (string, error) {
	s.gate.Lock()
	defer s.gate.Unlock()
	folder, err := os.MkdirTemp("/run/techo5", "muso-stt-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(folder)
	input := filepath.Join(folder, "input.wav")
	output := filepath.Join(folder, "transcript")
	if err = os.WriteFile(input, wave(pcm, 16000), 0600); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	audioContext := min(1500, max(512, ((len(pcm)/640+127)/64)*64))
	args := []string{"-np", "-nt", "-otxt", "-of", output}
	if os.Getenv("MUSO_SHORT_SPEECH") == "1" && len(pcm) <= 5*16000*2 {
		// A 20 ms context frame is 640 bytes. Add one half-second margin
		// and preserve the full decoder configuration for longer questions.
		audioContext = max(192, ((len(pcm)/640+25+31)/32)*32)
		args = append(args, "-ng", "-nf", "-bs", "1", "-bo", "1")
	}
	base := []string{"-m", filepath.Join(s.root, "ggml-tiny-q5_1.bin"), "-f", input, "-l", "es", "-t", "3", "-ac", strconv.Itoa(audioContext)}
	cmd := exec.CommandContext(ctx, filepath.Join(s.root, "whisper-cli"), append(base, args...)...)
	if err = cmd.Run(); err != nil {
		return "", errors.New("local speech recognition failed")
	}
	text, err := os.ReadFile(output + ".txt")
	return strings.TrimSpace(string(text)), err
}

func (s *Server) synthesize(text string) ([]byte, int, error) {
	if len(text) == 0 || len(text) > 8000 {
		return nil, 0, errors.New("invalid synthesis text")
	}
	folder, err := os.MkdirTemp("/run/techo5", "muso-tts-")
	if err != nil {
		return nil, 0, err
	}
	defer os.RemoveAll(folder)
	output := filepath.Join(folder, "speech.wav")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(s.root, "root/usr/bin/espeak-ng"), "-v", "es", "-s", "165", "-w", output, "--stdin")
	cmd.Env = append(os.Environ(), "LD_LIBRARY_PATH="+filepath.Join(s.root, "root/usr/lib")+":"+filepath.Join(s.root, "root/lib"), "ESPEAK_DATA_PATH="+filepath.Join(s.root, "root/usr/share/espeak-ng-data"))
	cmd.Stdin = strings.NewReader(text)
	if err = cmd.Run(); err != nil {
		return nil, 0, errors.New("local speech synthesis failed")
	}
	return readWave(output)
}

func (s *Server) handle(connection net.Conn) {
	defer connection.Close()
	connection.SetDeadline(time.Now().Add(120 * time.Second))
	reader := bufio.NewReaderSize(connection, 65536)
	pcm := []byte{}
	for {
		e, payload, err := receive(reader)
		if err != nil {
			return
		}
		switch e.Type {
		case "describe":
			send(connection, "info", map[string]any{"asr": []any{map[string]any{"name": "muso-whisper", "installed": true, "models": []any{map[string]any{"name": "tiny-q5_1", "installed": true, "languages": []string{"es"}}}}}, "tts": []any{map[string]any{"name": "muso-espeak", "installed": true, "voices": []any{map[string]any{"name": "es", "installed": true, "languages": []string{"es"}}}}}}, nil)
		case "transcribe":
			pcm = nil
		case "audio-start":
			var format struct{ Rate, Width, Channels int }
			if json.Unmarshal(e.Data, &format) != nil || format.Rate != 16000 || format.Width != 2 || format.Channels != 1 {
				send(connection, "error", map[string]string{"text": "16 kHz mono PCM16 required"}, nil)
				return
			}
		case "audio-chunk":
			if len(pcm)+len(payload) > 16000*2*30 {
				send(connection, "error", map[string]string{"text": "utterance exceeds 30 seconds"}, nil)
				return
			}
			pcm = append(pcm, payload...)
		case "audio-stop":
			started := time.Now()
			text, err := s.recognize(pcm)
			log.Printf("local recognition completed in %s, success=%t", time.Since(started).Round(time.Millisecond), err == nil)
			if err != nil {
				send(connection, "error", map[string]string{"text": err.Error()}, nil)
				return
			}
			send(connection, "transcript", map[string]string{"text": text, "language": "es"}, nil)
			return
		case "synthesize":
			var request struct {
				Text string `json:"text"`
			}
			if json.Unmarshal(e.Data, &request) != nil {
				return
			}
			pcm, rate, err := s.synthesize(request.Text)
			if err != nil {
				send(connection, "error", map[string]string{"text": err.Error()}, nil)
				return
			}
			format := map[string]int{"rate": rate, "width": 2, "channels": 1}
			if send(connection, "audio-start", format, nil) != nil {
				return
			}
			for pos := 0; pos < len(pcm); pos += 4096 {
				end := min(pos+4096, len(pcm))
				if send(connection, "audio-chunk", format, pcm[pos:end]) != nil {
					return
				}
			}
			send(connection, "audio-stop", nil, nil)
			return
		default:
			send(connection, "error", map[string]string{"text": "unsupported event"}, nil)
			return
		}
	}
}

func main() {
	root := flag.String("voice", "/data/techo5-linux/muso/voice", "voice resources")
	address := flag.String("listen", "127.0.0.1:10300", "local Wyoming endpoint")
	flag.Parse()
	listener, err := net.Listen("tcp", *address)
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()
	s := &Server{root: *root}
	log.Printf("Muso local speech listening on %s", *address)
	slots := make(chan struct{}, 4)
	for {
		c, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}
		select {
		case slots <- struct{}{}:
			go func() { defer func() { <-slots }(); s.handle(c) }()
		default:
			send(c, "error", map[string]string{"text": "speech service busy"}, nil)
			c.Close()
		}
	}
}
