# Flux Callback Example

Streams microphone audio to the [Deepgram Flux (v2/listen)](https://developers.deepgram.com/reference/speech-to-text/listen-flux) turn-based transcription API using the **callback** pattern.

Each Flux server event triggers a method on `MyCallback`. The connection stays open until you press **ENTER**.

## Prerequisites

- Go 1.19+
- A Deepgram API key with access to the Flux endpoint
- A working microphone (ALSA/PulseAudio on Linux, Core Audio on macOS)

## Usage

```bash
export DEEPGRAM_API_KEY=<your-key>

# English-only model (default)
go run main.go

# Explicitly select the English model
go run main.go -model flux-general-en

# Multilingual model — no language hints
go run main.go -model flux-general-multi

# Multilingual model with language hints (sent as connect-time query params)
go run main.go -model flux-general-multi -language en -language es -language fr

# Pin an exact model version instead of the current default
go run main.go -model flux-general-multi-v1.5 -language en -language es

# Filter profanity, format numerals, and redact sensitive numbers at connection time
go run main.go -profanity-filter -numerals -redact aggressive_numbers

# Enable numeric formatting after the WebSocket connects
go run main.go -configure-numerals true

# Explicitly disable numeric formatting after the WebSocket connects
go run main.go -configure-numerals false
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-model` | `flux-general-en` | Flux STT model to use. Pass a bare name (`flux-general-en`, `flux-general-multi`) for the current default version, or a versioned name such as `flux-general-en-v1.5` or `flux-general-multi-v1.5` to pin an exact model. |
| `-language` | _(none)_ | Language hint BCP-47 tag (e.g. `en`, `es`, `fr`, `pt`). Repeat the flag for multiple languages. Only sent when `-model` is `flux-general-multi` or one of its versioned names (`flux-general-multi-v1.0`, `flux-general-multi-v1.5`); with any other model the example prints a notice and leaves the hints out. |
| `-profanity-filter` | `false` | Replace recognized profanity with a non-profane word or remove it. |
| `-numerals` | `false` | Convert written numbers to numerical format. |
| `-redact` | _(none)_ | Sensitive-number redaction mode: `numbers` or `aggressive_numbers`. |
| `-configure-numerals` | _(unset)_ | Sends a post-connect `Configure` message with `numerals` set to `true` or `false`. |

## Behaviour

- **Single model** (`flux-general-en` or a versioned name such as `flux-general-en-v1.5`): Transcribes English audio with server-side turn detection. The example does not send language hints.
- **Serving model**: the `Connected` handler prints each `model_info` entry the server reports, which names the model that served the stream. Older self-hosted servers do not send `model_info`, and nothing is printed then.
- **Multi model** (`flux-general-multi` or a versioned name such as `flux-general-multi-v1.5`): Transcribes multilingual audio. If `-language` flags are provided, the hints are passed as `language_hint` query parameters at connect time. The server will include the detected and hinted languages in each `EndOfTurn` event.
- **Numerals**: `FluxTranscriptionOptions.Numerals` sets the initial connection-time value. This example's `-configure-numerals` flag sends `FluxConfigureOptions.Numerals` after the WebSocket connects to update numeric formatting for subsequent turns.

## Turn Events

| Event | Description |
|-------|-------------|
| `StartOfTurn` | Server detected the start of a new speech turn |
| `Update` | Interim transcript update (speech still in progress) |
| `EagerEndOfTurn` | Early end-of-turn signal; speech may resume |
| `TurnResumed` | Speech resumed after an `EagerEndOfTurn` |
| `EndOfTurn` | Final transcript for the turn, including detected languages |
