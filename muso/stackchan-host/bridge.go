//go:build linux

// StackChan's original Host worker (XS) selects behavior; Alive renders the geometry.
// Neither program opens a network listener. Commands are fixed; input is private stdio.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

type worker struct {
	cmd *exec.Cmd
	in  io.WriteCloser
	out *bufio.Scanner
}

func spawn(name string, args ...string) (*worker, error) {
	c := exec.Command(name, args...)
	c.Stderr = os.Stderr
	c.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
	i, e := c.StdinPipe()
	if e != nil {
		return nil, e
	}
	o, e := c.StdoutPipe()
	if e != nil {
		i.Close()
		return nil, e
	}
	s := bufio.NewScanner(o)
	s.Buffer(make([]byte, 4096), 16384)
	if e = c.Start(); e != nil {
		i.Close()
		return nil, e
	}
	return &worker{c, i, s}, nil
}
func (w *worker) stop() {
	if w == nil {
		return
	}
	w.in.Close()
	_ = w.cmd.Wait()
}
func (w *worker) request(frame string) (string, bool) {
	if _, e := fmt.Fprintln(w.in, frame); e != nil || !w.out.Scan() {
		return "", false
	}
	return w.out.Text(), true
}

func run(root, alive string) error {
	host, err := spawn(filepath.Join(root, "xs-muso"), "-m", filepath.Join(root, "resident.mjs"))
	if err != nil {
		return fmt.Errorf("start original XS runtime: %w", err)
	}
	defer host.stop()
	if !host.out.Scan() || host.out.Text() != "READY 9" {
		return fmt.Errorf("original StackChan host did not start")
	}
	face, err := spawn(alive)
	if err != nil {
		return fmt.Errorf("start Alive: %w", err)
	}
	defer face.stop()
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 256), 256)
	out := bufio.NewWriter(os.Stdout)
	for in.Scan() {
		line, ok := host.request(in.Text())
		if !ok {
			return fmt.Errorf("original Host stopped")
		}
		if line == "INVALID" {
			fmt.Fprintln(out, `{"error":"invalid frame"}`)
			if e := out.Flush(); e != nil {
				return e
			}
			continue
		}
		frame, ok := face.request(line)
		if !ok || !json.Valid([]byte(frame)) {
			return fmt.Errorf("Alive emitted no valid geometry")
		}
		fmt.Fprintln(out, frame)
		if e := out.Flush(); e != nil {
			return e
		}
	}
	return in.Err()
}
func main() {
	root := flag.String("host", "/data/techo5-linux/muso-alive/stackchan-host", "trusted Host directory")
	alive := flag.String("alive", "/data/techo5-linux/muso-alive/face-alive", "original Alive renderer")
	flag.Parse()
	if err := run(*root, *alive); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
