# rustfs

A small Go demo that talks to a local [RustFS](https://rustfs.com) S3-compatible server with the AWS SDK v2. It creates a bucket, uploads an object, lists the bucket, and downloads the object back.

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

2. Start RustFS:

   ```sh
   make up
   ```

   The S3 API listens on `localhost:9000` and the console on `localhost:9001`.

3. Run the demo:

   ```sh
   make run
   ```

4. Stop and remove the data volume when done:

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
