// Copyright 2024 Deepgram SDK contributors. All Rights Reserved.
// Use of this source code is governed by a MIT license that can be found in the LICENSE file.
// SPDX-License-Identifier: MIT

package interfacesv2

// FluxTranscriptionOptions are the query parameters for wss://api.deepgram.com/v2/listen
// (the Deepgram Flux turn-based audio API).
type FluxTranscriptionOptions struct {
	// Model is required. Pass a bare model name ("flux-general-en",
	// "flux-general-multi") to use the current default version, or a versioned
	// name (for example "flux-general-en-v1.5" or "flux-general-multi-v1.5") to
	// pin an exact model. The value is sent as-is, so any model name the server
	// accepts works. ConnectedResponse.ModelInfo can report the model that served
	// the stream.
	Model string `json:"model" schema:"model"`
	// Encoding of the audio stream (e.g. "linear16", "opus"). Omit for containerized formats.
	Encoding string `json:"encoding,omitempty" schema:"encoding,omitempty"`
	// SampleRate of the audio in Hz (8000–48000). Omit for containerized formats.
	SampleRate int `json:"sample_rate,omitempty" schema:"sample_rate,omitempty"`
	// EagerEotThreshold (0.3–0.9): triggers early end-of-turn signal before silence completes.
	EagerEotThreshold float64 `json:"eager_eot_threshold,omitempty" schema:"eager_eot_threshold,omitempty"`
	// EotThreshold (0.5–1.0, default 0.7): confidence threshold for declaring EndOfTurn.
	// Set to 1.0 to suppress native end-of-turn detection entirely and drive turn
	// endings yourself with ForceEndTurn (turns then end only on ForceEndTurn or
	// after EotTimeoutMs elapses).
	EotThreshold float64 `json:"eot_threshold,omitempty" schema:"eot_threshold,omitempty"`
	// EotTimeoutMs (500–60000, default 5000): silence duration in ms before forcing EndOfTurn.
	EotTimeoutMs int `json:"eot_timeout_ms,omitempty" schema:"eot_timeout_ms,omitempty"`
	// Keyterm provides domain-specific vocabulary hints for improved recognition.
	Keyterm []string `json:"keyterm,omitempty" schema:"keyterm,omitempty"`
	// Tag attaches tracking metadata to the request.
	Tag []string `json:"tag,omitempty" schema:"tag,omitempty"`
	// MipOptOut opts the request out of Deepgram's model improvement program.
	MipOptOut bool `json:"mip_opt_out,omitempty" schema:"mip_opt_out,omitempty"`
	// LanguageHint constrains and prioritizes language detection for the
	// multilingual model. Only valid when Model is "flux-general-multi" or one of
	// its versioned names, such as "flux-general-multi-v1.5".
	LanguageHint []string `json:"language_hint,omitempty" schema:"language_hint,omitempty"`
	// ProfanityFilter replaces recognized profanity with a non-profane word or removes it.
	ProfanityFilter bool `json:"profanity_filter,omitempty" schema:"profanity_filter,omitempty"`
	// Numerals converts written numbers to numerical format.
	Numerals bool `json:"numerals,omitempty" schema:"numerals,omitempty"`
	// Redact removes sensitive numbers from transcripts. Flux supports only the
	// FluxRedactNumbers and FluxRedactAggressiveNumbers modes.
	Redact FluxRedact `json:"redact,omitempty" schema:"redact,omitempty"`
}

// FluxRedact is a sensitive-number redaction mode supported by Flux STT.
type FluxRedact string

const (
	// FluxRedactNumbers redacts numbers from Flux STT transcripts.
	FluxRedactNumbers FluxRedact = "numbers"
	// FluxRedactAggressiveNumbers applies Flux STT's aggressive number redaction mode.
	FluxRedactAggressiveNumbers FluxRedact = "aggressive_numbers"
)

// FluxThresholds holds the turn-detection thresholds used in Configure messages
// and ConfigureSuccess responses.
type FluxThresholds struct {
	EagerEotThreshold float64 `json:"eager_eot_threshold,omitempty"`
	EotThreshold      float64 `json:"eot_threshold,omitempty"`
	EotTimeoutMs      int     `json:"eot_timeout_ms,omitempty"`
}

// FluxConfigureOptions are the parameters for a mid-session Configure control message.
// Send via WSCallback.Configure() or WSChannel.Configure() to adjust turn-detection
// behavior without reconnecting.
type FluxConfigureOptions struct {
	Thresholds *FluxThresholds `json:"thresholds,omitempty"`
	// Keyterms leaves the server setting unchanged when nil. A non-nil empty
	// slice sends an explicit empty keyterms update.
	Keyterms []string `json:"keyterms,omitempty"`
	// LanguageHints leaves the server setting unchanged when nil. A non-nil
	// empty slice sends an explicit empty language hints update.
	LanguageHints []string `json:"language_hints,omitempty"`
	// Numerals controls numeric formatting for subsequent Flux STT turns. A nil
	// value leaves the server setting unchanged; use a pointer to send false.
	Numerals *bool `json:"numerals,omitempty"`
}
