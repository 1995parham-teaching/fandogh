# The API

The server listens on port 1378. Every path under `/api` needs the header `Authorization: Bearer <accessToken>`, and the token comes from `/login`.

| Method and path | What it does | Answer |
| --- | --- | --- |
| `POST /register` | Adds a user, with a password of 6 to 72 characters. The first one becomes the admin | 201 |
| `POST /login` | Checks the password and gives an `accessToken` | 200 |
| `POST /api/homes` | Adds a home | 201 |
| `GET /api/homes` | Lists the homes in pages | 200 |
| `GET /api/homes/<id>` | Reads one home | 200 |
| `PUT /api/homes/<id>` | Replaces a home | 200 |
| `GET /healthz` | Says that the server is up | 204 |

Put the token in a variable first:

```bash
TOKEN='<accessToken>'
```

## Add a home

```bash
curl http://127.0.0.1:1378/api/homes \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{
    "title": "Cozy apartment",
    "location": "Rome, Italy",
    "description": "A quiet place in the city centre",
    "peoples": 3,
    "room": "living room",
    "bed": "single",
    "rooms": 2,
    "bathrooms": 1,
    "smoking": false,
    "guest": true,
    "pet": false,
    "bills_included": true,
    "contract": "1 year",
    "security_deposit": 1000,
    "price": 800
  }'
```

`bed` is `single` or `double`. To add photos, send `photos`, a list of objects with a `name` and the picture as base64 in `content`.

The answer uses other names than the request, for example `SecurityDeposit`, and it gives `bed` as a number: 1 for single and 2 for double. Copy the `ID` from it for the next requests.

## List the homes

```bash
curl "http://127.0.0.1:1378/api/homes?skip=0&limit=10" -H "Authorization: Bearer $TOKEN"
```

The answer has `homes`, and also `total`, `skip` and `limit` to build the pages.

## Read one home

```bash
curl http://127.0.0.1:1378/api/homes/<id> -H "Authorization: Bearer $TOKEN"
```

## Change a home

Only the owner or an admin can do this. Send **all** the fields of the home, not only the one that changes: a request with only a new price is refused with 400. The photos stay as they are.

```bash
curl -X PUT http://127.0.0.1:1378/api/homes/<id> \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{
    "title": "Cozy apartment",
    "location": "Rome, Italy",
    "description": "A quiet place in the city centre",
    "peoples": 3,
    "room": "living room",
    "bed": "double",
    "rooms": 2,
    "bathrooms": 1,
    "contract": "1 year",
    "security_deposit": 1000,
    "price": 900
  }'
```
