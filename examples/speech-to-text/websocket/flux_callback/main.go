// Copyright 2024 Deepgram SDK contributors. All Rights Reserved.
// Use of this source code is governed by a MIT license that can be found in the LICENSE file.
// SPDX-License-Identifier: MIT

// Package main demonstrates using the Deepgram Flux (v2/listen) WebSocket API
// with the callback-based client. Flux is a turn-based audio transcription API
// that uses server-side turn detection.
//
// Run:
//
//	DEEPGRAM_API_KEY=<your-key> go run main.go -model flux-general-en
//	DEEPGRAM_API_KEY=<your-key> go run main.go -model flux-general-multi -language en -language es
//	// Format and redact transcripts at connection time.
//	DEEPGRAM_API_KEY=<your-key> go run main.go -profanity-filter -numerals -redact aggressive_numbers
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	api "github.com/deepgram/deepgram-go-sdk/v3/pkg/api/listen/v2/websocket/interfaces"
	microphone "github.com/deepgram/deepgram-go-sdk/v3/pkg/audio/microphone"
	interfaces "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/interfaces"
	listen "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/listen"
	client "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/listen/v2"
)

// languageFlags is a custom flag type that accumulates multiple -language values.
type languageFlags []string

func (l *languageFlags) String() string { return strings.Join(*l, ",") }
func (l *languageFlags) Set(v string) error {
	for _, existing := range *l {
		if existing == v {
			return nil
		}
	}
	*l = append(*l, v)
	return nil
}

var (
	model             string
	languageHints     languageFlags
	profanityFilter   bool
	numerals          bool
	redact            string
	configureNumerals string
)

// multilingualModels lists the exact model names that accept language hints:
// the bare multilingual name and its published versions. Compare whole names
// rather than a prefix so an unrelated model name never picks up hints.
var multilingualModels = map[string]bool{
	"flux-general-multi":      true,
	"flux-general-multi-v1.0": true,
	"flux-general-multi-v1.5": true,
}

func init() {
	flag.StringVar(&model, "model", "flux-general-en", "Flux STT model: a bare name (flux-general-en, flux-general-multi) or a versioned name (for example flux-general-multi-v1.5)")
	flag.Var(&languageHints, "language", "Language hint (repeat for multiple, e.g. -language en -language es); only applied with a multilingual model")
	flag.BoolVar(&profanityFilter, "profanity-filter", false, "Filter recognized profanity")
	flag.BoolVar(&numerals, "numerals", false, "Format written numbers as numerals")
	flag.StringVar(&redact, "redact", "", "Redact sensitive numbers: numbers or aggressive_numbers")
	flag.StringVar(&configureNumerals, "configure-numerals", "", "Update numeric formatting after connection (true or false)")
}

// MyCallback implements api.FluxMessageCallback to handle all Flux server events.
type MyCallback struct {
	configureSuccess chan struct{}
	configureFailure chan *api.ConfigureFailureResponse
}

func (c MyCallback) Open(or *api.OpenResponse) error {
	fmt.Printf("\n[Open] WebSocket connection established\n")
	return nil
}

func (c MyCallback) Connected(cr *api.ConnectedResponse) error {
	fmt.Printf("\n[Connected] Flux STT session ready\n")
	for _, mi := range cr.ModelInfo {
		fmt.Printf("  serving model: %s (%s)\n", mi.Name, mi.UUID)
	}
	fmt.Printf("  request_id:  %s\n", cr.RequestID)
	fmt.Printf("  sequence_id: %d\n\n", cr.SequenceID)
	return nil
}

func (c MyCallback) TurnInfo(tr *api.TurnInfoResponse) error {
	switch tr.EventType {
	case api.TurnEventStartOfTurn:
		fmt.Printf("[Turn %d] StartOfTurn\n", tr.TurnIndex)

	case api.TurnEventUpdate:
		sentence := strings.TrimSpace(tr.Transcript)
		if sentence != "" {
			fmt.Printf("[Turn %d] Interim: %s\n", tr.TurnIndex, sentence)
		}

	case api.TurnEventEagerEndOfTurn:
		fmt.Printf("[Turn %d] EagerEndOfTurn: %s\n", tr.TurnIndex, strings.TrimSpace(tr.Transcript))

	case api.TurnEventTurnResumed:
		fmt.Printf("[Turn %d] TurnResumed (speech continued)\n", tr.TurnIndex)

	case api.TurnEventEndOfTurn:
		fmt.Printf("[Turn %d] FINAL: %s\n", tr.TurnIndex, strings.TrimSpace(tr.Transcript))
		if len(tr.Languages) > 0 {
			fmt.Printf("  detected languages:  %s\n", strings.Join(tr.Languages, ", "))
		}
		if len(tr.LanguagesHinted) > 0 {
			fmt.Printf("  hinted languages:    %s\n", strings.Join(tr.LanguagesHinted, ", "))
		}
		fmt.Println()
	}
	return nil
}

