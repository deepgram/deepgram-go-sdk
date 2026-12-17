// Copyright 2026 Deepgram SDK contributors. All Rights Reserved.
// Use of this source code is governed by a MIT license that can be found in the LICENSE file.
// SPDX-License-Identifier: MIT

package deepgram_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	speakapi "github.com/deepgram/deepgram-go-sdk/v3/pkg/api/speak/v1/rest"
	interfaces "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/interfaces"
	speakclient "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/speak/v1/rest"
)

const speakAudioBody = "fake-audio-bytes"

func newSpeakV1Client(t *testing.T, srvURL string) *speakclient.Client {
	t.Helper()
	c := speakclient.New("testkey", &interfaces.ClientOptions{Host: srvURL})
	if c == nil {
		t.Fatal("speak REST client constructor returned nil")
	}
	return c
}

func speakKeys() []string {
	return []string{"content-type", "request-id", "char-count"}
}

func Test_SpeakV1RESTErrorsArePropagated(t *testing.T) {
	cases := map[string]struct {
		status int
		body   string
		code   string
	}{
		"401": {http.StatusUnauthorized, `{"err_code":"INVALID_AUTH","err_msg":"Invalid credentials."}`, "INVALID_AUTH"},
		"500": {http.StatusInternalServerError, `{"err_code":"INTERNAL","err_msg":"Boom."}`, "INTERNAL"},
	}

	for name, tc := range cases {
		tc := tc
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				if _, err := w.Write([]byte(tc.body)); err != nil {
					t.Errorf("failed to write response: %v", err)
				}
			}))
			defer srv.Close()
			client := newSpeakV1Client(t, srv.URL)

			check := func(t *testing.T, err error) {
				t.Helper()
				if err == nil {
					t.Fatalf("expected an error for a %d response, got nil", tc.status)
				}
				var statusErr *interfaces.StatusError
				if !errors.As(err, &statusErr) {
					t.Fatalf("expected *interfaces.StatusError, got %T: %v", err, err)
				}
				if statusErr.Resp == nil || statusErr.Resp.StatusCode != tc.status {
					t.Fatalf("expected status %d, got %+v", tc.status, statusErr.Resp)
				}
				if statusErr.DeepgramError == nil || statusErr.DeepgramError.ErrCode != tc.code {
					t.Fatalf("expected err_code %s, got %+v", tc.code, statusErr.DeepgramError)
				}
			}

			t.Run("DoText", func(t *testing.T) {
				var buf bytes.Buffer
				kv, err := client.DoText(context.Background(), "Hello.", &interfaces.SpeakOptions{Model: "aura-asteria-en"}, speakKeys(), &buf)
				check(t, err)
				if kv != nil {
					t.Errorf("expected nil headers on error, got %v", kv)
				}
			})

			t.Run("ToStream", func(t *testing.T) {
				var buf interfaces.RawResponse
				resp, err := speakapi.New(client).ToStream(context.Background(), "Hello.", &interfaces.SpeakOptions{Model: "aura-asteria-en"}, &buf)
				check(t, err)
				if resp != nil {
					t.Errorf("expected nil response on error, got %+v", resp)
				}
			})
		})
	}
}

func Test_SpeakV1RESTCanceledContext(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("no request should reach the server with a canceled context")
	}))
	defer srv.Close()
	client := newSpeakV1Client(t, srv.URL)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var buf bytes.Buffer
	if _, err := client.DoText(ctx, "Hello.", &interfaces.SpeakOptions{Model: "aura-asteria-en"}, speakKeys(), &buf); !errors.Is(err, context.Canceled) {
		t.Fatalf("DoText: expected context.Canceled, got %v", err)
	}

	var raw interfaces.RawResponse
	if _, err := speakapi.New(client).ToStream(ctx, "Hello.", &interfaces.SpeakOptions{Model: "aura-asteria-en"}, &raw); !errors.Is(err, context.Canceled) {
		t.Fatalf("ToStream: expected context.Canceled, got %v", err)
	}
}

func Test_SpeakV1RESTSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/mpeg")
		w.Header().Set("Request-Id", "req-123")
		w.Header().Set("Model-Name", "aura-asteria-en")
		w.Header().Set("Char-Count", "6")
		if _, err := w.Write([]byte(speakAudioBody)); err != nil {
			t.Errorf("failed to write response: %v", err)
		}
	}))
	defer srv.Close()
	client := newSpeakV1Client(t, srv.URL)

	t.Run("DoText", func(t *testing.T) {
		var buf bytes.Buffer
		kv, err := client.DoText(context.Background(), "Hello.", &interfaces.SpeakOptions{Model: "aura-asteria-en"}, speakKeys(), &buf)
		if err != nil {
			t.Fatalf("DoText failed: %v", err)
		}
		if kv["request-id"] != "req-123" || kv["char-count"] != "6" || kv["content-type"] != "audio/mpeg" {
			t.Errorf("unexpected headers: %v", kv)
		}
		if buf.String() != speakAudioBody {
			t.Errorf("unexpected body %q", buf.String())
		}
	})

	t.Run("ToStream", func(t *testing.T) {
		var raw interfaces.RawResponse
		resp, err := speakapi.New(client).ToStream(context.Background(), "Hello.", &interfaces.SpeakOptions{Model: "aura-asteria-en"}, &raw)
		if err != nil {
			t.Fatalf("ToStream failed: %v", err)
		}
		if resp.RequestID != "req-123" || resp.Characters != 6 || resp.ModelName != "aura-asteria-en" {
			t.Errorf("unexpected response: %+v", resp)
		}
		if raw.String() != speakAudioBody {
			t.Errorf("unexpected body %q", raw.String())
		}
	})
}
