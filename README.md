# omnider-go

Official Go SDK for the Omnider REST API.

## What is Omnider?

**[Omnider](https://omnider.com)** is an **omnichannel customer communication platform**. Teams run messaging, email, voice, social, and campaigns from one workspace — shared inbox, contacts, channels, templates, and automations — instead of bouncing between separate apps.

### Platforms Omnider supports

| Area | Channels |
|------|----------|
| **Messaging** | WhatsApp Business (Meta), WhatsApp Personal (QR), Instagram, Facebook Messenger, Telegram Bot / Personal, LINE, LinkedIn, SMS, Webchat |
| **Email** | Custom domain, Gmail (OAuth), Outlook (OAuth), IMAP/SMTP |
| **Call Center** | Inbound & outbound SIP / virtual numbers |
| **Campaigns** | Email, WhatsApp, SMS (recurring & one-off) |
| **Ops** | Contacts, labels, templates, FAQs, appointments, agent assignment |

<p align="center">
  <img src="docs/screenshots/inbox-chat.jpg" alt="Omnider shared inbox" width="900" />
</p>

<p align="center"><em>Shared inbox — WhatsApp and other channels in one place</em></p>

<p align="center">
  <img src="docs/screenshots/channel-messaging.png" alt="Omnider messaging channels" width="420" />
  &nbsp;
  <img src="docs/screenshots/channel-email.png" alt="Omnider email channels" width="420" />
</p>

<p align="center">
  <img src="docs/screenshots/channel-call-center.jpg" alt="Omnider call center channel" width="420" />
  &nbsp;
  <img src="docs/screenshots/campaigns.jpg" alt="Omnider campaigns" width="420" />
</p>

## Documentation

- **SDK guide & samples:** [https://omnider.com/developers/go](https://omnider.com/developers/go)
- **REST API reference:** [https://omnider.com/developers/rest](https://omnider.com/developers/rest)
- **All SDKs:** [https://omnider.com/developers](https://omnider.com/developers)

This package talks to the public REST API (`https://rest.omnider.com`) with your API key / Bearer token.

---

## Requirements

- Go **1.22+**

## Install

```bash
go get github.com/omnider-tech/omnidergo@latest
```

## Quick start

```go
package main

import (
	"fmt"
	"os"

	omnider "github.com/omnider-tech/omnidergo"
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
| Module | `github.com/omnider-tech/omnidergo` |
| Import | `github.com/omnider-tech/omnidergo` |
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

`channels.list` / `connection` → `GET /channels`, `GET /channels/:id/connection`. `Ai` / `UpdateAi`, `Persona` / `UpdatePersona`, `AutoLabel` / `UpdateAutoLabel`, `SessionReminder` / `UpdateSessionReminder` → `GET|PATCH /channels/:id/ai`, `/ai/persona`, `/ai/auto-label`, `/ai/session-reminder`.

`appointments.availability` / `create` / `retrieve` / `cancel` → `GET /appointments/availability`, `POST /appointments`, `GET /appointments/:id`, `PATCH /appointments/:id`.

`calls.list` / `retrieve` / `dial` → `GET /calls`, `GET /calls/:id`, `POST /calls/dial`.

`messages.status` → `GET /messages/:id/status`.

`emails.list` / `find` / `messages` / `send` / `reply` / `status` → `GET /emails`, `GET /emails/find`, `GET /emails/:id/messages`, `POST /emails/send`, `POST /emails/:conversationId/reply`, `GET /emails/:id/status`.

`conversations.list` / `find` / `messages` / `send` / `assign` / `close` / `reopen` / `addLabel` / `removeLabel` → `GET /conversations`, `GET /conversations/find`, `GET /conversations/:id/messages`, `POST /conversations/send`, `PATCH /conversations/:id/assign`, `PATCH /conversations/:id/close`, `PATCH /conversations/:id/reopen`, `PUT /conversations/:id/labels/:labelId`, `DELETE /conversations/:id/labels/:labelId`.
