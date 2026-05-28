# mycli

A small CLI that talks to a backoffice HTTP API. It handles authentication, stores the session token locally, and lets you manage resources (currently brands) from the terminal.

## Requirements

- Go `1.25` or newer
- Access to the backoffice API (an `APP_URL` you can reach)

## Project layout

```
.
├── cmd/                    # Cobra commands (auth, brand, brand create, ...)
├── internal/
│   ├── api/                # HTTP client, endpoints, request/response models, typed errors
│   ├── auth/               # Credential storage (~/.mycli/credentials.json)
│   ├── container/          # Lightweight DI container that wires services together
│   └── service/            # Business logic: AuthService, BrandService
├── main.go                 # Entry point — delegates to cmd.Execute()
├── .exemple.env            # Example configuration
└── go.mod
```

Architecture in one line: `cmd → service → api`. Commands never touch HTTP directly; they call services, which call the shared `*api.Client`.

## Configuration

The CLI reads its configuration from a `.env` file in the **current working directory** (loaded via `viper`).

Create your own `.env` based on `.exemple.env`:

```bash
cp .exemple.env .env
```

Required variables:

| Variable  | Description                                          | Example                       |
|-----------|------------------------------------------------------|-------------------------------|
| `APP_URL` | Base URL of the backoffice API (no trailing slash)   | `https://api.example.com`     |

> Note: `.env` must exist when running the CLI — the app will exit otherwise.

## Build & install

Build a binary in the project root:

```bash
go build -o mycli .
```

Or install it into your `$GOBIN` / `$GOPATH/bin`:

```bash
go install .
```

You can also run commands without building:

```bash
go run . <command> [args...]
```

## Usage

Top-level help:

```bash
./mycli --help
```

### `auth` — log in

Authenticate with your email and password. On success, the session token is saved to `~/.mycli/credentials.json` (with `0600` permissions) and is automatically attached to subsequent requests.

```bash
./mycli auth you@example.com
# password: ********
```

Output:

```
Login successful
User: John Doe (you@example.com)
Roles: [admin]
```

The token is reused on every following command — you do **not** need to log in again until it expires.

### `brand` — manage brands

`brand` is a parent command. The real action lives in subcommands.

#### `brand create` — create a new brand

```bash
./mycli brand create --name "Acme" --description "Our flagship brand"
```

Flags:

| Flag            | Required | Description       |
|-----------------|----------|-------------------|
| `--name`        | yes      | Brand name        |
| `--description` | no       | Brand description |

Output:

```
Brand created successfully!
ID: 42
Name: Acme
Description: Our flagship brand
```

## Where things are stored

| Path                          | Contents                                       |
|-------------------------------|------------------------------------------------|
| `./.env`                      | API URL (read at startup, current dir)         |
| `~/.mycli/credentials.json`   | Auth token, email, user id, brand id, roles    |

To force a fresh login, just delete the credentials file:

```bash
rm ~/.mycli/credentials.json
```

## Error handling

The CLI distinguishes between several error types and prints a user-friendly message for each:

| Situation                      | Message                                        |
|--------------------------------|------------------------------------------------|
| 422 validation error           | per-field validation messages from the server  |
| 401 (during login)             | `invalid email or password`                    |
| Other non-2xx API errors       | `[<status>] <message> — endpoint: <endpoint>`  |
| Network / connection failures  | `server unavailable, please try again later`   |

## Development

Run the CLI directly without building:

```bash
go run . auth you@example.com
go run . brand create --name "Test"
```

Tidy modules:

```bash
go mod tidy
```

Build for another platform (example: Linux amd64):

```bash
GOOS=linux GOARCH=amd64 go build -o mycli-linux .
```
