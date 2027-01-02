package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

var slackClient = &http.Client{Timeout: 10 * time.Second}

type Field struct {
	Title string `json:"title"`
	Value string `json:"value"`
	Short bool   `json:"short"`
}

type Attachment struct {
	Color  string  `json:"color"`
	Fields []Field `json:"fields"`
}

type Payload struct {
	Text        string       `json:"text"`
	Username    string       `json:"username"`
	Channel     string       `json:"channel"`
	Attachments []Attachment `json:"attachments,omitempty"`
}

func PostToSlack(text string, attributes map[string]string, slackConfig SlackConfig) error {
	if slackConfig.Url == "" {
		return nil
	}

	fields := []Field{}
	for key, value := range attributes {
		fields = append(fields, Field{key, value, true})
	}

	params, err := json.Marshal(Payload{
		text,
		slackConfig.Username,
		slackConfig.Channel,
		[]Attachment{{"danger", fields}}})
	if err != nil {
		return err
	}

	resp, err := slackClient.PostForm(
		slackConfig.Url,
		url.Values{"payload": {string(params)}},
	)
	if err != nil {
		// url.Error includes the webhook URL, which is a secret.
		if urlErr, ok := errors.AsType[*url.Error](err); ok {
			return urlErr.Err
		}
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %s", resp.Status)
	}
	return nil
}
