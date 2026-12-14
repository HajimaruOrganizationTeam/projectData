# R2 upload backend

This Go API uploads to and retrieves files from Cloudflare R2. It is a demo,
not a mock storage server: uploads use the configured R2 bucket.

## Run locally

Install Go 1.27.5 or later. Copy `.env.example` to `.env` and set your R2
account ID, bucket name, and R2 access keys with object-read and object-write
permissions. Keep `.env` private; it is ignored by Git.

```sh
go run .
```

By default the API listens on `127.0.0.1:8081` and permits the frontend
origin `http://127.0.0.1:5500`. Set `LISTEN_ADDR` and `FRONTEND_ORIGIN`
to change them. The frontend origin must match exactly, including protocol
and port, with no trailing slash. For a deployed frontend use its HTTPS origin;
if deploying the backend, set an appropriate listening address and use HTTPS.
Existing environment variables override `.env`.

The API accepts `POST /upload` with a multipart `file` field (maximum 10 MiB)
and returns a key, content type, and relative preview URL. `GET /files/:id`
reads the uploaded object for preview. `POST /download` accepts JSON such as
`{"key":"uploads/<id>"}` and streams that object back as an attachment.
Both routes read from R2 through the server, so public bucket access is not
required. Optional `R2_PUBLIC_BASE_URL` adds a public URL to the response;
only configure it if the bucket is intentionally public.

```sh
go test ./...
```

There is no authentication or authorization. CORS is not access control, and
anyone who can reach the server may upload files or download files if they know
their URLs. Before public deployment, add authentication, authorization, file
validation, malware scanning, rate limits, and appropriate storage policies.
