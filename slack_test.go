package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPostToSlack(t *testing.T) {
	var payload string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		payload = r.FormValue("payload")
	}))
	defer server.Close()

	if err := PostToSlack("hello", nil, SlackConfig{Url: server.URL}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(payload, `"text":"hello"`) {
		t.Errorf("Unexpected payload: %s", payload)
	}
}

func TestPostToSlack_ErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	err := PostToSlack("hello", nil, SlackConfig{Url: server.URL})
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("Expected a 404 error, got %v", err)
	}
}

func TestPostToSlack_ErrorHidesWebhookURL(t *testing.T) {
	server := httptest.NewServer(nil)
	server.Close()

	err := PostToSlack("hello", nil, SlackConfig{Url: server.URL + "/services/secret"})
	if err == nil {
		t.Fatal("Expected an error")
	}
	if strings.Contains(err.Error(), "secret") {
		t.Errorf("Error contains the webhook URL: %v", err)
	}
}