func (c *MyCallback) ConfigureSuccess(cs *api.ConfigureSuccessResponse) error {
	fmt.Printf("\n[ConfigureSuccess] Mid-session config accepted\n")
	select {
	case c.configureSuccess <- struct{}{}:
	default:
	}
	return nil
}

func (c *MyCallback) ConfigureFailure(cf *api.ConfigureFailureResponse) error {
	fmt.Printf("\n[ConfigureFailure] request_id=%s sequence_id=%d\n", cf.RequestID, cf.SequenceID)
	select {
	case c.configureFailure <- cf:
	default:
	}
	return nil
}

func (c MyCallback) FatalError(fe *api.FatalErrorResponse) error {
	fmt.Printf("\n[FatalError] code=%s description=%s\n", fe.Code, fe.Description)
	return nil
}

func (c MyCallback) Close(cr *api.CloseResponse) error {
	fmt.Printf("\n[Close] WebSocket connection closed\n")
	return nil
}

func (c MyCallback) Error(er *api.ErrorResponse) error {
	fmt.Printf("\n[Error] type=%s message=%s description=%s\n", er.ErrCode, er.ErrMsg, er.Description)
	return nil
}

func (c MyCallback) UnhandledEvent(byData []byte) error {
	fmt.Printf("\n[UnhandledEvent] %s\n", string(byData))
	return nil
}

func main() {
	flag.Parse()
	var configuredNumerals *bool
	if configureNumerals != "" {
		value, err := strconv.ParseBool(configureNumerals)
		if err != nil {
			fmt.Printf("ERROR: -configure-numerals must be true or false: %v\n", err)
			os.Exit(2)
		}
		configuredNumerals = &value
	}

	microphone.Initialize()

	fmt.Print("\n\nFlux (v2/listen) callback example — press ENTER to exit\n\n")

	listen.Init(listen.InitLib{
		LogLevel: listen.LogLevelDefault,
	})

	ctx := context.Background()

	cOptions := &interfaces.ClientOptionsV2{
		EnableKeepAlive: true,
	}

	tOptions := &interfaces.FluxTranscriptionOptions{
		Model:             model,
		Encoding:          "linear16",
		SampleRate:        16000,
		EagerEotThreshold: 0.3,
		ProfanityFilter:   profanityFilter,
		Numerals:          numerals,
		Redact:            interfaces.FluxRedact(redact),
	}

	if len(languageHints) > 0 {
		if multilingualModels[model] {
			fmt.Printf("Using language hints: %s\n", strings.Join(languageHints, ", "))
			tOptions.LanguageHint = languageHints
		} else {
			fmt.Printf("Ignoring language hints: %q is not in this example's list of multilingual models\n", model)
		}
	}

	callback := &MyCallback{
		configureSuccess: make(chan struct{}, 1),
		configureFailure: make(chan *api.ConfigureFailureResponse, 1),
	}

	dgClient, err := client.NewWSUsingCallback(ctx, "", cOptions, tOptions, callback)
	if err != nil {
		fmt.Printf("ERROR creating Flux client: %v\n", err)
		return
	}

	if !dgClient.Connect() {
		fmt.Println("ERROR: failed to connect to Deepgram Flux endpoint")
		os.Exit(1)
	}
	if configuredNumerals != nil {
		if err := dgClient.Configure(&interfaces.FluxConfigureOptions{Numerals: configuredNumerals}); err != nil {
			fmt.Printf("ERROR: configuring numerals: %v\n", err)
			dgClient.Stop()
			microphone.Teardown()
			os.Exit(1)
		}
		select {
		case <-callback.configureSuccess:
		case failure := <-callback.configureFailure:
			fmt.Printf("ERROR: Configure rejected: request_id=%s sequence_id=%d\n", failure.RequestID, failure.SequenceID)
			dgClient.Stop()
			microphone.Teardown()
			os.Exit(1)
		case <-time.After(10 * time.Second):
			fmt.Println("ERROR: timed out waiting for Configure response")
			dgClient.Stop()
			microphone.Teardown()
			os.Exit(1)
		}
	}

	mic, err := microphone.New(microphone.AudioConfig{
		InputChannels: 1,
		SamplingRate:  16000,
	})
	if err != nil {
		fmt.Printf("ERROR initializing microphone: %v\n", err)
		os.Exit(1)
	}

	if err = mic.Start(); err != nil {
		fmt.Printf("ERROR starting microphone: %v\n", err)
		os.Exit(1)
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		mic.Stream(dgClient)
	}()

	input := bufio.NewScanner(os.Stdin)
	input.Scan()

	if err = mic.Stop(); err != nil {
		fmt.Printf("ERROR stopping microphone: %v\n", err)
	}
	wg.Wait()

	microphone.Teardown()
	dgClient.Stop()

	fmt.Printf("\nProgram exiting...\n")
}
