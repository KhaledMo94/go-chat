# go-chat

## User commands

These commands use the user service. Postgres must be running and `.env` must be loaded from the project directory.

Create always generates a bearer token. Update keeps the current token unless `--rotate-token` is set.

```bash
go run ./cmd/admin user create --name Ada --email ada@example.com --password secret
go run ./cmd/admin user create --name Ada --email ada@example.com --password secret --image https://example.com/ada.png --fcm device-token

go run ./cmd/admin user get --id 1
go run ./cmd/admin user get --email ada@example.com
go run ./cmd/admin user list

go run ./cmd/admin user update --id 1 --name Ada Lovelace
go run ./cmd/admin user update --id 1 --email ada@example.com --password new-secret --image https://example.com/ada.png --fcm device-token --rotate-token

go run ./cmd/admin user delete --id 1
```

| Command | Required | Optional |
| --- | --- | --- |
| `user create` | `--name`, `--email`, `--password` | `--image`, `--fcm` |
| `user get` | `--id` or `--email` | |
| `user update` | `--id` | `--name`, `--email`, `--password`, `--image`, `--fcm`, `--rotate-token` |
| `user delete` | `--id` | |
