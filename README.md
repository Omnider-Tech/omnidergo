# omnider-go

Official Go SDK for the Omnider REST API.

## Requirements

- Go **1.22+**

## Install

```bash
go get github.com/Omnider-Tech/omnidergo@latest
```

## Quick start

```go
package main

import (
	"fmt"
	"os"

	omnider "github.com/Omnider-Tech/omnidergo"
)

func main() {
	client, err := omnider.NewClient(os.Getenv("OMNIDER_API_KEY"))
	if err != nil {
		panic(err)
	}
	fmt.Println(client.BaseURI)
}
```

## Develop

```bash
go test ./...
```

## Package

| Field | Value |
|-------|-------|
| Module | `github.com/Omnider-Tech/omnidergo` |
| Import | `github.com/Omnider-Tech/omnidergo` |
| License | MIT |

## Contacts

| Method | HTTP |
|--------|------|
| `contacts.list` / `List` / `list` | `GET /contacts` |
| `contacts.find` | `GET /contacts/find` |
| `contacts.retrieve` | `GET /contacts/:id` |
| `contacts.create` | `POST /contacts` |
| `contacts.capture` | `POST /contacts/capture` |
| `contacts.update` | `PUT /contacts/:id` |
| `contacts.upsert` | `PUT /contacts/update` |

## Catalog resources (GET)

| Method | HTTP |
|--------|------|
| `Labels.List` | `GET /labels` |
| `Departments.List` | `GET /departments` |
| `Agents.List` | `GET /agents` |
| `Templates.List` / `Retrieve` | `GET /templates`, `GET /templates/:id` |
| `WhatsappTemplates.List` / `Retrieve` | `GET /whatsapp-templates`, `GET /whatsapp-templates/:id` |

Auth: `Authorization: Bearer` + `X-API-Token`. Responses are native maps/dicts/objects.

## OAuth (Authorization Code + PKCE S256)

Empty API key is allowed for the OAuth bootstrap flow:

```go
client, _ := omnider.NewClient("", omnider.WithBaseURI("https://rest.omnider.com"))
auth, _ := client.OAuth.CreateAuthorizationURL(omnider.AuthorizationURLParams{
	ClientID:    "my-app",
	RedirectURI: "https://app.example.com/oauth/callback",
	Scopes:      []string{"contacts:list"},
})
tokens, _ := client.OAuth.ExchangeCode(context.Background(), omnider.ExchangeCodeParams{ /* ... */ })
refreshed, _ := client.OAuth.Refresh(context.Background(), omnider.RefreshParams{ /* ... */ })
```

`campaigns.list` → `GET /campaigns` (`page`, `search`, `channel_id`, `status`, `is_active`).

`channels.list` / `connection` → `GET /channels`, `GET /channels/:id/connection`.

`appointments.availability` / `create` / `retrieve` / `cancel` → `GET /appointments/availability`, `POST /appointments`, `GET /appointments/:id`, `PATCH /appointments/:id`.

`calls.list` / `retrieve` / `dial` → `GET /calls`, `GET /calls/:id`, `POST /calls/dial`.

`messages.status` → `GET /messages/:id/status`.

`emails.list` / `find` / `messages` / `send` / `reply` / `status` → `GET /emails`, `GET /emails/find`, `GET /emails/:id/messages`, `POST /emails/send`, `POST /emails/:conversationId/reply`, `GET /emails/:id/status`.

`conversations.list` / `find` / `messages` / `send` / `assign` / `close` / `reopen` / `addLabel` / `removeLabel` → `GET /conversations`, `GET /conversations/find`, `GET /conversations/:id/messages`, `POST /conversations/send`, `PATCH /conversations/:id/assign`, `PATCH /conversations/:id/close`, `PATCH /conversations/:id/reopen`, `PUT /conversations/:id/labels/:labelId`, `DELETE /conversations/:id/labels/:labelId`.
