package cli

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestHeadlessGrammar(t *testing.T) {
	for _, args := range [][]string{{"start", "personal"}, {"start", "personal", "--headless", "--headless"}, {"stop", "personal", "--force"}, {"status", "personal", "--rc"}, {"restart", "other"}, {"start", "personal", "--headless", "--key=SECRET"}} {
		var out, diagnostic bytes.Buffer
		if code := Run(append(args, "--json"), &out, &diagnostic); code != 2 || diagnostic.Len() != 0 || bytes.Contains(out.Bytes(), []byte("SECRET")) {
			t.Fatal(args[0], code)
		}
		var result Result
		if json.Unmarshal(out.Bytes(), &result) != nil || result.OK || result.Error.Code != "invalid_usage" {
			t.Fatal("unsafe or malformed response")
		}
	}
}

func TestExplicitLifecycleSelector(t *testing.T) {
	t.Setenv("SIAAS_INSTALL_DIR", "forbidden")
	for _, verb := range []string{"start", "status", "restart", "stop"} {
		args := []string{verb, "personal"}
		if verb == "start" {
			args = append(args, "--headless")
		}
		for _, opt := range [][]string{nil, {"--instance", "primary"}, {"--instance", "secondary"}, {"--instance", "../SECRET"}, {"--instance", "secondary", "--instance", "primary"}, {"--instance"}} {
			var out, diagnostic bytes.Buffer
			code := Run(append(append(append([]string{}, args...), opt...), "--json"), &out, &diagnostic)
			var result Result
			if json.Unmarshal(out.Bytes(), &result) != nil || bytes.Contains(out.Bytes(), []byte("SECRET")) {
				t.Fatal("unsafe output")
			}
			if len(opt) == 0 || len(opt) == 2 && opt[1] != "../SECRET" {
				target := "primary"
				if len(opt) > 0 {
					target = opt[1]
				}
				if code != 4 && code != 3 || result.Headless == nil || result.Headless.Instance != target {
					t.Fatal(verb, code, out.String())
				}
			} else if code != 2 {
				t.Fatal("usage", verb, code)
			}
		}
	}
}
