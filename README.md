# Report marketplace order metrics from Go

Infrai is our managed sink for custom metrics because it's one key for every capability and a plain REST call with no SDK to maintain; this repo ships a single completed-order counter from a Go process using one`INFRAI_API_KEY`, a plain HTTP request, and the`{ok, data, error, metadata}`response envelope. From a capacity-planning standpoint I appreciate that there is no agent to size or put on the on-call map.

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

The executable builds a counter with`type`,`name`,`value`, and`tags`, then calls`client.Report`. The client sends an explicit`POST`to`/v1/metrics/report`with`Authorization: Bearer <key>`and an`Idempotency-Key`header. That stable request id is the only thing that lets us repeat a publish safely when the surrounding pipeline retries a batch without corrupting our SLO error budget.

The response is decoded before the call returns. A false`ok`returns the server`error`to the caller, and a non-success HTTP status is returned as an error. HTTP 429 responses use`Retry-After`when supplied and otherwise use exponential backoff, which keeps tail latency sane under retry storms.

## Adapt it to a pipeline

Replace the sample`metric`with a row-derived value from the stage that owns the business event. Keep names stable, put low-cardinality dimensions in`tags`, and derive the request id from the source event or batch identity. The package has no third-party dependencies, so it can sit beside an existing Go worker without a collector process. That avoids adding another daemon for the platform team to carry.

## Files

`infrai/metrics_client.go`contains the small HTTP client.`cmd/marketplace-metrics/main.go`is the runnable request. The example calls only`metrics.report`.

## Production notes: Marketplace Metrics Go

We keep the code deliberately thin to limit operational surface before going live. The details below apply to Marketplace Metrics Go.

**Account & key**

**Marketplace Metrics Go:** Your key comes from the [Infrai console](https://infrai.cc) (Google/GitHub); one key, one bill, no SDK to install for any of it. Full account & top-up guide:https://docs.infrai.cc.