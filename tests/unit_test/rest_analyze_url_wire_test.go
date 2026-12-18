// Copyright 2026 Deepgram SDK contributors. All Rights Reserved.
// Use of this source code is governed by a MIT license that can be found in the LICENSE file.
// SPDX-License-Identifier: MIT

package deepgram_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	analyze "github.com/deepgram/deepgram-go-sdk/v3/pkg/api/analyze/v1"
	client "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/analyze/v1"
	interfaces "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/interfaces"
)

func Test_AnalyzeFromURLWire(t *testing.T) {
	const source = "https://example.com/text.txt"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/read" {
			t.Errorf("request = %s %s, want POST /v1/read", r.Method, r.URL.Path)
		}
		var body struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		if body.URL != source {
			t.Errorf("body url = %q, want %q", body.URL, source)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"metadata":{},"results":{}}`))
	}))
	t.Cleanup(server.Close)

	dg := analyze.New(client.New("test-api-key", &interfaces.ClientOptions{Host: server.URL}))
	if _, err := dg.FromURL(context.Background(), source, &interfaces.AnalyzeOptions{Summarize: true}); err != nil {
		t.Fatalf("FromURL failed: %v", err)
	}
}
