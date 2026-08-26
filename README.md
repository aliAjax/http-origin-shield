# HTTP Origin Shield

HTTP Origin Shield is a pure-Go HTTP/1.1 reverse cache and origin protection service. It implements shared-cache freshness, conditional revalidation, request coalescing, tenant and `Vary` isolation, bounded upstream concurrency, byte ranges, stale serving, negative caching, surrogate-key purge, route version publication, and crash-recoverable memory/disk storage.

The repository also includes an origin simulator so cache behavior can be reproduced without any external service.

## Runtime model

The public listener on `:18332` contains three surfaces:

- `/healthz`, `/readyz`, and `/metrics` expose process health, traffic readiness, and Prometheus counters.
- `/control/v1/*` is the authenticated REST control plane for routes, tenant quotas, cache statistics, purge, publication, and rollback.
- every other path is routed to the selected origin and handled by the cache data plane.

The protobuf contract in `api/origin_shield.proto` defines the equivalent gRPC control operations. The REST implementation is the built-in control transport; the protobuf contract is kept transport-neutral so a generated gRPC adapter can be deployed separately without coupling the cache data plane to generated code.

## Cache behavior

For GET and HEAD requests the cache:

1. validates request framing and headers, resolves a tenant, and normalizes the URL;
2. hashes authorization scope only when authenticated caching is explicitly enabled;
3. resolves the stored `Vary` dimensions and computes a bounded variant fingerprint;
4. serves a fresh entry with `X-Cache: HIT` or evaluates a stale window;
5. starts one background revalidation during `stale-while-revalidate`;
6. synchronously coalesces misses and expired entries behind one upstream request;
7. sends `If-None-Match` or `If-Modified-Since` for an existing validator;
8. merges a 304 response into stored metadata without replacing the body;
9. serves a stale copy after origin failure only within `stale-if-error`;
10. streams the upstream body through a strict object-size bound before admission.

The cache does not store responses with `no-store`, `private`, `Set-Cookie`, `Vary: *`, excessive Vary dimensions, or an uncacheable status. Authorization requests bypass the cache by default. Cacheable negative statuses include 404 and 410 when their freshness permits it.

Single byte ranges are satisfied from a complete cached representation. A range miss fetches and stores the complete object, then slices the requested range. Multipart ranges bypass caching. This prevents fragmented partial objects from silently becoming an invalid full representation.

## Storage

The memory adapter is a byte-bounded LRU and never retains caller-owned slices. The disk adapter writes body and metadata through temporary files followed by atomic rename, records a SHA-256 body checksum, scans metadata on startup, ignores incomplete records, and treats checksum mismatch as a miss. The tiered adapter promotes small disk hits back into memory.

Disk eviction uses recorded access times and a configured byte ceiling. The admission count-min sketch rejects oversized objects and provides a bounded-frequency signal so the policy can be tightened for production hot-set protection.

## Security boundaries

- absolute-form request targets, CR/LF header injection, ambiguous content framing, and invalid header tokens are rejected;
- hop-by-hop fields are stripped in both directions;
- client authorization and cookies are not sent to the origin by the shared-cache transport;
- tenant ID, normalized host/URL, method, authorization scope, and Vary fingerprint are part of the cache identity;
- Vary dimensions are deduplicated, canonicalized, sorted, and capped;
- request rate, request duration, header bytes, origin concurrency, origin response time, and object bytes are bounded;
- control endpoints accept a bearer token configured outside source control;
- logs are structured and do not include authorization or cookie values.

TLS termination is expected at a trusted edge proxy. Set `X-Forwarded-Proto` there and restrict direct listener access in deployment networking.

## Repository layout

```text
cmd/server                 production service entry point
cmd/origin-simulator       deterministic validation origin
internal/routing           host/path routes and immutable versions
internal/httpcodec         RFC header, framing, date, and range parsing
internal/cachekey          normalization and Vary fingerprints
internal/freshness         age and stale-window evaluation
internal/revalidation      conditional requests and request coalescing
internal/storage           memory/disk stores and recovery
internal/upstream          bounded pool, health, and HTTP transport
internal/purge             URL and surrogate-key invalidation
internal/admission         bounded hot-object frequency sketch
internal/tenant            tenant identity and quotas
internal/platform          configuration, middleware, metrics, lifecycle
api                        OpenAPI and protobuf contracts
configs                    local YAML configuration
migrations                 PostgreSQL control-metadata schema
deploy                     production and simulator containers
scripts                    local startup, migration, and smoke workflow
```

Every internal business domain is split into `domain`, `application`, `adapter`, and `infrastructure` packages. Interfaces are declared at ownership boundaries such as storage, clock, resolver, and transport; concrete dependencies are passed through constructors or runtime assembly.

## Requirements

- Go 1.23 or newer
- curl for the smoke script
- Docker Compose only for the container workflow
- PostgreSQL client only when applying the optional control-metadata migration

The local in-memory control metadata path does not require PostgreSQL. Migrations define the production persistence schema for route versions, purge audit, tenant quota, and immutable operator audit events. Cached bodies are never stored in PostgreSQL.

## Run locally

Start the simulator:

```sh
go run ./cmd/origin-simulator -listen :19332
```

In another terminal start the shield:

```sh
go run ./cmd/server -config configs/config.yaml
```

Verify readiness and a cache miss/hit:

