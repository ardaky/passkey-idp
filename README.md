# passkey-idp

Parolasız (passkey / WebAuthn) girişli bir kimlik sunucusu. Diğer uygulamalar
OpenID Connect ile bu sunucuya bağlanıp "bu hesapla giriş yap" özelliği
kullanabilir. İlk istemci uygulama dönen QR kodlu bir yoklama sistemi olacak.

## Durum

Faz 0: geliştirme ortamı ve proje iskeleti.

## Çalıştırma

```bash
docker compose up -d      # PostgreSQL
go run ./cmd/passkey-idp  # sunucu, :8080
curl localhost:8080/healthz
```

## Klasörler

| Klasör | İçerik |
|---|---|
| `cmd/passkey-idp/` | Programın giriş noktası |
| `internal/httpapi/` | HTTP uçları |
