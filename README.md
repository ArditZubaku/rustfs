# rustfs

A small Go demo that talks to a local S3-compatible server with the AWS SDK v2. It creates a bucket, uploads an object, lists the bucket, and downloads the object back. It works against both [RustFS](https://rustfs.com) and [MinIO](https://min.io/).

## Prerequisites

- Go
- Docker (with Compose)
- `openssl` (for generating keys)

## Quick start

1. Generate access/secret keys and put them in `.env`:

   ```sh
   make gen-keys
   ```

   ```dotenv
   S3_ACCESS_KEY=...
   S3_SECRET_KEY=...
   ```

   Both services use the same keys.

2. Start RustFS, MinIO, or both:

   ```sh
   make up          # both
   make up-rustfs   # RustFS only
   make up-minio    # MinIO only
   ```

   | Service | S3 API                  | Console                 |
   | ------- | ----------------------- | ----------------------- |
   | RustFS  | `http://localhost:9000` | `http://localhost:9001` |
   | MinIO   | `http://localhost:9100` | `http://localhost:9101` |

   They listen on different ports so both can run at the same time.

   > MinIO uses the community-maintained `pgsty/minio` image because `minio/minio` was removed from Docker Hub.

3. Run the demo against either server:

   ```sh
   make run          # RustFS (default)
   make run-rustfs
   make run-minio
   ```

4. Stop both services and remove their data volumes when done:

   ```sh
   make down
   ```

## Configuration

All settings are optional and fall back to the defaults below:

| Variable        | Default                 |
| --------------- | ----------------------- |
| `S3_ENDPOINT`   | `http://localhost:9000` |
| `S3_ACCESS_KEY` | `rustfsadmin`           |
| `S3_SECRET_KEY` | `rustfsadmin`           |
| `S3_REGION`     | `us-east-1`             |
| `S3_BUCKET`     | `test`                  |
