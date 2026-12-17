package e2brunner

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	runnerv1 "github.com/LeonBerner/jidoka/api/runner/v1"
	"github.com/LeonBerner/jidoka/internal/config"
	"github.com/LeonBerner/jidoka/internal/runner"
)

// Opt in with a template that has jidoka on PATH. The shell step needs no
// forge or model credentials and does not access the network.
func TestReportOnRealE2B(t *testing.T) {
	template := os.Getenv("JIDOKA_TEST_E2B_TEMPLATE")
	if template == "" {
		t.Skip("set JIDOKA_TEST_E2B_TEMPLATE to run a job on real E2B")
	}
	key := os.Getenv(config.E2BAPIKeyEnv)
	if key == "" {
		t.Fatalf("set %s for the real E2B run", config.E2BAPIKeyEnv)
	}
	settings := config.E2B{
		Template:     template,
		APIURL:       os.Getenv("JIDOKA_TEST_E2B_API_URL"),
		SandboxURL:   os.Getenv("JIDOKA_TEST_E2B_SANDBOX_URL"),
		AllowedHosts: []string{"example.invalid"},
	}.WithDefaults()
	if err := settings.Validate(); err != nil {
		t.Fatal(err)
	}
	data := t.TempDir()
	c := Connector{Config: settings, APIKey: key, RunnerID: RunnerID(data)}
	request := fixtureRequest(runnerv1.Step{
		Name: "report", Run: "echo working\necho Finished > \"$JIDOKA_DIR/result.md\"",
	})
	var nonce [12]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		t.Fatal(err)
	}
	request.RunID = "run_" + hex.EncodeToString(nonce[:])
	request.ForgeToken = "unused-test-token"
	result := c.Execute(t.Context(), request, data)
	if result.State != runner.StateSucceeded {
		t.Errorf("run ended %s: %s", result.State, result.Error)
	} else {
		if result.Report == nil || result.Report.Summary != "Finished" {
			t.Error("the run did not return its report")
		}
		if got := outputs(t, filepath.Join(data, "runs", request.RunID, "events.jsonl")); got != "working\n" {
			t.Errorf("spooled output = %q, want working followed by a newline", got)
		}
	}
	left, err := c.api().list(t.Context(), map[string]string{runnerIDKey: c.RunnerID, runIDKey: request.RunID})
	if err != nil || len(left) != 0 {
		t.Errorf("check cleanup for %s: %d sandboxes remain, error %v", request.RunID, len(left), err)
	}
}
