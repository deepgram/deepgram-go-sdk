// Copyright 2026 Deepgram SDK contributors. All Rights Reserved.
// Use of this source code is governed by a MIT license that can be found in the LICENSE file.
// SPDX-License-Identifier: MIT

package deepgram_test

import (
	"context"
	"encoding/json"
	"net/url"
	"testing"

	listenv2api "github.com/deepgram/deepgram-go-sdk/v3/pkg/api/listen/v2/websocket"
	msginterfaces "github.com/deepgram/deepgram-go-sdk/v3/pkg/api/listen/v2/websocket/interfaces"
	version "github.com/deepgram/deepgram-go-sdk/v3/pkg/api/version"
	interfaces "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/interfaces"
)

// fluxTestModelUUID is a synthetic model UUID used in Connected fixtures.
const fluxTestModelUUID = "7f9c2f5e-3c1a-4c38-9a1e-2b7d1f0c6a11"

// Test_FluxModelNamesQueryString verifies bare and versioned Flux STT model
// names reach the /v2/listen query string unchanged, alongside keyterms and
// language hints, with the exact encoding the server expects.
func Test_FluxModelNamesQueryString(t *testing.T) {
	cases := []struct {
		name     string
		options  *interfaces.FluxTranscriptionOptions
		rawQuery string
	}{
		{
			name:     "bare English model",
			options:  &interfaces.FluxTranscriptionOptions{Model: "flux-general-en"},
			rawQuery: "model=flux-general-en",
		},
		{
			name:     "versioned English model",
			options:  &interfaces.FluxTranscriptionOptions{Model: "flux-general-en-v1.5"},
			rawQuery: "model=flux-general-en-v1.5",
		},
		{
			name:     "v1.0 English model",
			options:  &interfaces.FluxTranscriptionOptions{Model: "flux-general-en-v1.0"},
			rawQuery: "model=flux-general-en-v1.0",
		},
		{
			name:     "v1.0 multilingual model",
			options:  &interfaces.FluxTranscriptionOptions{Model: "flux-general-multi-v1.0"},
			rawQuery: "model=flux-general-multi-v1.0",
		},
		{
			name: "versioned multilingual model with keyterms and language hints",
			options: &interfaces.FluxTranscriptionOptions{
				Model:        "flux-general-multi-v1.5",
				Keyterm:      []string{"Deepgram", "customer service"},
				LanguageHint: []string{"en", "es"},
			},
			rawQuery: "keyterm=Deepgram&keyterm=customer+service&language_hint=en&language_hint=es&model=flux-general-multi-v1.5",
		},
		{
			name: "unknown future model name passes through",
			options: &interfaces.FluxTranscriptionOptions{
				Model: "flux-general-xx-v9.9",
			},
			rawQuery: "model=flux-general-xx-v9.9",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			uri, err := version.GetFluxAPI(context.Background(), "", "", "", tc.options)
			if err != nil {
				t.Fatalf("GetFluxAPI failed: %s", err)
			}
			parsed, err := url.Parse(uri)
			if err != nil {
				t.Fatalf("failed to parse generated URI %q: %s", uri, err)
			}
			if want := "/" + version.FluxAPIVersion + "/" + version.FluxPath; parsed.Path != want {
				t.Errorf("expected path %s, got %q", want, parsed.Path)
			}
			if parsed.RawQuery != tc.rawQuery {
				t.Errorf("query string mismatch\n got: %s\nwant: %s", parsed.RawQuery, tc.rawQuery)
			}
		})
	}
}

// Test_FluxConnectedModelInfo verifies the Connected message parses with and
// without model_info, since the server can send no model information.
func Test_FluxConnectedModelInfo(t *testing.T) {
	t.Run("with model_info", func(t *testing.T) {
		frame := `{"type":"Connected","request_id":"550e8400-e29b-41d4-a716-446655440000","sequence_id":0,` +
			`"model_info":[{"uuid":"` + fluxTestModelUUID + `","name":"flux-general-en-v1.5"}]}`
		var cr msginterfaces.ConnectedResponse
		if err := json.Unmarshal([]byte(frame), &cr); err != nil {
			t.Fatalf("unmarshal failed: %s", err)
		}
		if len(cr.ModelInfo) != 1 {
			t.Fatalf("expected 1 model_info entry, got %d", len(cr.ModelInfo))
		}
		if cr.ModelInfo[0].UUID != fluxTestModelUUID || cr.ModelInfo[0].Name != "flux-general-en-v1.5" {
			t.Errorf("unexpected model_info entry: %+v", cr.ModelInfo[0])
		}

		out, err := json.Marshal(cr)
		if err != nil {
			t.Fatalf("marshal failed: %s", err)
		}
		if string(out) != frame {
			t.Errorf("round trip mismatch\n got: %s\nwant: %s", out, frame)
		}
	})

	t.Run("without model_info", func(t *testing.T) {
		frame := `{"type":"Connected","request_id":"550e8400-e29b-41d4-a716-446655440000","sequence_id":0}`
		var cr msginterfaces.ConnectedResponse
		if err := json.Unmarshal([]byte(frame), &cr); err != nil {
			t.Fatalf("unmarshal failed: %s", err)
		}
		if cr.ModelInfo != nil {
			t.Errorf("expected nil ModelInfo, got %+v", cr.ModelInfo)
		}
		if cr.RequestID != "550e8400-e29b-41d4-a716-446655440000" {
			t.Errorf("unexpected request_id %q", cr.RequestID)
		}

		out, err := json.Marshal(cr)
		if err != nil {
			t.Fatalf("marshal failed: %s", err)
		}
		if string(out) != frame {
			t.Errorf("absent model_info must stay absent on re-marshal\n got: %s\nwant: %s", out, frame)
		}
	})
}

