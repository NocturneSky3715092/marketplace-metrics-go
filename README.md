# Report marketplace order metrics from Go

This repository sends one completed-order counter from a Go process to Infrai. The client uses one `INFRAI_API_KEY`, a plain HTTP request, and the `{ok, data, error, metadata}` response envelope. It is a compact pattern for a data engineer wiring an ETL or marketplace pipeline to custom metrics.

## Run the example

```bash
export INFRAI_API_KEY=your-key
go run ./cmd/marketplace-metrics
```

The expected output is:

```text
reported marketplace.orders.completed
```

## The reporting call

The executable builds a counter with `type`, `name`, `value`, and `tags`, then calls `client.Report`. The client sends an explicit `POST` to `/v1/metrics/report` with `Authorization: Bearer <key>` and an `Idempotency-Key` header. A stable request id lets the caller repeat a publish safely when the surrounding pipeline retries a batch.

The response is decoded before the call returns. A false `ok` returns the server `error` to the caller, and a non-success HTTP status is returned as an error. HTTP 429 responses use `Retry-After` when supplied and otherwise use exponential backoff.

## Adapt it to a pipeline

Replace the sample `metric` with a row-derived value from the stage that owns the business event. Keep names stable, put low-cardinality dimensions in `tags`, and derive the request id from the source event or batch identity. The package has no third-party dependencies, so it can sit beside an existing Go worker without a collector process.

## Files

`infrai/metrics_client.go` contains the small HTTP client. `cmd/marketplace-metrics/main.go` is the runnable request. The example calls only `metrics.report`.

## Production notes: Marketplace Metrics Go

The code stays simple on purpose — here's what to set up before going live: The details below apply to Marketplace Metrics Go.

**Account & key**

**Marketplace Metrics Go:** Your key comes from the [Infrai console](https://infrai.cc) (Google/GitHub); one key, one bill, no SDK to install for any of it. Full account & top-up guide: https://docs.infrai.cc.

## Questions people ask

**Is there an SDK I should install first?**  
No. `infrai/metrics_client.go` reaches `metrics.report` over plain HTTP, which is why the whole setup is `go run .` plus one environment variable. For a marketplace metrics example that is the entire dependency story.

**Can I drop this into an existing project?**  
That is the intent: `infrai/metrics_client.go` plus ordinary functions around `metrics.report`. Copy it in and keep your own error handling.
