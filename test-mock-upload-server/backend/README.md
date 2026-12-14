# R2 upload backend

This Go API uploads to and retrieves files from Cloudflare R2. It is a demo,
not a mock storage server: uploads use the configured R2 bucket.

## Layout

```text
backend/
  main.go                  process entrypoint
  apps/routers/            route wiring
  apps/handlers/           HTTP handlers
  apps/repositories/       R2 client and storage interfaces
  shared/config/           environment and listen address
  shared/database/         PostgreSQL connection
  shared/health/           liveness and readiness checks
```

## Run locally

Install Go 1.27.5 or later. Copy `.env.example` to `.env` and set your R2
account ID, bucket name, and R2 access keys with bucket listing, object-read,
object-write, and object-delete permissions. Keep `.env` private; Git ignores
`.env` and does not ignore `.env.example`.

PostgreSQL is optional for the current R2 demo. To connect Aiven PostgreSQL,
set either `DATABASE_URL` to the Aiven Service URI, or set `DB_HOST`,
`DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE`, and
`DB_SSL_CA_PATH`. Aiven uses SSL, so `DB_SSLMODE` is usually `require`.
`DB_SSL_CA_PATH` is the downloaded CA certificate path, used when verifying
the server certificate. Existing environment variables override `.env`.

```sh
go run .
```

By default the API listens on `127.0.0.1:8081`. Set `LISTEN_ADDR` to change
it. When `PORT` is set, the API listens on that port on all interfaces instead,
taking precedence over `LISTEN_ADDR`; this supports Vercel's assigned port.
The API permits browser requests from any origin. Existing environment
variables override `.env`.

## Health checks

`GET /health` is a liveness check. It returns `200` with
`{"status":"ok","service":"r2-upload-backend"}` when the API process is up.

`GET /health/db` checks PostgreSQL with `SELECT 1`. It returns `200` with
`{"status":"ok","database":"connected"}` when the database answers, or `503`
when the database is missing or unreachable.

`GET /ready` is a readiness check. It lists one object from the configured R2
bucket. It returns `200` with `{"status":"ok","checks":{"r2":"ok"}}` when R2
is reachable, or `503` when the bucket cannot be listed.

```sh
curl http://127.0.0.1:8081/health
curl http://127.0.0.1:8081/health/db
curl http://127.0.0.1:8081/ready
```

## Vercel and direct R2 access

Vercel's Go runtime requires the Go framework preset and supplies `PORT`.
Set the R2 environment variables in the Vercel project and redeploy after
changing them. If the Vercel project root is this backend folder, the
entrypoint is `main.go`. Vercel limits request and non-streamed response bodies to
4.5 MB, so the browser uses short-lived presigned R2 URLs for uploads and
downloads instead of sending file contents through Vercel.

Configure the R2 bucket's CORS policy to allow the frontend's origin, `PUT`
and `GET`, and the `Content-Type` request header. For this public demo, a
wildcard origin can be used:

```json
[
  {
    "AllowedOrigins": ["*"],
    "AllowedMethods": ["GET", "PUT"],
    "AllowedHeaders": ["Content-Type"]
  }
]
```

`POST /upload-url` accepts JSON containing `folder`, `size`, and a base64
encoding of the first 512 bytes (or the whole file if smaller); the maximum
direct upload size is 1 GiB. It returns
a five-minute presigned PUT URL, key, and detected content type. The URL signs
the declared size and content type. The file header is supplied by the client
and is not independently verified against the uploaded file. `POST /read-url`
accepts JSON `{"key":"folder/file"}` and returns a five-minute presigned GET
URL. These URLs are bearer credentials and may be reused until they expire.

The legacy API accepts `POST /upload` with a multipart `file` field (maximum
10 MiB; Vercel's request limit is lower)
and optional `folder` (`upload` or `test`), and returns a key, content type,
and relative preview URL. Omitting `folder` uses `uploads`. `GET /files/:id`
reads an object in `uploads`; `GET /files/:folder/:id` reads from a specified
folder. `POST /download` accepts JSON such as `{"key":"upload/<id>"}` and
streams that object back as an attachment.
Both routes read from R2 through the server, so public bucket access is not
required. Optional `R2_PUBLIC_BASE_URL` adds a public URL to the response;
only configure it if the bucket is intentionally public.

`GET /objects` lists one page of folders and files. Pass `prefix` to browse
and `continuationToken` to fetch the next page. `POST /delete` accepts JSON
`{"key":"folder/file"}` and permanently deletes that object. `POST /preview`
accepts the same JSON and streams the object with its stored type in the
`X-Object-Content-Type` header. These keys can refer to any file in the bucket.

```sh
go test ./...
```

There is no authentication or authorization. CORS is not access control, and
anyone who can reach the server may list and permanently delete any object in
the configured bucket, upload files, or download files if they know their keys.
Any website can also issue these requests from a browser.
Before public deployment, add authentication, authorization, file
validation, malware scanning, rate limits, and appropriate storage policies.
