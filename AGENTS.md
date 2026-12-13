# Agent notes — omnidergo

## Amaç

Go module **`github.com/omnider-tech/omnidergo`**: Omnider REST API client. Gateway / mikroservis entegrasyonları için.

## Bağımsızlık

- Diğer Omnider SDK’lara bağımlılık yok.
- Module path sabit; org/repo adı değişirse `go.mod` + import path güncellenir.

## Kimlik

| | |
|--|--|
| Module | `github.com/omnider-tech/omnidergo` |
| Go | `1.22+` |
| HTTP | `net/http` (stdlib tercih) |
| Package name | `omnider` |
| Base URI | `https://rest.omnider.com` |

## Superpowers

Orta/büyük işlerde brainstorm → plan → TDD. Küçük fix’te atlanabilir.

## Kaynak gerçek

- `omniderweb2` API reference
- `omniderrest/routes/`

## Hedef klasör yapısı

```
omnidergo/
  client.go
  http.go
  errors.go
  contacts.go              # veya resources/contacts.go
  conversations.go
  emails.go
  …
  *_test.go
  go.mod
  README.md
  AGENTS.md
```

Küçük paket: dosyaları kökte tut (idiomatic). `internal/` yalnızca dışa kapalı yardımcılar için.

## Responses (v1)

- JSON → **`map[string]any`** veya endpoint için **hafif struct** (yalnızca bilinen alanlar; davranış yok).
- Generics ile ağır DTO katmanı kurma.
- Hata: `*APIError` (StatusCode, Body).

```go
res, err := client.Contacts.List(ctx, ListParams{Page: 1})
```

## Resource sırası

Http/Auth/Errors → Contacts → Conversations (+ send) → Emails → kalanlar.

## Kurallar

- Context (`context.Context`) tüm public API çağrılarında ilk argüman.
- `go test ./…` yeşil.
- Secrets commit etme.

## Commit

Kullanıcı istemeden commit/push yok.

## Integration tests

- Secrets: gitignored `.env` (see `.env.example`). Never commit tokens.
- Vars: `OMNIDER_BASE_URI`, `OMNIDER_API_TOKEN`, `OMNIDER_REFRESH_TOKEN`.
- Live tests skip when those vars are unset.
