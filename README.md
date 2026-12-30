# notorgo

A self-hosted server for customer messages by email, WhatsApp and push. It covers contacts, events, segments, broadcasts and journeys, and ships a dashboard, a REST API and an MCP server.

## Requirements

Go 1.27, Node 24, pnpm and Docker.

## Run it

```sh
make dev build
cp .env.example .env
sed -i.bak "s|^SECRET_KEY=.*|SECRET_KEY=$(openssl rand -base64 32)|" .env && rm .env.bak
set -a; . ./.env; set +a
bin/notorgo migrate
bin/notorgo user create ada@example.test admin
bin/notorgo serve
bin/notorgo worker
```

`serve` and `worker` are two processes. Give each its own `METRICS_LISTEN` port on the same host.

- The dashboard is at `http://localhost:8080`. Run `pnpm dev` in `web` to work on it.
- The API docs are in the dashboard at `/reference`, or as OpenAPI at `/openapi.json`.
- Local email goes to Mailpit at `http://localhost:8035`. Add an SMTP mailer in the settings with the host `localhost`, the port `1035` and no encryption.
- The local bucket is `http://localhost:8333`, and its name, access key and secret are all `notorgo`.

In production you need Postgres 18. Use the Linux binary (amd64) of a release or build the image with `docker build -f ops/Dockerfile .`.

## Use it

Add a mailer and the default senders in the settings, then create an API key there or with `bin/notorgo key create my-app read write send`.

```sh
curl localhost:8080/v1/messages \
  -H "Authorization: Bearer $KEY" -H 'Content-Type: application/json' \
  -d '{"to": "ada@example.test", "subject": "Hello", "html": "<p>Hi Ada</p>"}'
```

Every endpoint is in the API reference at `/reference`. MCP uses the same key:

```sh
claude mcp add --transport http notorgo http://localhost:8080/mcp --header "Authorization: Bearer $KEY"
```

## Configuration

| Variable | Default | |
|---|---|---|
| `DATABASE_URL` | | Required. Add `?pool_max_conns=20` to set the connections per process |
| `SECRET_KEY` | | Required, at least 32 characters. Saved credentials are encrypted with it and must be entered again after a change |
| `APP_URL` | | Required. The address of the dashboard, the API and MCP |
| `PUBLIC_URL` | `APP_URL` | The address of the preferences page and the tracked WhatsApp links |
| `DEFAULT_LOCALE` | `en` | Required in every template |
| `LISTEN` | `:8080` | |
| `METRICS_LISTEN` | `:9090` | Prometheus metrics |
| `WHATSAPP_API_URL` | `https://graph.facebook.com/v27.0` | |
| `FIREBASE_API_URL` | `https://fcm.googleapis.com` | |

## Providers

Connect them in the settings. AWS and Meta need an `https` address in `APP_URL` for their webhooks.

### SES

- Permissions: `AmazonSESFullAccess` and `AmazonSNSFullAccess`. Leave the access key empty to use the AWS environment of the server.
- Use "Set up events" to receive deliveries, bounces and complaints, and again after you change the region or the configuration set.
- For your own SNS topic, subscribe `<APP_URL>/webhooks/ses` to it without raw message delivery.
- Turn off the account suppression list on your own configuration set. Otherwise SES still blocks an address that you unblock in notorgo.

### WhatsApp

- Token permissions: `whatsapp_business_messaging` and `whatsapp_business_management`.
- Copy the callback URL and the verify token from "Set up webhook" to your Meta app.
- A message with a `topic` needs a marketing template. Without one it needs a utility template.

### Push

- Use the JSON key of a Firebase service account with the role "Firebase Cloud Messaging API Admin".
- Upload your APNs key in the Firebase console to send to iOS.

### Images

- Use any S3-compatible bucket. `images/` must be readable by everyone, and imported CSV files are stored encrypted under `imports/` for 30 days.
- Permissions: `s3:PutObject`, `s3:GetObject` and `s3:DeleteObject`.
- Set the CDN address before you send emails, since links in saved templates are not changed later.

## License

MIT
