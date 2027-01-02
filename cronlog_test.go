package main

import (
	"net/http/httptest"
	"testing"
)

func TestRun_KeepsExitCodeWhenSlackIsUnreachable(t *testing.T) {
	server := httptest.NewServer(nil)
	server.Close()
	t.Setenv("CRONLOG_SLACK_URL", server.URL)

	if got := run([]string{"sh", "-c", "exit 3"}); got != 3 {
		t.Errorf("Expected exit code 3, got %d", got)
	}
}
