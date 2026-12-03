> [!NOTE]
> This filing was drafted by GLM-5.3-Flash via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[2026-12-03 23:40 CET]`

## TL;DR

go-daemon and go-appkit each ship a complete sd_notify engine and a complete Accept-negotiation engine over the same primitives (coreos/go-systemd/v22 and the go-codec family), so any fix to READY/STOPPING/watchdog semantics or q-value parsing must land twice. The ask: pick one owner per engine (or extract a shared base) and have the other consume it.

## Problem

Re-verified at go-daemon HEAD `57c1b2d` and go-appkit HEAD `4ca5799` (2026-12-03). Both sd_notify engines wrap the same go-systemd package with identical counter design:

- `notify.go:68-69` (go-daemon): `func NotifyReady(logger *slog.Logger) {` / `sendNotify(logger, "READY", sd.SdNotifyReady, &notifyReadySent)`
- `notify.go:75-76` (go-daemon): `func NotifyStopping(logger *slog.Logger) {` / `sendNotify(logger, "STOPPING", sd.SdNotifyStopping, &notifyStoppingSent)`
- `systemd/hooks.go:98` (go-appkit): `sent, err := notify(notifyReady, sd.SdNotifyReady)`; `systemd/hooks.go:133`: `sent, err := notify(notifyStopping, sd.SdNotifyStopping)`; both keep watchdog at interval/2 (`systemd/hooks.go:126` vs go-daemon's WatchdogSec/2), and both keep process-global atomic counters (`notify.go:29-32` in go-daemon vs `systemd/notify.go:40-43` in go-appkit).

Both Accept-negotiation engines parse q-values over go-codec:

- `negotiation.go:73` (go-daemon): `func ResolveRequestCodec(r *http.Request, opts ...NegotiationOption) codec.Codec {`; `negotiation.go:98`: `func ResolveResponseCodec(r *http.Request, reqCodec codec.Codec, opts ...NegotiationOption) codec.Codec {`; `negotiation.go:149`: `// acceptQuality reports the highest quality value the Accept header assigns`
- `httpx/negotiate.go:35` (go-appkit): `func Negotiate(r *http.Request, offers ...string) string {`; `httpx/negotiate.go:213`: `func RequestCodec(r *http.Request) (codec.Codec, error) {`; `httpx/negotiate.go:239`: `func ResponseCodec(r *http.Request, reqCodec codec.Codec) codec.Codec {`

go-daemon's own ROADMAP pre-agreed the extraction trigger ("extracting the pure media-type ↔ codec mapping into go-codec when a second transport consumer appears"); appkit httpx is that second consumer, so the trigger has fired. The appkit variant is also ahead: it can express 406 on unsatisfiable Accept, which go-daemon's ROADMAP lists as an open question its current signature cannot.

## Minimal change

For sd_notify, pick go-daemon as the primitive owner (it carries the deferrable-READY work item) and have appkit consume it:

```go
// go-appkit/systemd/hooks.go
import daemon "github.com/LarsArtmann/go-daemon"

Start: func(context.Context) error {
    daemon.NotifyReady(cfg.logger) // single owner of READY=1 + counters
    return nil
},
```

For negotiation, extract the pure mapping into go-codec and delegate both callers:

```go
// go-codec (new): pure Accept q-value parsing + media-type ↔ codec mapping
func CodecForAccept(accept string, encodings map[string]codec.Encoding) (codec.Codec, error)
```

## Source

- https://github.com/LarsArtmann/go-service-template/tree/master/docs/review/libs — report `go-daemon.md`

💘 Generated with Crush

Assisted-by: Crush:glm-5.4
