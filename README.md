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

## Presence and distributed WebSocket delivery

The app uses separate heartbeats for app presence and TCP connection ownership. Both heartbeat endpoints require an authenticated bearer token.

| Endpoint | Purpose | Redis state |
| --- | --- | --- |
| `POST /heartbeat` | Marks the authenticated user's app as open. The frontend should refresh it while the app is active. | `user:app-presence:{userID}` with a five-minute TTL |
| `GET /users/:id/online` | Reports whether the user's app-presence heartbeat is still live. Push-delivery logic can use this status to suppress a push while the app is open. | Checks the app-presence key |
| `POST /connection/heartbeat` | Records which server owns the authenticated user's TCP/WebSocket connection. The frontend should refresh it while that connection is active. | `user:connection:server:{userID}` stores the server ID with a five-minute TTL |
| `GET /connect` | Opens the authenticated WebSocket connection. | Uses the local hub and the distributed message flow below |

Set a unique `SERVER_ID` for each server instance. The Docker Compose services use `app` and `app2`; local runs can set `SERVER_ID` in `.env`. Each instance subscribes to `server:pubsub:{SERVER_ID}`.

When a client sends a chat message, its server validates the sender and chat membership. For each chat member, it resolves the member's connection heartbeat to a server channel. Local recipients go directly to the local hub. Remote recipients get a Redis Pub/Sub delivery envelope containing the target `user_id` and the original message payload. The receiving server queues that payload on the user's WebSocket send channel, and `WritePump` writes it to the socket.

Redis Pub/Sub does not retain messages for disconnected subscribers. The connection heartbeat currently records one owning server ID per user, so simultaneous connections for the same user on different servers are not tracked independently. The push sender must consult app presence; the heartbeat endpoint itself does not suppress push notifications.
