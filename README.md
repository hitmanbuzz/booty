# Booty

A chat application backend only focus (API only)

## NOTE
I uploaded the `.env` file as well but it contains all test data.<br>
This is to make sure that I don't re-create `.env` file again if i clone this repo freshly.

But make sure you replace it with a fresh variables value if need to put public by any chance.

Create Random Key Using `openssl`: `openssl rand -base64 32`

## Tech-Stack
- `go`
- `gin` (Go HTTP Framework)
- `coder/websocket` (Go Websocket library)
- `pgx` (Go Postgres Driver)
- `go-Redis` (Redis for Go)
- `postgres` (Database)
- `redis` (Cache)
- `docker` (Host `postgres` & `redis`)

## Support
- Websocket (Realtime Message Receive)
- Postgres (Database)
- Redis (Cache)
- Register User (cookie)
- Login User (cookie)
- Send Message
- Fetch Messages
- Create Group
- Create DM
- Join Group


## Build

```
make build
```

## Run

Requirement: `docker`

```
docker compose up -d
make run
```

Shutdown docker containers: `docker compose down`<br>
Shutdown Docker & Remove Data: `docker compose down -v`


# Dev Run

Requirement: [Air](https://github.com/air-verse/air)

```
air
```