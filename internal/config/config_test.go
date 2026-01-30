package config

import (
	"strings"
	"testing"
)

func TestInvalidConfig(t *testing.T) {
	for _, s := range []string{`{"backends":[]}`, `{"extra":1}`, `{"backends":[{"url":"http://localhost:70000","weight":1}]}`, `{"timeout":"-1s"}`, `{} {}`} {
		if _, err := Load(strings.NewReader(s)); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
}
