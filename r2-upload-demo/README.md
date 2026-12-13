# R2 upload demo

This local-only Go/Fiber server accepts a file and uploads it to Cloudflare R2.
It has no authentication and is **not production-ready**. Do not upload real
resumes or other sensitive files to a public bucket.

## Run

Install Go 1.27.5 or later. Create a `.env` file in this directory using an R2
API token with object-write permission for your bucket:

```dotenv
R2_ACCOUNT_ID=your-account-id
R2_ACCESS_KEY_ID=your-access-key-id
R2_SECRET_ACCESS_KEY=your-secret-access-key
R2_BUCKET=your-bucket-name
# Optional: only for a publicly accessible demo bucket.
R2_PUBLIC_BASE_URL=https://your-public-domain.r2.dev
```

Then run:

```sh
go run .
```

Run this command from the `r2-upload-demo` directory. The `.env` file is ignored
by Git; do not commit credentials. Existing environment variables take precedence
over values in `.env`.
The R2 account ID and access key ID are different values. The server constructs
the S3 API endpoint from the account ID; the `r2.dev` address is only for
reading public objects, not for uploading them.

In another terminal, upload a sample file:

```sh
curl -F "file=@/path/to/sample.pdf" http://127.0.0.1:8080/upload
```

A successful response contains an object `key` and, if `R2_PUBLIC_BASE_URL` is
set, a `url`. The URL works only if public access is enabled for that bucket.
The server accepts files up to 10 MiB and determines the content type from the
file contents. Public objects are accessible to anyone with their URL.

For real resumes, use a private bucket, authenticate and authorize each request,
and provide short-lived access after checking permissions. Add file validation,
malware scanning, rate limits, and appropriate upload limits before production.
