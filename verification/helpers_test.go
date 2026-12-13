package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
)

type object map[string]any

func (o object) child(key string) object { return o[key].(map[string]any) }

func (o object) str(key string) string { return o[key].(string) }

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func require(ok bool, msg string) {
	if !ok {
		panic(msg)
	}
}

func read(p string) []byte { b, err := os.ReadFile(p); must(err); return b }

func write(p string, data []byte) { must(os.WriteFile(p, data, 0600)) }

func encode(o any) []byte { b, err := json.Marshal(o); must(err); return b }

func decode(b []byte) object { var o object; must(json.Unmarshal(b, &o)); return o }

func command(root string, argv ...string) string {
	c := exec.Command(argv[0], argv[1:]...)
	c.Dir = root
	b, err := c.Output()
	if exit, ok := err.(*exec.ExitError); ok {
		panic(fmt.Sprintf("%s: %v %s", argv[0], err, exit.Stderr))
	}
	must(err)
	return string(b)
}
