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
