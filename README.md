# Deepgram Go SDK

[![Discord](https://img.shields.io/badge/Discord-Deepgram-5865F2?logo=discord&logoColor=white&style=flat)](https://discord.gg/deepgram) [![Go Reference](https://pkg.go.dev/badge/github.com/deepgram/deepgram-go-sdk/v3.svg)](https://pkg.go.dev/github.com/deepgram/deepgram-go-sdk/v3) [![Contributor Covenant](https://img.shields.io/badge/Contributor%20Covenant-v2.0%20adopted-ff69b4.svg?style=flat-rounded)](./.github/CODE_OF_CONDUCT.md)

Official Go SDK for [Deepgram](https://www.deepgram.com/). Power your apps with world-class speech and Language AI models.

- [Deepgram Go SDK](#deepgram-go-sdk)
  - [Documentation](#documentation)
  - [Migrating from earlier versions](#migrating-from-earlier-versions)
    - [V1.2 to V1.3](#v12-to-v13)
    - [V1 to V2](#v1-to-v2)
    - [V2.\* to V3](#v2-to-v3)
  - [Requirements](#requirements)
  - [Installation](#installation)
  - [Getting an API Key](#getting-an-api-key)
  - [Initialization](#initialization)
  - [Pre-Recorded (Synchronous)](#pre-recorded-synchronous)
    - [Remote Files (Synchronous)](#remote-files-synchronous)
    - [Local Files (Synchronous)](#local-files-synchronous)
  - [Pre-Recorded (Asynchronous / Callbacks)](#pre-recorded-asynchronous--callbacks)
    - [Remote Files (Asynchronous)](#remote-files-asynchronous)
    - [Local Files (Asynchronous)](#local-files-asynchronous)
  - [Streaming Audio](#streaming-audio)
    - [Automatic WebSocket reconnect](#automatic-websocket-reconnect)
  - [Flux STT](#flux-stt)
  - [Voice Agent](#voice-agent)
  - [Text to Speech REST](#text-to-speech-rest)
  - [Text to Speech Streaming](#text-to-speech-streaming)
  - [Text Intelligence](#text-intelligence)
  - [Authentication](#authentication)
    - [Authentication Methods](#authentication-methods)
    - [Authentication Priority](#authentication-priority)
    - [Environment Variables](#environment-variables)
    - [OAuth-Style Workflow: API Key → Bearer Token](#oauth-style-workflow-api-key--bearer-token)
    - [Grant Token](#grant-token)
    - [Migration Guide](#migration-guide)
  - [Projects](#projects)
    - [Get Projects](#get-projects)
    - [Get Project](#get-project)
    - [Update Project](#update-project)
    - [Delete Project](#delete-project)
  - [Keys](#keys)
    - [List Keys](#list-keys)
    - [Get Key](#get-key)
    - [Create Key](#create-key)
    - [Delete Key](#delete-key)
  - [Members](#members)
    - [Get Members](#get-members)
    - [Remove Member](#remove-member)
  - [Scopes](#scopes)
    - [Get Member Scopes](#get-member-scopes)
    - [Update Scope](#update-scope)
  - [Invitations](#invitations)
    - [List Invites](#list-invites)
    - [Send Invite](#send-invite)
    - [Delete Invite](#delete-invite)
    - [Leave Project](#leave-project)
  - [Usage](#usage)
    - [Get All Requests](#get-all-requests)
    - [Get Request](#get-request)
    - [Get Fields](#get-fields)
    - [Summarize Usage](#summarize-usage)
    - [Get Usage Breakdown](#get-usage-breakdown)
  - [Billing](#billing)
    - [Get All Balances](#get-all-balances)
    - [Get Balance](#get-balance)
    - [Get Billing Breakdown](#get-billing-breakdown)
    - [Get Billing Fields](#get-billing-fields)
    - [List Purchases](#list-purchases)
  - [Models](#models)
    - [Get All Project Models](#get-all-project-models)
    - [Get Model](#get-model)
  - [Agent Configurations](#agent-configurations)
    - [List Agents](#list-agents)
    - [Get Agent](#get-agent)
    - [Create Agent](#create-agent)
    - [Update Agent Metadata](#update-agent-metadata)
    - [Delete Agent](#delete-agent)
  - [Agent Variables](#agent-variables)
    - [List Agent Variables](#list-agent-variables)
    - [Get Agent Variable](#get-agent-variable)
    - [Create Agent Variable](#create-agent-variable)
    - [Update Agent Variable](#update-agent-variable)
    - [Delete Agent Variable](#delete-agent-variable)
  - [On-Prem APIs](#on-prem-apis)
    - [List On-Prem credentials](#list-on-prem-credentials)
    - [Get On-Prem credentials](#get-on-prem-credentials)
    - [Create On-Prem credentials](#create-on-prem-credentials)
    - [Delete On-Prem credentials](#delete-on-prem-credentials)
  - [Logging](#logging)
  - [Testing](#testing)
  - [Backwards Compatibility](#backwards-compatibility)
  - [Development and Contributing](#development-and-contributing)
    - [Getting Help](#getting-help)

## Documentation

You can learn more about the Deepgram API at [developers.deepgram.com](https://developers.deepgram.com/docs).

Documentation for specifics about the structs, interfaces, and functions of this SDK can be found here: [Go SDK Documentation](https://pkg.go.dev/github.com/deepgram/deepgram-go-sdk@main)

## Migrating from earlier versions

### V1.2 to V1.3

See the [migration guide](https://developers.deepgram.com/sdks/go-sdk/v12-to-v13-migration) for more details.

### V1 to V2

The Voice Agent interfaces have been updated to use the new Voice Agent V1 API. Please refer to our [Documentation](https://developers.deepgram.com/docs/voice-agent-v1-migration) on Migration to new V1 Agent API.

### V2.\* to V3

V3 Introduced a generic object approach for Agent Providers to ease the maintenance overhead of adding new providers see this [PR](https://github.com/deepgram/deepgram-go-sdk/pull/296) for more details.

## Requirements

[Go](https://go.dev/doc/install) (version ^1.19)

## Installation

To incorporate this SDK into your project's `go.mod` file, run the following command from your repo:

```bash
go get github.com/deepgram/deepgram-go-sdk/v3
```

## Getting an API Key

🔑 To access the Deepgram API you will need a [free Deepgram API Key](https://console.deepgram.com/signup?jump=keys).

## Initialization

All of the examples below will require initializing the Deepgram client and inclusion of imports. The SDK supports **dual authentication** with both API Keys and Bearer tokens.

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    api "github.com/deepgram/deepgram-go-sdk/v3/pkg/api/listen/v1/rest"
    interfaces "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/interfaces/v1"
    client "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/listen"
)

ctx := context.Background()

// Option 1: API Key Authentication (Traditional)
c := client.NewREST("YOUR_API_KEY", &interfaces.ClientOptions{
    Host: "https://api.deepgram.com",
})

// Option 2: Bearer Token Authentication (Modern)
c := client.NewREST("", &interfaces.ClientOptions{
    Host:        "https://api.deepgram.com",
    AccessToken: "YOUR_ACCESS_TOKEN",
})

// Option 3: Environment Variables (Recommended)
// Set DEEPGRAM_API_KEY or DEEPGRAM_ACCESS_TOKEN
c := client.NewWithDefaults()
```

## Pre-Recorded (Synchronous)

### Remote Files (Synchronous)

Transcribe audio from a URL.

```go
// Define Deepgram options
options := &interfaces.PreRecordedTranscriptionOptions{
    Model:       "nova-3",
}
// Define url to use
URL := "https://dpgr.am/spacewalk.wav"
res, err := dg.FromURL(ctx, URL, options)
if err != nil {
    log.Fatalf("FromURL failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Transcript: %s\n", res.Results.Channels[0].Alternatives[0].Transcript)
```

[See our API reference for more info](https://developers.deepgram.com/reference/speech-to-text-api/listen).

### Local Files (Synchronous)

Transcribe audio from a file.

```go
// Define Deepgram options
options := &interfaces.PreRecordedTranscriptionOptions{
    Model:       "nova-3",
}
// Define file to use
filePath := "path/to/your/audio.wav"
res, err := dg.FromFile(ctx, filePath, options)
if err != nil {
    log.Fatalf("FromFile failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Transcript: %s\n", res.Results.Channels[0].Alternatives[0].Transcript)
```

[See our API reference for more info](https://developers.deepgram.com/reference/speech-to-text-api/listen).

## Pre-Recorded (Asynchronous / Callbacks)

### Remote Files (Asynchronous)

Transcribe audio from a URL with callback.

```go
// Define Deepgram options
options := &interfaces.PreRecordedTranscriptionOptions{
    Model:       "nova-3",
}
// Define URL to use
URL := "https://dpgr.am/spacewalk.wav"
callbackURL := "https://your-callback-url.com/webhook"
res, err := dg.FromURLAsync(ctx, URL, callbackURL, options)
if err != nil {
    log.Fatalf("FromURLAsync failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Request ID: %s\n", res.RequestID)
```

[See our API reference for more info](https://developers.deepgram.com/reference/speech-to-text-api/listen).

### Local Files (Asynchronous)

Transcribe audio from a file with callback.

```go
// Define Deepgram options
options := &interfaces.PreRecordedTranscriptionOptions{
    Model:       "nova-3",
}
// Define file to use and Callback URL
filePath := "path/to/your/audio.wav"
callbackURL := "https://your-callback-url.com/webhook"
res, err := dg.FromFileAsync(ctx, filePath, callbackURL, options)
if err != nil {
    log.Fatalf("FromFileAsync failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Request ID: %s\n", res.RequestID)
```

[See our API reference for more info](https://developers.deepgram.com/reference/speech-to-text-api/listen).

## Streaming Audio

Transcribe streaming audio.

```go
import (
    "context"
    "fmt"
    "os"

    interfaces "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/interfaces"
    client "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/listen"
)

// Initiate Client
client.InitWithDefault()
ctx := context.Background()

// Define Deepgram options
options := &interfaces.LiveTranscriptionOptions{
    Model: "nova-3",
}
// Create WebSocket client with default handler
dgClient, err := client.NewWSUsingChanForDemo(ctx, options)

// Define Streaming URL
const audioURL = "streaming_audio.url"

// Connect to Deepgram WebSocket
dgClient.Connect()

// Fetch audio from URL
resp, err := http.Get(audioURL)
if err != nil {
    fmt.Printf("Error fetching audio: %v\n", err)
    os.Exit(1)
}
defer resp.Body.Close()

// Stream audio data to Deepgram in background
go dgClient.Stream(bufio.NewReader(resp.Body))

// Wait for user input to exit
fmt.Println("Press ENTER to exit...")
bufio.NewScanner(os.Stdin).Scan()

// Cleanup and close connection
dgClient.Stop()
```

[See our API reference for more info](https://developers.deepgram.com/reference/speech-to-text-api/listen-streaming).

Set `DetectEntities` to receive named entity recognition results in the top-level `Entities` field of final streaming `MessageResponse` values. See the [streaming entity example](examples/speech-to-text/websocket/entities) for a callback handler that prints those results.

For an active Listen v1 WebSocket, call `Configure` with `LiveConfigureOptions` to change `keyterms` or `features` without reconnecting. Only `keyterms` require Nova-3. Listen v1 Configure does not support `language` or language hints; set `Keyterms` to a pointer to an empty slice to clear keyterms. Each update is limited to 500 keyterm tokens. Only one Configure request may be pending at a time; another request receives `ConfigureFailure` with code `CONFIGURE_ALREADY_PENDING`. See the [Configure example](examples/speech-to-text/websocket/configure) and the [Listen streaming API reference](https://developers.deepgram.com/reference/speech-to-text-api/listen-streaming).

### Automatic WebSocket reconnect

WebSocket clients reconnect only when you opt in with `ReconnectPolicy`. The policy applies to Listen v1, Flux STT, Speak, Flux TTS, and Voice Agent clients. It reconnects after unexpected transport failures, retaining the client configuration, authentication, headers, and handlers. It does not reconnect after `Stop`, context cancellation, or a normal peer close.

```go
clientOptions := &interfaces.ClientOptions{
    ReconnectPolicy: &interfaces.ReconnectPolicy{
        MaxRetries:   5,
        InitialDelay: time.Second,
        MaxDelay:     20 * time.Second,
        OnReconnect: func(event interfaces.ReconnectEvent) {
            log.Printf("reconnect %s (attempt %d): %v", event.Type, event.Attempt, event.Error)
        },
    },
}

dgClient, err := client.NewWSUsingCallback(
    ctx,
    "",
    clientOptions,
    transcriptOptions,
    nil,
)
```

`MaxRetries` defaults to three, `InitialDelay` defaults to one second, `MaxDelay` defaults to thirty seconds, and `Jitter` defaults to 20%. The callback receives `ReconnectAttempt`, `ReconnectSuccess`, and terminal `ReconnectFailure` events.

The SDK does **not** queue or replay audio, `Finalize`, `Close`, function-call results, or other application frames. A write attempted while recovery is in progress returns an error; callers own buffering and any application-level retry policy.

### Nova-3 Multilingual Prompting

For Nova-3 multilingual transcription, set `Language` to `multi` and provide the expected languages with `LanguageHint`. Hints bias language detection; they do not restrict recognition to those languages.

```go
options := &interfaces.LiveTranscriptionOptions{
    Model:        "nova-3",
    Language:     "multi",
    LanguageHint: []string{"en", "es"},
}
```

For prerecorded transcription, use the same `LanguageHint` values with `PreRecordedTranscriptionOptions`. Read `LanguagesHinted` on alternatives to see which hints the API applied. With `Utterances: true`, prerecorded utterances also include their detected `Languages`.

## Flux STT

Flux STT uses the `/v2/listen` WebSocket and separates initial connection-time options from mid-session `Configure` messages. Supply the initial numerals setting, alongside the model, encoding, sample rate, and language hints, in `FluxTranscriptionOptions` when constructing the client. Use `FluxConfigureOptions.Numerals` after `Connect` to update numeric formatting for subsequent turns; it uses a pointer so `false` is not omitted.

```go
package main

import (
    "context"
    "log"

    api "github.com/deepgram/deepgram-go-sdk/v3/pkg/api/listen/v2/websocket"
    interfaces "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/interfaces"
    listen "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/listen/v2"
)

func main() {
    ctx := context.Background()
    options := &interfaces.FluxTranscriptionOptions{
        Model:           "flux-general-en",
        Encoding:        "linear16",
        SampleRate:      16000,
        ProfanityFilter: true,
        Numerals:        true,
        Redact:          interfaces.FluxRedactAggressiveNumbers,
    }
    handler := api.NewDefaultCallbackHandler()
    dgClient, err := listen.NewWSUsingCallbackWithDefaults(ctx, options, handler)
    if err != nil {
        log.Fatal(err)
    }
    defer dgClient.Stop()
    if !dgClient.Connect() {
        log.Fatal("failed to connect")
    }

    numerals := false
    if err := dgClient.Configure(&interfaces.FluxConfigureOptions{Numerals: &numerals}); err != nil {
        log.Fatal(err)
    }
}
```

`Redact` supports only `interfaces.FluxRedactNumbers` and `interfaces.FluxRedactAggressiveNumbers` for Flux STT. `FluxConfigureOptions` updates mid-session thresholds, keyterms, language hints, and numerals. Configure-time `Numerals` uses a pointer so an explicit `false` reaches the API.

`FluxTranscriptionOptions.Numerals` sets the initial connection-time value. `FluxConfigureOptions.Numerals` updates that value after `Connect`. See the [Flux callback example](examples/speech-to-text/websocket/flux_callback) for a runnable client with `-configure-numerals true` or `-configure-numerals false`.

### Model versions

`FluxTranscriptionOptions.Model` is a plain string sent as-is. Pass a bare name (`flux-general-en`, `flux-general-multi`) to use the current default version, or a versioned name such as `flux-general-en-v1.5` or `flux-general-multi-v1.5` to pin an exact model. Keyterms (`Keyterm`) and language hints (`LanguageHint`) work the same way with a versioned name; language hints apply to `flux-general-multi` and its versioned names.

The `Connected` message can list the models serving this request in `ConnectedResponse.ModelInfo`. `ConnectedResponse` is in the `pkg/api/listen/v2/websocket/interfaces` package, which your own `FluxMessageCallback` implementation (here `MyCallback`) uses:

```go
import (
    "fmt"

    msginterfaces "github.com/deepgram/deepgram-go-sdk/v3/pkg/api/listen/v2/websocket/interfaces"
)

func (c MyCallback) Connected(cr *msginterfaces.ConnectedResponse) error {
    for _, mi := range cr.ModelInfo {
        fmt.Printf("serving model: %s (%s)\n", mi.Name, mi.UUID)
    }
    return nil
}
```

`ModelInfo` is nil when the server sends no model information.

## Voice Agent

Configure a Voice Agent using WebSocket.

```go
import (
    "context"
    "fmt"
    "os"
    "time"

    interfaces "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/interfaces"
    client "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/agent"
)

// Initialize the SDK
client.InitWithDefault()

// Create context
ctx := context.Background()

// Configure agent settings
options := &interfaces.SettingsOptions{}
options.Language = "en"
options.Agent.Think.Provider.Type = "open_ai"
options.Agent.Think.Provider.Model = "gpt-4o-mini"
options.Agent.Think.Prompt = "You are a helpful AI assistant."
options.Agent.Listen.Provider["type"] = "deepgram"
options.Agent.Listen.Provider["model"] = "nova-3"
// Set speak provider - supports both single and multiple providers for fallback
// Option 1: Single provider (backward compatible)
options.Agent.Speak = interfaces.Speak{
    Provider: map[string]interface{}{
        "type":  "deepgram",
        "model": "aura-2-thalia-en",
    },
}

// Option 2: Add fallback providers (new feature)
// Primary provider is still configured above, fallback providers are additional
options.Agent.SpeakFallback = &[]interfaces.Speak{
    {
        Provider: map[string]interface{}{
            "type":  "open_ai",
            "model": "tts-1",
            "voice": "shimmer",
        },
        Endpoint: &interfaces.Endpoint{
            URL: "https://api.openai.com/v1/audio/speech",
            Headers: map[string]interface{}{
                "authorization": "Bearer {{OPENAI_API_KEY}}",
            },
        },
    },
    {
        Provider: map[string]interface{}{
            "type":  "elevenlabs",
            "model": "eleven_turbo_v2",
            "voice": "alice",
        },
        Endpoint: &interfaces.Endpoint{
            URL: "https://api.elevenlabs.io/v1/text-to-speech",
            Headers: map[string]interface{}{
                "authorization": "Bearer {{ELEVENLABS_API_KEY}}",
            },
        },
    },
}

// Note: The system will use the primary provider first, then fallback to
// the providers in SpeakFallback if the primary fails

options.Agent.Greeting = "Hello, I'm your AI assistant."

// Create Deepgram client (uses default handler that prints to console)
dgClient, err := client.NewWSUsingChanForDemo(ctx, options)
if err != nil {
    fmt.Printf("Error creating client: %v\n", err)
    os.Exit(1)
}

// Connect to Deepgram
dgClient.Connect()

// Keep connection alive
time.Sleep(30 * time.Second)

// Cleanup
dgClient.Stop()
```

This example demonstrates:

- Setting up a WebSocket connection for Voice Agent
- Configuring the agent with speech, language, and audio settings
- Handling various agent events (speech, transcripts, audio)
- Sending audio data and keeping the connection alive

For a complete implementation, you would need to:

1. Add your audio input source (e.g., microphone)
2. Implement audio playback for the agent's responses
3. Handle function calls where `ClientSide` is true if your agent uses them. Each `FunctionCallRequest` contains a `Functions` slice; each call's `Arguments` field is JSON-encoded and can be decoded for the function implementation. Send the result with `conn.WriteJSON(FunctionCallResponse{...})`, setting `Type` to `TypeFunctionCallResponse` and using the call's `ID`, `Name`, and a `Content` string; echo `ThoughtSignature` unchanged when it is present. Implement `FunctionCallCancelledChan` to stop work and avoid replying when the server cancels a client-side call. If your handler embeds `DefaultChanHandler`, override `GetFunctionCallCancelled` too; otherwise cancellations go to the default handler, which only prints them.
4. Add proper error handling and connection management

### Runtime controls

After `SettingsApplied`, a channel-based Agent connection supports `UpdateListen`, `UpdateThink`, and `ForceEndTurn`:

- `UpdateListen` takes `*interfacesv1.Listen` and emits `ListenUpdated`. It is a partial update, but the service clears `language_hints` when they are omitted.
- `UpdateThink` takes `*interfacesv1.Think`, replaces the active Think configuration, and emits `ThinkUpdated`.
- `ForceEndTurn` takes no arguments and requires a Deepgram V2 (Flux STT) Listen provider. It has no success acknowledgement; a successful forced turn follows the usual `ConversationText` and `AgentThinking` flow. Implement optional `WarningChan` to receive `FORCE_END_TURN_UNSUPPORTED` for a non-Flux STT provider.

Custom handlers remain source-compatible. To receive the new events, additionally implement `ListenUpdatedChan`, `ThinkUpdatedChan`, and/or `WarningChan`; otherwise the router safely forwards those frames to `GetUnhandled`. This initial runtime-control surface intentionally excludes custom Think-provider pass-through messages and `History`. See the runnable text-only [`runtime_controls`](examples/agent/websocket/runtime_controls) example.

See [`examples/agent/websocket/function_call`](./examples/agent/websocket/function_call) for a runnable client-side function call.

Experimental custom Think providers can exchange arbitrary JSON with the client when `agent.think.endpoint.url` is a `wss://` endpoint; without a `wss://` custom Think endpoint the server silently ignores these messages. Use `conn.SendCustomToThinkProvider(json.RawMessage(...))` to send a JSON value and implement the optional `CustomFromThinkProviderChan` interface to receive `CustomFromThinkProviderResponse` events. This surface intentionally does not include history or other runtime controls. See [`examples/agent/websocket/custom_think_provider`](./examples/agent/websocket/custom_think_provider) for a text-only example. Do not use this experimental feature for production traffic until you have verified the provider contract in your account.

[See our API reference for more info](https://developers.deepgram.com/reference/voice-agent/voice-agent).

### Think Live

Think Live is an invite-only Early Access Voice Agent feature. It runs alongside the reasoning provider in `agent.think` and requires a project enrolled in the Think Live program. Configure it through the optional `Agent.ThinkLive` field; its provider must be Deepgram `v1`.

```go
import interfacesv1 "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/interfaces/v1"

sensitivity := 0.2
presenceCheckMaxCount := 2
frustrationMaxCount := 2

options.Agent.ThinkLive = interfacesv1.NewThinkLiveSettings()
options.Agent.ThinkLive.Provider.AgentBackchannelSensitivity = &sensitivity
options.Agent.ThinkLive.Provider.PresenceCheckMaxCount = &presenceCheckMaxCount
options.Agent.ThinkLive.Provider.FrustrationMaxCount = &frustrationMaxCount
options.Agent.ThinkLive.Provider.RestrictedTerms = []string{"human", "transfer"}
```

An explicit `0` disables agent backchannels, presence checks, or frustration events for `AgentBackchannelSensitivity`, `PresenceCheckMaxCount`, and `FrustrationMaxCount`. When presence checks are enabled, `PresenceCheckIntervalMS` must be between 1 and 60,000. Use `conn.UpdateThinkLive(options.Agent.ThinkLive)` to apply a replacement configuration mid-session; implement the optional `ThinkLiveUpdatedChan` interface to receive `ThinkLiveUpdated`. Existing channel handlers remain compatible. To receive `FrustrationDetected`, implement the optional `ThinkLiveChan` interface with `GetFrustrationDetected() []*chan *FrustrationDetectedResponse`; handlers also receive `ConversationTextResponse.ConversationalBehavior` as `default`, `backchannel`, `presence_check`, or `filler`. `conn.InjectDynamicAgentMessage("queue")` asks Think Live to generate a filler line; implement `WarningChan` to receive `DYNAMIC_FILLER_UNAVAILABLE` when it is unavailable. A custom handler that embeds `DefaultChanHandler` must override these optional methods to receive the events itself.

See [`examples/agent/websocket/think_live`](./examples/agent/websocket/think_live) for a runnable text-only session. It requires `DEEPGRAM_API_KEY` and Think Live Early Access; it does not capture or play audio.

[See our API reference for more info](https://developers.deepgram.com/reference/voice-agent/voice-agent).

## Text to Speech REST

Convert text into speech using the REST API.

```go
// Define Deepgram options
options := &interfaces.SpeakOptions{
    Model:      "aura-2-thalia-en",
}

// Convert text to speech and save to file
text := "Hello world!"
filePath := "output.wav"
res, err := dg.ToSave(ctx, filePath, text, options)
if err != nil {
    fmt.Printf("ToSave failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Audio saved to: %s\n", filePath)
```

[See our API reference for more info](https://developers.deepgram.com/reference/text-to-speech-api/speak).

## Text to Speech Streaming

Convert streaming text into speech using a WebSocket.

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    speakws "github.com/deepgram/deepgram-go-sdk/v3/pkg/api/speak/v1/websocket/interfaces"
    interfaces "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/interfaces/v1"
    speak "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/speak"
)

type flushHandler struct {
    flushed chan struct{}
    errors  chan error
}

func (h *flushHandler) Open(*speakws.OpenResponse) error       { return nil }
func (h *flushHandler) Metadata(*speakws.MetadataResponse) error { return nil }
func (h *flushHandler) Flush(*speakws.FlushedResponse) error {
    close(h.flushed)
    return nil
}
func (h *flushHandler) Clear(*speakws.ClearedResponse) error   { return nil }
func (h *flushHandler) Close(*speakws.CloseResponse) error     { return nil }
func (h *flushHandler) Warning(*speakws.WarningResponse) error { return nil }
func (h *flushHandler) Error(response *speakws.ErrorResponse) error {
    h.errors <- fmt.Errorf("Speak error: %s", response.Description)
    return nil
}
func (h *flushHandler) UnhandledEvent([]byte) error { return nil }
func (h *flushHandler) Binary([]byte) error         { return nil }

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    options := &interfaces.WSSpeakOptions{
        Model:      "aura-2-thalia-en",
        Encoding:   "linear16",
        SampleRate: 16000,
    }
    handler := &flushHandler{
        flushed: make(chan struct{}),
        errors:  make(chan error, 1),
    }

    dgClient, err := speak.NewWSUsingCallbackWithDefaults(ctx, options, handler)
    if err != nil {
        log.Fatal(err)
    }
    defer dgClient.Stop()

    if !dgClient.Connect() {
        log.Fatal("connect Speak WebSocket")
    }
    if err := dgClient.SpeakWithText("Hello, this is a text to speech example."); err != nil {
        log.Fatal(err)
    }
    if err := dgClient.Flush(); err != nil {
        log.Fatal(err)
    }
    select {
    case <-handler.flushed:
    case err := <-handler.errors:
        log.Fatal(err)
    case <-ctx.Done():
        log.Fatal(ctx.Err())
    }
}
```

Use typed helpers such as `Flush` and `Clear` when available. For a server-documented control frame that is not modeled by the SDK, pass a `json.RawMessage` to `SendControlJSON`. It validates JSON syntax; the server still validates the control frame itself.

[See our API reference for more info](https://developers.deepgram.com/reference/text-to-speech-api/speak-streaming).

## Text Intelligence

Analyze text.

```go
// Define Deepgram options
options := &interfaces.AnalyzeOptions{
    Model: "Nova-3"
    // Read options
}

// Define text file to analyze
filePath := "text_to_analyze.txt"

// Analyze text content from file
res, err := dg.FromFile(ctx, filePath, options)
if err != nil {
    fmt.Printf("FromFile failed. Err: %v\n", err)
    os.Exit(1)
}

// Display results
fmt.Printf("Analysis Results: %+v\n", res.Results)
```

[See our API reference for more info](https://developers.deepgram.com/reference/text-intelligence-api/text-read).

## Authentication

The Deepgram Go SDK supports **dual authentication** with both traditional API Keys and modern JWT Bearer tokens. This provides flexibility for different authentication workflows while maintaining 100% backward compatibility.

### Authentication Methods

#### 1. API Key Authentication (Traditional)

Use your Deepgram API Key directly:

```go
// Using API key in client options
c := client.NewREST("YOUR_API_KEY", &interfaces.ClientOptions{
    Host: "https://api.deepgram.com",
})

// Or using environment variable
// Set DEEPGRAM_API_KEY=your_api_key
c := client.NewWithDefaults()
```

#### 2. Bearer Token Authentication (Modern)

Use JWT Bearer tokens for enhanced security:

```go
// Using Bearer token in client options
c := client.NewREST("", &interfaces.ClientOptions{
    Host:        "https://api.deepgram.com",
    AccessToken: "YOUR_ACCESS_TOKEN",
})

// Or using environment variable
// Set DEEPGRAM_ACCESS_TOKEN=your_access_token
c := client.NewWithDefaults()
```

#### 3. Dynamic Authentication Switching

Switch between authentication methods at runtime:

```go
// Initialize client
c := client.NewREST("YOUR_API_KEY", &interfaces.ClientOptions{
    Host: "https://api.deepgram.com",
})

// Switch to Bearer token authentication
c.SetAccessToken("YOUR_ACCESS_TOKEN")

// Switch back to API key authentication
c.SetAPIKey("YOUR_API_KEY")

// Get current effective authentication
token, isBearer := c.GetAuthToken()
if isBearer {
    fmt.Printf("Using Bearer token: %s\n", token)
} else {
    fmt.Printf("Using API key: %s\n", token)
}
```

### Authentication Priority

When multiple authentication methods are provided, the SDK uses the following priority order:

1. **Explicit AccessToken parameter** (highest priority)
2. **Explicit APIKey parameter**
3. **DEEPGRAM_ACCESS_TOKEN environment variable**
4. **DEEPGRAM_API_KEY environment variable** (lowest priority)

```go
// Example: AccessToken takes precedence over APIKey
c := client.NewREST("fallback_api_key", &interfaces.ClientOptions{
    AccessToken: "preferred_access_token", // This will be used
    Host:        "https://api.deepgram.com",
})
```

### Environment Variables

Set your credentials using environment variables:

```bash
# API Key authentication
export DEEPGRAM_API_KEY="your_api_key"

# Bearer token authentication (takes precedence if both are set)
export DEEPGRAM_ACCESS_TOKEN="your_access_token"

# Optional: Custom host
export DEEPGRAM_HOST="https://api.deepgram.com"
```

Then initialize the client without explicit credentials:

```go
// Automatically uses environment variables based on priority
c := client.NewWithDefaults()
```

### OAuth-Style Workflow: API Key → Bearer Token

The SDK supports a complete OAuth-style authentication workflow where you use an API key to obtain a Bearer token, then use that token for subsequent requests:

```go
import (
    "context"

    authAPI "github.com/deepgram/deepgram-go-sdk/v3/pkg/api/auth/v1"
    authClient "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/auth"
    interfaces "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/interfaces/v1"
    listenClient "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/listen"
)

func main() {
    ctx := context.Background()

    // Step 1: Use API Key to get Bearer token
    authOptions := &interfaces.ClientOptions{
        APIKey: "YOUR_API_KEY",
    }

    authClient := authClient.NewWithOptions(authOptions)
    tokenResponse, err := authClient.GrantToken(ctx, &authAPI.GrantTokenRequest{})
    if err != nil {
        log.Fatal("Failed to get token:", err)
    }

    // Step 2: Use Bearer token for API calls
    clientOptions := &interfaces.ClientOptions{
        AccessToken: tokenResponse.AccessToken, // Bearer token
    }

    listenClient := listenClient.NewRESTWithOptions(clientOptions)

    // Step 3: Make API calls with Bearer authentication
    result, err := listenClient.FromURL(ctx, "https://dpgr.am/spacewalk.wav", &interfaces.PreRecordedTranscriptionOptions{
        Model: "nova-3",
    })
    if err != nil {
        log.Fatal("Transcription failed:", err)
    }

    fmt.Printf("Transcript: %s\n", result.Results.Channels[0].Alternatives[0].Transcript)
}
```

### Grant Token

Creates a temporary token with a 30-second TTL using your API key:

```go
// Grant token using API key
res, err := dg.GrantToken(ctx)
if err != nil {
    fmt.Printf("GrantToken failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Access Token: %s\n", res.AccessToken)
fmt.Printf("Expires In: %d seconds\n", res.ExpiresIn)
```

The generated token can then be used for Bearer authentication:

```go
// Use the granted token for Bearer authentication
clientOptions := &interfaces.ClientOptions{
    AccessToken: res.AccessToken,
}
dgClient := client.NewRESTWithOptions(clientOptions)
```

### Migration Guide

**Existing code continues to work unchanged!** No migration is required for current implementations.

**To adopt Bearer tokens:**

```go
// Old way (still works)
c := client.NewREST("YOUR_API_KEY", &interfaces.ClientOptions{})

// New way with Bearer token
c := client.NewREST("", &interfaces.ClientOptions{
    AccessToken: "YOUR_ACCESS_TOKEN",
})

// Best practice: Use environment variables
// Set DEEPGRAM_ACCESS_TOKEN or DEEPGRAM_API_KEY
c := client.NewWithDefaults()
```

[See our API reference for more info](https://developers.deepgram.com/reference/token-based-auth-api/grant-token).

## Projects

### Get Projects

Returns all projects accessible by the API key.

```go
// Get all projects
res, err := dg.ListProjects(ctx)
if err != nil {
    fmt.Printf("ListProjects failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Projects: %+v\n", res.Projects)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/projects/list).

### Get Project

Retrieves a specific project based on the provided project_id.

```go
// Get specific project
res, err := dg.GetProject(ctx, myProjectId)
if err != nil {
    fmt.Printf("GetProject failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Project: %+v\n", res.Project)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/projects/get).

### Update Project

Update a project.

```go
// Update project
options := &interfaces.ProjectUpdateRequest{
    Name: "Updated Project Name",
}
res, err := dg.UpdateProject(ctx, myProjectId, options)
if err != nil {
    fmt.Printf("UpdateProject failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Update result: %s\n", res.Message)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/projects/update).

### Delete Project

Delete a project.

```go
// Delete project
res, err := dg.DeleteProject(ctx, myProjectId)
if err != nil {
    fmt.Printf("DeleteProject failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Delete result: %s\n", res.Message)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/projects/delete).

## Keys

### List Keys

Retrieves all keys associated with the provided project_id.

```go
// List all keys
res, err := dg.ListKeys(ctx, myProjectId)
if err != nil {
    fmt.Printf("ListKeys failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Keys: %+v\n", res.APIKeys)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/keys/list)

### Get Key

Retrieves a specific key associated with the provided project_id.

```go
// Get specific key
res, err := dg.GetKey(ctx, myProjectId, myKeyId)
if err != nil {
    fmt.Printf("GetKey failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Key: %+v\n", res.APIKey)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/keys/get)

### Create Key

Creates an API key with the provided scopes.

```go
// Create new key
options := &interfaces.KeyCreateRequest{
    Comment: "My API Key",
    Scopes:  []string{"admin"},
}
res, err := dg.CreateKey(ctx, myProjectId, options)
if err != nil {
    fmt.Printf("CreateKey failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Created key: %s\n", res.APIKeyID)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/keys/create)

### Delete Key

Deletes a specific key associated with the provided project_id.

```go
// Delete key
res, err := dg.DeleteKey(ctx, myProjectId, myKeyId)
if err != nil {
    fmt.Printf("DeleteKey failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Delete result: %s\n", res.Message)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/keys/delete)

## Members

### Get Members

Retrieves account objects for all of the accounts in the specified project_id.

```go
// List all members
res, err := dg.ListMembers(ctx, myProjectId)
if err != nil {
    fmt.Printf("ListMembers failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Members: %+v\n", res.Members)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/members/list).

### Remove Member

Removes member account for specified member_id.

```go
// Remove member
res, err := dg.RemoveMember(ctx, myProjectId, memberId)
    if err != nil {
    fmt.Printf("RemoveMember failed. Err: %v\n", err)
        os.Exit(1)
    }

fmt.Printf("Remove result: %s\n", res.Message)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/members/delete).

## Scopes

### Get Member Scopes

Retrieves scopes of the specified member in the specified project.

```go
// Get member scopes
res, err := dg.GetMemberScopes(ctx, myProjectId, memberId)
if err != nil {
    fmt.Printf("GetMemberScopes failed. Err: %v\n", err)
        os.Exit(1)
    }

fmt.Printf("Scopes: %+v\n", res.Scopes)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/scopes/list).

### Update Scope

Updates the scope for the specified member in the specified project.

```go
// Update member scope
options := &interfaces.ScopeUpdateRequest{
    Scope: "admin",
}
res, err := dg.UpdateMemberScopes(ctx, myProjectId, memberId, options)
if err != nil {
    fmt.Printf("UpdateMemberScopes failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Update result: %s\n", res.Message)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/scopes/update).

## Invitations

### List Invites

Retrieves all invitations associated with the provided project_id.

```go
// List all invitations
res, err := dg.ListInvitations(ctx, myProjectId)
if err != nil {
    fmt.Printf("ListInvitations failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Invitations: %+v\n", res.Invites)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/invitations/list).

### Send Invite

Sends an invitation to the provided email address.

```go
// Send invitation
options := &interfaces.InvitationCreateRequest{
    Email: "user@example.com",
    Scope: "admin",
}
res, err := dg.SendInvitation(ctx, myProjectId, options)
if err != nil {
    fmt.Printf("SendInvitation failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Invitation sent: %s\n", res.Message)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/invitations/create).

### Delete Invite

Removes the specified invitation from the project.

```go
// Delete invitation
res, err := dg.DeleteInvitation(ctx, myProjectId, email)
if err != nil {
    fmt.Printf("DeleteInvitation failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Delete result: %s\n", res.Message)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/invitations/delete).

### Leave Project

```go
// Leave project
res, err := dg.LeaveProject(ctx, myProjectId)
if err != nil {
    fmt.Printf("LeaveProject failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Leave result: %s\n", res.Message)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/invitations/leave).

## Usage

### Get All Requests

Retrieves all requests associated with the provided project_id based on the provided options.

```go
// Get all requests
res, err := dg.GetUsageRequests(ctx, myProjectId)
if err != nil {
    fmt.Printf("GetUsageRequests failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Requests: %+v\n", res.Requests)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/usage/list-requests).

### Get Request

Retrieves a specific request associated with the provided project_id

```go
// Get specific request
res, err := dg.GetUsageRequest(ctx, myProjectId, requestId)
if err != nil {
    fmt.Printf("GetUsageRequest failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Request: %+v\n", res.Request)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/usage/get-request).

### Get Fields

Lists the features, models, tags, languages, and processing method used for requests in the specified project.

```go
// Get usage fields
res, err := dg.GetUsageFields(ctx, myProjectId)
if err != nil {
    fmt.Printf("GetUsageFields failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Fields: %+v\n", res.Fields)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/usage/list-fields).

### Summarize Usage

`Deprecated` Retrieves the usage for a specific project. Use Get Project Usage Breakdown for a more comprehensive usage summary.

```go
// Get usage summary
res, err := dg.GetUsageSummary(ctx, myProjectId)
if err != nil {
    fmt.Printf("GetUsageSummary failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Usage summary: %+v\n", res.Usage)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/usage/get).

### Get Usage Breakdown

Retrieves grouped project usage. Boolean feature filters use pointers so `false` is sent as an explicit exclusion rather than omitted.

The reporting examples below assume a Management client and project ID initialized as follows:

```go
import (
    "context"
    "fmt"
    "log"
    "os"

    manageapi "github.com/deepgram/deepgram-go-sdk/v3/pkg/api/manage/v1"
    interfaces "github.com/deepgram/deepgram-go-sdk/v3/pkg/api/manage/v1/interfaces"
    manage "github.com/deepgram/deepgram-go-sdk/v3/pkg/client/manage"
)

ctx := context.Background()
mgClient := manageapi.New(manage.NewWithDefaults())
myProjectID := os.Getenv("DEEPGRAM_PROJECT_ID")
if myProjectID == "" {
    log.Fatal("DEEPGRAM_PROJECT_ID is required")
}
```

```go
excludeDiarization := false
res, err := mgClient.GetUsageBreakdown(ctx, myProjectID, &interfaces.UsageBreakdownRequest{
    Grouping: interfaces.UsageBreakdownGroupingEndpoint,
    Diarize:  &excludeDiarization,
})
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Usage: %+v\n", res.Results)
```

[See the Management API reference](https://developers.deepgram.com/openapi.yaml).

## Billing

### Get All Balances

Retrieves the list of balance info for the specified project.

```go
// Get all balances
res, err := dg.GetBalances(ctx, myProjectId)
if err != nil {
    fmt.Printf("GetBalances failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Balances: %+v\n", res.Balances)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/balances/list).

### Get Balance

Retrieves the balance info for the specified project and balance_id.

```go
// Get specific balance
res, err := dg.GetBalance(ctx, myProjectId, balanceId)
if err != nil {
    fmt.Printf("GetBalance failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Balance: %+v\n", res.Balance)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/balances/get).

### Get Billing Breakdown

Retrieves project billing grouped by one or more dimensions. Reporting endpoints are project-scoped and use the configured API key's access to the specified project.

```go
res, err := mgClient.GetBillingBreakdown(ctx, myProjectID, &interfaces.BillingBreakdownRequest{
    Grouping: []interfaces.BillingBreakdownGrouping{
        interfaces.BillingBreakdownGroupingLineItem,
    },
})
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Billing: %+v\n", res.Results)
```

### Get Billing Fields

Lists the accessors, deployments, tags, and line items available as billing-breakdown filters during a reporting period.

```go
res, err := mgClient.GetBillingFields(ctx, myProjectID, &interfaces.BillingFieldsRequest{
    Start: "2026-01-01",
    End:   "2026-01-31",
})
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Line items: %+v\n", res.LineItems)
```

### List Purchases

Lists the original purchased amount on project order transactions.

```go
res, err := mgClient.ListPurchases(ctx, myProjectID, &interfaces.PurchasesRequest{Limit: 100})
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Purchases: %+v\n", res.Orders)
```

[See the Management API reference](https://developers.deepgram.com/openapi.yaml).

## Models

### Get All Project Models

Retrieves all models available for a given project.

```go
// Get all project models
res, err := dg.GetProjectModels(ctx, myProjectId)
if err != nil {
    fmt.Printf("GetProjectModels failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Models: %+v\n", res)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/projects/list-models).

### Get Model

Retrieves details of a specific model.

```go
// Get specific model
res, err := dg.GetProjectModel(ctx, myProjectId, modelId)
    if err != nil {
    fmt.Printf("GetProjectModel failed. Err: %v\n", err)
        os.Exit(1)
    }

fmt.Printf("Model: %+v\n", res.Model)
```

[See our API reference for more info](https://developers.deepgram.com/reference/management-api/projects/get-model).

## Agent Configurations

### List Agents

Retrieves all reusable agent configurations for the provided project_id. The API answers with a bare JSON array, which the SDK decodes into `res.Agents`. Configurations are returned in their uninterpolated form, so `DG_<VARIABLE_NAME>` placeholders appear as-is rather than with their substituted values.

```go
// List agent configurations
res, err := dg.ListAgents(ctx, myProjectId)
if err != nil {
    fmt.Printf("ListAgents failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Agents: %+v\n", res.Agents)
```

[See our API reference for more info](https://developers.deepgram.com/reference/voice-agent/agent-configurations/list-agent-configurations).

### Get Agent

Retrieves a specific agent configuration, also in its uninterpolated form.

```go
// Get specific agent configuration
res, err := dg.GetAgent(ctx, myProjectId, agentId)
if err != nil {
    fmt.Printf("GetAgent failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Agent: %s, Config: %s\n", res.AgentID, res.Config)
```

`res.Config` is the JSON **string** that was stored, echoed back verbatim, so it round-trips symmetrically with `AgentCreateRequest.Config`.

[See our API reference for more info](https://developers.deepgram.com/reference/voice-agent/agent-configurations/get-agent-configuration).

### Create Agent

Creates a reusable agent configuration and returns the `agent_uuid` you can pass in place of the full agent object on a Voice Agent connection. `Config` is a JSON **string** holding the `agent` block of a Settings message, not a nested object, and template variables are referenced bare (unquoted) inside it. The response carries the new UUID and nothing else, so only `res.AgentID` is populated.

```go
// Create agent configuration
options := &interfaces.AgentCreateRequest{
    Config: `{
        "listen": {"provider": {"type": "deepgram", "model": "nova-3"}},
        "think": {
            "provider": {"type": "open_ai", "model": "gpt-4o-mini"},
            "prompt": DG_EXAMPLE_ROLE
        },
        "speak": {"provider": {"type": "deepgram", "model": "aura-2-thalia-en"}}
    }`,
    Metadata: map[string]interface{}{"created_by": "go-sdk"},
}
res, err := dg.CreateAgent(ctx, myProjectId, options)
if err != nil {
    fmt.Printf("CreateAgent failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Created agent: %s\n", res.AgentID)
```

[See our API reference for more info](https://developers.deepgram.com/reference/voice-agent/agent-configurations/create-agent-configuration).

### Update Agent Metadata

Updates the metadata associated with an agent configuration. The config itself is immutable, so this request is metadata-only. To change a configuration, create a new agent and migrate traffic to its UUID. Metadata values are arbitrary JSON, not just strings. **This request replaces the entire metadata object: any key you omit is deleted, silently and with a `200`.** Call `GetAgent` first and resend every key you mean to keep. The API answers with an empty body, so the call returns only an `error`; read the stored metadata back with `GetAgent`.

```go
// Update agent metadata
options := &interfaces.AgentMetadataUpdateRequest{
    Metadata: map[string]interface{}{"created_by": "go-sdk", "env": "production", "revision": 2},
}
if err := dg.UpdateAgentMetadata(ctx, myProjectId, agentId, options); err != nil {
    fmt.Printf("UpdateAgentMetadata failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Updated metadata for agent %s\n", agentId)
```

[See our API reference for more info](https://developers.deepgram.com/reference/voice-agent/agent-configurations/update-agent-metadata).

### Delete Agent

Removes the specified agent configuration from the project. Live sessions that still reference the UUID will fail, so migrate them before deleting. The API answers with an empty body, so the call returns only an `error`.

```go
// Delete agent configuration
err := dg.DeleteAgent(ctx, myProjectId, agentId)
if err != nil {
    fmt.Printf("DeleteAgent failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Deleted agent %s\n", agentId)
```

[See our API reference for more info](https://developers.deepgram.com/reference/voice-agent/agent-configurations/delete-agent-configuration).

## Agent Variables

### List Agent Variables

Retrieves all agent template variables associated with the provided project_id. As with agent configurations, the API answers with a bare JSON array, which the SDK decodes into `res.Variables`.

```go
// List agent variables
res, err := dg.ListAgentVariables(ctx, myProjectId)
if err != nil {
    fmt.Printf("ListAgentVariables failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Variables: %+v\n", res.Variables)
```

[See our API reference for more info](https://developers.deepgram.com/reference/voice-agent/agent-variables/list-agent-variables).

### Get Agent Variable

Retrieves a specific agent template variable.

```go
// Get specific agent variable
res, err := dg.GetAgentVariable(ctx, myProjectId, variableId)
if err != nil {
    fmt.Printf("GetAgentVariable failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Variable: %s = %v\n", res.Key, res.Value)
```

[See our API reference for more info](https://developers.deepgram.com/reference/voice-agent/agent-variables/get-agent-variable).

### Create Agent Variable

Creates an agent template variable. `Key` follows the `DG_<VARIABLE_NAME>` naming format, and `Value` can be any valid JSON type (string, number, boolean, object, or array), because a variable substitutes a whole JSON value in the config. `is_sensitive` is optional and defaults to `false`, which is also the only value the API accepts today; the SDK sends it explicitly, so leave `IsSensitive` at its zero value. The response carries the new UUID and nothing else, so only `res.VariableID` is populated.

```go
// Create agent variable
options := &interfaces.AgentVariableCreateRequest{
    Key:   "DG_EXAMPLE_ROLE",
    Value: "a helpful weather assistant",
}
res, err := dg.CreateAgentVariable(ctx, myProjectId, options)
if err != nil {
    fmt.Printf("CreateAgentVariable failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Created variable: %s\n", res.VariableID)
```

[See our API reference for more info](https://developers.deepgram.com/reference/voice-agent/agent-variables/create-agent-variable).

### Update Agent Variable

Updates the value of an existing agent template variable with a `PATCH`. The new value can be any valid JSON type. The API answers with an empty body, so the call returns only an `error`; read the stored value back with `GetAgentVariable`.

```go
// Update agent variable
options := &interfaces.AgentVariableUpdateRequest{
    Value: "a concise weather assistant",
}
if err := dg.UpdateAgentVariable(ctx, myProjectId, variableId, options); err != nil {
    fmt.Printf("UpdateAgentVariable failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Updated variable %s\n", variableId)
```

[See our API reference for more info](https://developers.deepgram.com/reference/voice-agent/agent-variables/update-agent-variable).

### Delete Agent Variable

Removes the specified agent template variable from the project. As with agent deletion, the API answers with an empty body, so the call returns only an `error`.

```go
// Delete agent variable
err := dg.DeleteAgentVariable(ctx, myProjectId, variableId)
if err != nil {
    fmt.Printf("DeleteAgentVariable failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Deleted variable %s\n", variableId)
```

[See our API reference for more info](https://developers.deepgram.com/reference/voice-agent/agent-variables/delete-agent-variable).

## On-Prem APIs

### List On-Prem credentials

Lists sets of distribution credentials for the specified project.

```go
// List on-prem credentials
res, err := dg.ListSelfhostedCredentials(ctx, projectId)
if err != nil {
    fmt.Printf("ListSelfhostedCredentials failed. Err: %v\n", err)
        os.Exit(1)
    }

fmt.Printf("Credentials: %+v\n", res.Credentials)
```

[See our API reference for more info](https://developers.deepgram.com/reference/self-hosted-api/list-credentials).

### Get On-Prem credentials

Returns a set of distribution credentials for the specified project.

```go
// Get specific on-prem credentials
res, err := dg.GetSelfhostedCredentials(ctx, projectId, distributionCredentialsId)
if err != nil {
    fmt.Printf("GetSelfhostedCredentials failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Credentials: %+v\n", res.Credentials)
```

[See our API reference for more info](https://developers.deepgram.com/reference/self-hosted-api/get-credentials).

### Create On-Prem credentials

Creates a set of distribution credentials for the specified project.

```go
// Create on-prem credentials
options := &interfaces.SelfhostedCredentialsCreateRequest{
    Comment: "My on-prem credentials",
}
res, err := dg.CreateSelfhostedCredentials(ctx, projectId, options)
if err != nil {
    fmt.Printf("CreateSelfhostedCredentials failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Created credentials: %s\n", res.CredentialsID)
```

[See our API reference for more info](https://developers.deepgram.com/reference/self-hosted-api/create-credentials).

### Delete On-Prem credentials

Deletes a set of distribution credentials for the specified project.

```go
// Delete on-prem credentials
res, err := dg.DeleteSelfhostedCredentials(ctx, projectId, distributionCredentialId)
if err != nil {
    fmt.Printf("DeleteSelfhostedCredentials failed. Err: %v\n", err)
    os.Exit(1)
}

fmt.Printf("Delete result: %s\n", res.Message)
```

[See our API reference for more info](https://developers.deepgram.com/reference/self-hosted-api/delete-credentials).

## Logging

This SDK provides logging as a means to troubleshoot and debug issues encountered. By default, this SDK will enable `Information` level messages and higher (ie `Warning`, `Error`, etc) when you initialize the library as follows:

```go
client.InitWithDefault();
```

To increase the logging output/verbosity for debug or troubleshooting purposes, you can set the `TRACE` level but using this code:

```go
// init library
client.Init(client.InitLib{
    LogLevel: client.LogLevelTrace,
})
```

## Testing

There are several test folders in [/tests](./tests/) you can run:

- unit_test/ - Unit tests
- daily_test/ - Integration/daily tests
- edge_cases/ - Edge case testing
- response_data/ - Test data
- utils/ - Test utilities

To run the tests, you can use the following commands:

Run specific tests in a directory:

```bash
go test filename
```

## Backwards Compatibility

We follow semantic versioning (semver) to ensure a smooth upgrade experience. Within a major version (like `3.*`), we will maintain backward compatibility so your code will continue to work without breaking changes. When we release a new major version (like moving from `2.*` to `3.*`), we may introduce breaking changes to improve the SDK. We'll always document these changes clearly in our release notes to help you upgrade smoothly.

Older SDK versions will receive Priority 1 (P1) bug support only. Security issues, both in our code and dependencies, are promptly addressed. Significant bugs without clear workarounds are also given priority attention.

## Development and Contributing

Interested in contributing? We ❤️ pull requests!

To make sure our community is safe for all, be sure to review and agree to our [Code of Conduct](https://github.com/deepgram/deepgram-go-sdk/blob/main/.github/CODE_OF_CONDUCT.md). Then see the [Contribution](https://github.com/deepgram/deepgram-go-sdk/blob/main/.github/CONTRIBUTING.md) guidelines for more information.

### Getting Help

We love to hear from you so if you have questions, comments or find a bug in the
project, let us know! You can either:

- [Open an issue in this repository](https://github.com/deepgram/deepgram-go-sdk/issues/new)
- [Join the Deepgram Github Discussions Community](https://github.com/orgs/deepgram/discussions)
- [Join the Deepgram Discord Community](https://discord.gg/xWRaCDBtW4)
