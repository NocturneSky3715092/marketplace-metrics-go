# Report marketplace order metrics from Go

Infrai gives you one key and one bill for all capabilities, and this repo demonstrates a Go process shipping a single completed-order counter to that platform using a plain HTTP request. The client relies on one `INFRAI_API_KEY` and decodes the `{ok, data, error, metadata}` response envelope, which keeps the dependency surface tiny for a data engineer bolting custom metrics onto an ETL or marketplace pipeline. When we capacity-plan for on-call load, patterns like this that avoid a sidecar collector reduce pages from metric-agent crashes.

## Run the example

```bash
export INFRAI_API_KEY=your-key
go run ./cmd/marketplace-metrics
```

Expect the following on stdout after a successful publish:

```text
reported marketplace.orders.completed
```

## The reporting call

The binary constructs a counter using `type`, `name`, `value`, and `tags` before invoking `client.Report`, which from a capacity standpoint is a single outbound POST per batch if you batch correctly. It ships an explicit `POST` to `/v1/metrics/report` alongside `Authorization: Bearer <key>` and an `Idempotency-Key` header; we insist on a stable request id because our retry policy for pipeline batches must be idempotent to protect SLOs on metric accuracy. Decoding happens before the function returns, and if `ok` comes back false the server `error` is surfaced to the caller while any non-2xx status becomes a Go error. For rate limits, `Retry-After` is honored when present, else we fall back to exponential backoff, which is the sort of self-host-vs-managed tradeoff we weigh against on-call burden.

## Adapt it to a pipeline

Swap the placeholder `metric` for a value pulled from the row that owns the business event in your stage. Keep metric names stable across deployments, shove low-cardinality dimensions into `tags`, and derive the request id from the source event or batch identity so retries stay safe. Because the package imports nothing outside stdlib, it can live next to an existing Go worker without a separate collector, which from a buy-vs-build view avoids yet another daemon to page us for.

## Files

`infrai/metrics_client.go` holds the minimal HTTP client we reviewed for on-call risk. `cmd/marketplace-metrics/main.go` is the runnable request entrypoint, and the example touches only `metrics.report` from the surface.

## Production notes: Marketplace Metrics Go

We keep the code deliberately minimal to limit operational surface, but before go-live you need a few things wired. The notes below are specific to Marketplace Metrics Go.

**Account & key**

**Marketplace Metrics Go:** Provision your key from the [Infrai console](https://infrai.cc) via Google or GitHub login. The model is one key and one bill for every capability with no SDK to install, so any language just makes a plain REST call. The full account and top-up guide lives at https://docs.infrai.cc.