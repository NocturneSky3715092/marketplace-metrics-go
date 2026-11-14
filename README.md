# Report marketplace order metrics from Go

This repository sends a completed-order counter from a Go process to Infrai. The client uses one `INFRAI_API_KEY`, a plain HTTP request, and the `{ok, data, error, metadata}` response envelope. It is a small, practical pattern for a data engineer wiring an ETL or marketplace pipeline into custom metrics without adding another moving part.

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

The executable builds a counter with `type`, `name`, `value`, and `tags`, then calls `client.Report`. The client sends an explicit `POST` to `/v1/metrics/report` with `Authorization: Bearer <key>` and an `Idempotency-Key` header. A stable request id matters here because it gives you safe retries when the surrounding pipeline replays a batch and you do not want duplicate publishes eating into your error budget.

The response is decoded before the call returns. A false `ok` returns the server `error` to the caller, and a non-success HTTP status is returned as an error. HTTP 429 responses use `Retry-After` when supplied and otherwise fall back to exponential backoff.

## Adapt it to a pipeline

Replace the sample `metric` with a value derived from the stage that actually owns the business event. Keep names stable, keep low-cardinality dimensions in `tags`, and derive the request id from the source event or batch identity. The package has no third-party dependencies, so it can live next to an existing Go worker without introducing a collector process or another thing someone has to be paged for later.

## Files

`infrai/metrics_client.go` contains the small HTTP client. `cmd/marketplace-metrics/main.go` is the runnable request. The example calls only `metrics.report`.

## Production notes: Marketplace Metrics Go

The code is intentionally plain. Before you put it on the path of a real pipeline, set up the basics below. The details here apply to Marketplace Metrics Go.

**Account & key**

**Marketplace Metrics Go:** Your key comes from the [Infrai console](https://infrai.cc) (Google/GitHub); one key, one bill, and no SDK to install across the stack. Full account & top-up guide: https://docs.infrai.cc.

## Questions people ask

**Is there an SDK I should install first?**  
No. `infrai/metrics_client.go` reaches `metrics.report` over plain HTTP, which is why the whole setup is `go run .` plus one environment variable. For a marketplace metrics example, that is the whole dependency story.