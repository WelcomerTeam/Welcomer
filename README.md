# Welcomer
The welcomer discord bot! This repository contains all the inner workings

## Tracing

The backend and interactions services support OpenTelemetry tracing. Tracing is
disabled by default; enable OTLP export with `OTEL_TRACES_EXPORTER=otlp` or an
`OTEL_EXPORTER_OTLP_ENDPOINT` (or `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT`). The
default OTLP transport is gRPC; set `OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf`
for HTTP. Standard OTLP endpoint, authentication, TLS, sampling, and resource
environment variables are supported. The default service names are
`welcomer-backend` and `welcomer-interactions`; `OTEL_SERVICE_NAME` overrides
them. Set `OTEL_SDK_DISABLED=true` or `OTEL_TRACES_EXPORTER=none` to disable
export.

When tracing is enabled, the backend records and exports all spans so sampling
can happen after requests finish. The interactions service uses Go-side
trace-ID ratio sampling, defaulting to 50% in its container image; set
`WELCOMER_TRACE_SAMPLE_PERCENT` to a value from 0 to 100 to change it. Head
sampling happens before export, so the collector cannot inspect dropped traces
(including errors). To use collector tail sampling for interactions instead,
switch it to `SetupForTailSampling`. `OTEL_TRACES_SAMPLER` does not configure
sampling for these services. Enabling tracing does not guarantee delivery if
export fails.

Server spans include the route, method, response status, and, when available,
`discord.user.id` and `discord.guild.id`. Interaction command spans also include
`discord.command` with subcommand names, but not argument values. User and
guild IDs are personal data; configure access and retention in the collector
accordingly. Interaction metadata is omitted for rejected requests and payloads
larger than 1 MiB. Request bodies, query strings, and credentials are not
exported. The current Subway dependency does not propagate HTTP request context
to interaction handlers, so the interaction server span covers execution but
handler-created child spans cannot currently inherit it. Subway can return HTTP
204 for a failed command, so the server span's HTTP status alone does not
reliably indicate command success. On SIGINT or SIGTERM, both services wait
briefly for active requests and flush queued spans before exiting. HTTP
responses with status 500 or higher are marked as errors for collector
tail-sampling policies.

PostgreSQL operations and outbound Sandwich gRPC calls create child spans.
Outbound HTTP calls use method, host, and response status attributes; SQL text,
request paths, query strings, headers, and payloads are not recorded.
