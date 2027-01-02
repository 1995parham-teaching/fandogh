# fandogh

<p align="center">
  <img src=".github/assets/banner.webp" alt="fandogh: a panda gives the key of a hazelnut house to a hazelnut" width="880">
</p>

<p align="center">
  <a href="https://github.com/1995parham-teaching/fandogh/actions/workflows/ci.yaml"><img src="https://img.shields.io/github/actions/workflow/status/1995parham-teaching/fandogh/ci.yaml?branch=main&style=flat-square&label=ci" alt="ci"></a>
  <a href="https://codecov.io/gh/1995parham-teaching/fandogh"><img src="https://img.shields.io/codecov/c/github/1995parham-teaching/fandogh?style=flat-square" alt="coverage"></a>
  <a href="https://github.com/1995parham-teaching/fandogh/blob/main/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/1995parham-teaching/fandogh?style=flat-square" alt="go"></a>
  <a href="https://github.com/1995parham-teaching/fandogh"><img src="https://img.shields.io/github/stars/1995parham-teaching/fandogh?style=flat-square&color=65a30d" alt="stars"></a>
</p>

*Fandogh* (فندق) means hazelnut in Persian. It's the back end of a small website where people rent homes, written to show students what a real service in Go looks like.

- 🔑 **Users and tokens**: register, log in, and send a JWT with each request. The database keeps only a bcrypt hash of each password.
- 🏠 **Homes**: add, list, read and update them, with pages and photos.
- 👮 **Permissions**: only the owner or an admin can change a home.
- 📈 **Easy to watch**: Prometheus metrics, and traces you can open in Jaeger.
- 🧱 **Clear layers**: handlers, stores and models are apart, and [fx](https://github.com/uber-go/fx) connects them.

> [!NOTE]
> This is teaching code, so it stays small. For real users you would add more, for example a limit on wrong logins.

## 🚀 Quick start

You need [Go](https://go.dev/dl/) 1.26 or later, and Docker.

1. Get the code, and start MongoDB, RustFS (storage for the photos) and Jaeger:

   ```bash
   git clone https://github.com/1995parham-teaching/fandogh
   cd fandogh
   docker compose -f deployments/docker-compose.yml up -d --wait
   ```

2. Create the database indexes, and start the server on port 1378:

   ```bash
   go run ./cmd/fandogh migrate
   go run ./cmd/fandogh server
   ```

3. In a second terminal, register. The first user becomes the admin:

   ```bash
   curl http://127.0.0.1:1378/register -H 'Content-Type: application/json' \
     -d '{"email": "ada@example.com", "name": "Ada", "password": "123456"}'
   ```

4. Log in, and copy the `accessToken` from the answer:

   ```bash
   curl http://127.0.0.1:1378/login -H 'Content-Type: application/json' \
     -d '{"email": "ada@example.com", "password": "123456"}'
   ```

5. List the homes with it:

   ```bash
   curl http://127.0.0.1:1378/api/homes -H 'Authorization: Bearer <accessToken>'
   ```

The list is empty, so [add a home](docs/api.md#add-a-home) next. [`api.http`](api.http) has the same requests for your editor.

## 🧭 How a request travels

```mermaid
flowchart LR
  C([curl]) --> E[Echo server]
  E --> J{JWT check}
  J --> H[handler]
  H --> S[store]
  S --> M[(MongoDB)]
  S --> F[(RustFS photos)]
  H -. traces .-> T[Jaeger]
  classDef app fill:#65a30d,stroke:#3f6212,color:#fff
  classDef data fill:#b45309,stroke:#78350f,color:#fff
  classDef out fill:#fde68a,stroke:#b45309,color:#1c1917
  class E,J,H,S app
  class M,F data
  class C,T out
```

| Folder | What is in it |
| --- | --- |
| `cmd/fandogh` | The entry point |
| `internal/cmd` | The commands `server` and `migrate` |
| `internal/http` | The handlers, the requests and answers, the tokens and the server |
| `internal/store` | Reading and writing users and homes |
| `internal/model` | The user and the home |
| `internal/fs`, `internal/db` | The connections to RustFS and MongoDB |
| `internal/config` | The settings and their defaults |

## ⚙️ Settings

The server starts from its defaults, then reads [`configs/config.example.yml`](configs/config.example.yml), and last the environment. In a variable, two underscores go one level down: `FANDOGH_JWT__ACCESS_SECRET` is `jwt.access_secret`.

| Variable | Default | What it sets |
| --- | --- | --- |
| `FANDOGH_JWT__ACCESS_SECRET` | `secret` | The key that signs the tokens |
| `FANDOGH_DATABASE__URL` | `mongodb://127.0.0.1:27017` | The MongoDB server |
| `FANDOGH_DATABASE__NAME` | `fandogh` | The database |
| `FANDOGH_FILE_STORAGE__ENDPOINT` | `127.0.0.1:9000` | The S3 storage for the photos |
| `FANDOGH_FILE_STORAGE__ACCESS_KEY` | `rustfsadmin` | Its access key |
| `FANDOGH_FILE_STORAGE__SECRET_KEY` | `rustfsadmin` | Its secret key |
| `FANDOGH_MONITORING__ADDRESS` | `:8080` | Where the metrics are |
| `FANDOGH_TELEMETRY__TRACE__ENABLED` | `true` | Send traces to Jaeger |
| `FANDOGH_LOGGER__LEVEL` | `info` | How much it logs |

> [!IMPORTANT]
> Everybody can read the default token key in this file, so set your own before another person can reach the server.

## 📈 Look inside

While the server runs, the metrics are at <http://127.0.0.1:8080/metrics>, and the traces are in Jaeger at <http://127.0.0.1:16686>.

## 🛠️ Development

```bash
go test ./...        # the store tests need the services from step 1
golangci-lint run
docker build -t fandogh -f build/package/Dockerfile .
```

Stop the services, and delete their data, with `docker compose -f deployments/docker-compose.yml down --volumes`.

## License

[GPL-3.0](LICENSE). The illustration in the banner was made with an image model.