// connectedFluxCallback records Connected messages delivered by the callback router.
type connectedFluxCallback struct {
	baseFluxCallback
	connected []*msginterfaces.ConnectedResponse
}

func (c *connectedFluxCallback) Connected(cr *msginterfaces.ConnectedResponse) error {
	c.connected = append(c.connected, cr)
	return nil
}

// connectedFluxChan exposes a buffered Connected channel to the channel router.
type connectedFluxChan struct {
	baseFluxChan
	connectedChan chan *msginterfaces.ConnectedResponse
}

func (h *connectedFluxChan) GetConnected() []*chan *msginterfaces.ConnectedResponse {
	return []*chan *msginterfaces.ConnectedResponse{&h.connectedChan}
}

// Test_FluxConnectedModelInfoRouting verifies both routers deliver model_info
// from a Connected frame, and deliver a Connected frame without it unchanged.
func Test_FluxConnectedModelInfoRouting(t *testing.T) {
	const withInfo = `{"type":"Connected","request_id":"550e8400-e29b-41d4-a716-446655440000","sequence_id":0,` +
		`"model_info":[{"uuid":"` + fluxTestModelUUID + `","name":"flux-general-multi-v1.5"}]}`
	const withoutInfo = `{"type":"Connected","request_id":"550e8400-e29b-41d4-a716-446655440000","sequence_id":0}`

	t.Run("callback router", func(t *testing.T) {
		handler := &connectedFluxCallback{}
		router := listenv2api.NewCallbackRouter(handler)
		for _, frame := range []string{withInfo, withoutInfo} {
			if err := router.Message([]byte(frame)); err != nil {
				t.Fatalf("router.Message(%s) failed: %s", frame, err)
			}
		}
		if len(handler.connected) != 2 {
			t.Fatalf("expected 2 Connected messages, got %d", len(handler.connected))
		}
		if got := handler.connected[0].ModelInfo; len(got) != 1 || got[0].Name != "flux-general-multi-v1.5" {
			t.Errorf("unexpected model_info from first frame: %+v", got)
		}
		if got := handler.connected[1].ModelInfo; got != nil {
			t.Errorf("expected nil model_info from second frame, got %+v", got)
		}
		if len(handler.unhandled) != 0 {
			t.Errorf("Connected frames must not hit UnhandledEvent, got %d", len(handler.unhandled))
		}
	})

	t.Run("channel router", func(t *testing.T) {
		handler := &connectedFluxChan{
			baseFluxChan:  *newBaseFluxChan(),
			connectedChan: make(chan *msginterfaces.ConnectedResponse, 2),
		}
		router := listenv2api.NewChanRouter(handler)
		for _, frame := range []string{withInfo, withoutInfo} {
			if err := router.Message([]byte(frame)); err != nil {
				t.Fatalf("router.Message(%s) failed: %s", frame, err)
			}
		}
		first := <-handler.connectedChan
		if len(first.ModelInfo) != 1 || first.ModelInfo[0].UUID != fluxTestModelUUID {
			t.Errorf("unexpected model_info from first frame: %+v", first.ModelInfo)
		}
		second := <-handler.connectedChan
		if second.ModelInfo != nil {
			t.Errorf("expected nil model_info from second frame, got %+v", second.ModelInfo)
		}
	})
}

// Test_FluxTurnInfoWordLanguage verifies the per-word language field on
// TurnInfo words parses when present, stays empty when absent, and is
// omitted again on re-serialization when absent.
func Test_FluxTurnInfoWordLanguage(t *testing.T) {
	frame := `{"type":"TurnInfo","request_id":"r","sequence_id":14,"event":"EndOfTurn",` +
		`"turn_index":1,"audio_window_start":1.3,"audio_window_end":3.4,"transcript":"mi bank","words":[` +
		`{"word":"mi","confidence":0.96,"start":2.1,"end":2.26,"language":"es"},` +
		`{"word":"bank","confidence":0.95,"start":2.34,"end":2.58,"language":"en"},` +
		`{"word":"ok","confidence":0.9}],"end_of_turn_confidence":0.9}`

	var tr msginterfaces.TurnInfoResponse
	if err := json.Unmarshal([]byte(frame), &tr); err != nil {
		t.Fatalf("unmarshal TurnInfo: %v", err)
	}
	if len(tr.Words) != 3 {
		t.Fatalf("got %d words, want 3", len(tr.Words))
	}
	for i, want := range []string{"es", "en", ""} {
		if got := tr.Words[i].Language; got != want {
			t.Errorf("Words[%d].Language = %q, want %q", i, got, want)
		}
	}

	out, err := json.Marshal(tr.Words[2])
	if err != nil {
		t.Fatalf("marshal word: %v", err)
	}
	if want := `{"word":"ok","confidence":0.9}`; string(out) != want {
		t.Errorf("re-serialized word = %s, want %s", out, want)
	}
}