```sh
curl -i http://127.0.0.1:18332/readyz
curl -i http://127.0.0.1:18332/resource
curl -i http://127.0.0.1:18332/resource
```

The two resource responses should report `X-Cache: MISS` and `X-Cache: HIT`.

Run the complete repeatable workflow, including process cleanup:

```sh
chmod +x scripts/*.sh
./scripts/run-local.sh
```

## Revalidation

The simulator returns an ETag, Last-Modified value, one-second freshness, and stale windows. Force synchronous conditional revalidation with:

```sh
curl -i -H 'Cache-Control: no-cache' http://127.0.0.1:18332/resource
```

The shield sends the stored validator upstream. The simulator responds 304, the shield refreshes metadata and returns the stored body with `X-Cache: REVALIDATED`.

Change the origin representation:

```sh
curl -X POST -H 'Content-Type: application/json' \
  -d '{"version":2}' http://127.0.0.1:19332/control
curl -H 'Cache-Control: no-cache' http://127.0.0.1:18332/resource
```

## Vary isolation

```sh
curl -H 'Accept-Language: en' http://127.0.0.1:18332/vary
curl -H 'Accept-Language: ja' http://127.0.0.1:18332/vary
curl -i -H 'Accept-Language: en' http://127.0.0.1:18332/vary
```

The English and Japanese bodies use separate variant keys. The third response is an English HIT and cannot return the Japanese body.

## Stale-if-error

Warm `/resource`, wait beyond its fresh and stale-while-revalidate intervals, then fail the simulator:

```sh
curl http://127.0.0.1:18332/resource
sleep 7
curl -X POST -H 'Content-Type: application/json' \
  -d '{"fail":true}' http://127.0.0.1:19332/control
curl -i http://127.0.0.1:18332/resource
```

The last response is the retained representation with `X-Cache: STALE-IF-ERROR` and a Warning header. Once the configured error window expires, the request receives 502.

## Request coalescing

Clear the cache, add simulator delay, reset its request counter, then issue concurrent requests:

```sh
curl -X POST -H 'Authorization: Bearer development-token' \
  -H 'Content-Type: application/json' -d '{"surrogate_key":"resource"}' \
  http://127.0.0.1:18332/control/v1/purge
curl -X POST -H 'Content-Type: application/json' \
  -d '{"delay_ms":500,"reset_count":true,"fail":false}' \
  http://127.0.0.1:19332/control
seq 20 | xargs -P20 -I{} curl -fsS http://127.0.0.1:18332/resource -o /dev/null
curl http://127.0.0.1:19332/stats
```

The origin request count increases once for the concurrent cold-key wave.

## Range and negative cache

```sh
curl -i -H 'Range: bytes=10-19' http://127.0.0.1:18332/large
curl -i http://127.0.0.1:18332/negative
curl -i http://127.0.0.1:18332/negative
```

The range response is 206 with an exact Content-Range. The second 404 is served from cache.

## Control API

All control requests use the configured bearer token:

```sh
curl -H 'Authorization: Bearer development-token' \
  http://127.0.0.1:18332/control/v1/cache/stats
curl -X POST -H 'Authorization: Bearer development-token' \
  -H 'Content-Type: application/json' \
  -d '{"tenant":"default","surrogate_key":"shared","dry_run":true}' \
  http://127.0.0.1:18332/control/v1/purge
```

Publishing routes creates a new monotonically increasing version. Rollback copies a historical route document into another new version, so history remains immutable.

## Configuration

The service reads the YAML subset in `configs/config.yaml`. Every important deployment field also has an `ORIGIN_SHIELD_*` override. Durations use Go notation such as `500ms`, `15s`, or `2m`.

Key environment variables include:

- `ORIGIN_SHIELD_LISTEN_ADDR`
- `ORIGIN_SHIELD_ADMIN_TOKEN`
- `ORIGIN_SHIELD_DEFAULT_ORIGIN`
- `ORIGIN_SHIELD_DISK_PATH`
- `ORIGIN_SHIELD_MEMORY_BYTES`
- `ORIGIN_SHIELD_DISK_BYTES`
- `ORIGIN_SHIELD_MAX_OBJECT_BYTES`
- `ORIGIN_SHIELD_ORIGIN_CONCURRENCY`
- `ORIGIN_SHIELD_REQUEST_TIMEOUT`
- `ORIGIN_SHIELD_ORIGIN_TIMEOUT`
- `ORIGIN_SHIELD_DEFAULT_TTL`
- `ORIGIN_SHIELD_TENANT_HEADER`

## Build and quality gates

```sh
gofmt -w .
go test ./...
go vet ./...
go build ./...
```

The source target is at least 2,000 non-test Go lines, excluding tests, generated code, SQL, configuration, scripts, documentation, vendor directories, and build artifacts. Files are split by business ownership; tests and duplicated code are not used to satisfy the source target.

## Graceful shutdown

SIGINT and SIGTERM first mark readiness false, stop accepting new work, wait up to `shutdown_timeout` for active HTTP requests, and then close the listener. The local runner traps termination and stops both simulator and shield processes.

## Current boundaries

This implementation supports HTTP/1.1 shared caching and complete-representation single-range slicing. It intentionally does not claim multipart range assembly, HTTP/2 cache data-plane semantics, distributed cache coherence, active-active disk sharing, or TLS termination. The protobuf file is a stable gRPC contract; generated bindings and a network gRPC listener are deployment-specific and are not checked into this pure-standard-library build.
