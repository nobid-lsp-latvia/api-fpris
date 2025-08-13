# api-fpris

API for receiving person information

## Built with Azugo Go Web Framework

This project is built using the [Azugo Go Web Framework](https://azugo.io), a powerful and flexible framework for building modern web applications in Go. Check out the [Azugo GitHub page](https://github.com/azugo) for more information and documentation.

## URLs

Health: `/healthz`

## Development

### Prepare dependencies

```sh
go mod download
go generate ./...
```

### Local development

To build in VS Code use `Ctrl`+`Shift`+`B`.

To debug project in VS Code use `F5`.

### Before commit

> CI requires linted, formatted code

You should run:

```sh
gofmt -s -w ./..
```

or

```sh
gofumpt -w ./..
```

and fix any errors reported by

```sh
golangci-lint run
```

## Environment variables

In order to run the service you need configure environment variables. List of environment variables:

| Variable | Description | Default value | Required |
| --- | --- | --- | --- |
| `SERVER_URLS` | An server URL or multiple URLS separated by semicolon to listen on. | 0.0.0.0:8080 | Yes |
| `ENVIRONMENT` | Environment name. Possible values: `Development`, `Staging`, `Production` | `Development` | Yes |
| `BASE_PATH` | Base path for all routes | `/` (or take value from `SERVER_URLS` path if exists) | No |
| `ACCESS_LOG_ENABLED` | Enable access log | `true` | Yes |
| `REVERSE_PROXY_LIMIT` | Limit for reverse proxy. | `1` | No |
| `REVERSE_PROXY_TRUSTED_IPS` | List of trusted IP addresses for reverse proxy. Separated by `;` | `"127.0.0.1"` | No |
| `REVERSE_PROXY_TRUSTED_HEADERS` | List of trusted headers for reverse proxy. Separated by `;` | `X-Real-IP; X-Forwarded-For` | No |
| `LOG_LEVEL` | Minimal log level. Allowed values are `debug`, `info`, `warn`, `error`, `fatal`, `panic` | `info` | Yes |
| `CACHE_TYPE` | Cache type to use in service. Allowed values are `memory`, `redis`, `redis-cluster`. | `memory` | No |
| `CACHE_TTL` | Duration on how long to keep items in cache. Defaults to 0 meaning to never expire. | `0` | No |
| `CACHE_KEY_PREFIX` | Prefix all cache keys with specified value. | `""` | No |
| `CACHE_CONNECTION` | If other than memory cache is used specifies connection string on how to connect to cache storage. | `""` | No |
| `CACHE_PASSWORD` / `CACHE_PASSWORD_FILE` | Password to use in connection string. | `""` | No |
| `PMLP_URL` | PMLP service URL | `""` | Yes |
| `PMLP_CERTIFICATE_FILE` | location of PMLP provided certificte file. **MUST be in PEM format.** | `""` | Yes |
| `PMLP_CERTIFICATE_PASSWORD` | Password of PMLP PEM file |  | Yes |
| `PMLP_SKIP_TLS_VERIFY` | Ignore TLS certificate validation, `boolean` | `true` | Yes |
| `IDAUTH_URL` | Authentication service URL | `""` | Yes |
| `IDAUTH_CLIENT_ID` | `api-fpris` id registrated in idAuth service | `""` | Yes |
| `IDAUTH_CLIENT_SECRET` | `api-fpris` secret registrated in idAuth service | `""` | Yes |

### Local example

In local development you must create `.env` file in the root of the project. Example:

```sh
ENVIRONMENT=Development
BASE_PATH=/
LOG_LEVEL=debug

PMLP_URL=
PMLP_CERTIFICATE_FILE=
PMLP_CERTIFICATE_PASSWORD=
PMLP_SKIP_TLS_VERIFY=true
IDAUTH_URL=
IDAUTH_CLIENT_ID=
IDAUTH_CLIENT_SECRET=
```

## Request for mdl data from fpris

### Request

```bash
GET {host}/1.0/pid
```

### Authorization

```bash
Authorization: Bearer {token}
```

### Response

JSON object

```json
{
  "given_name": "tstr", 
  "family_name": "tstr",
  "nationality": "tstr", 
  "birth_date": "full-date",
  "personal_administrative_number": "tstr", 
  "birth_place": "tstr", 
  "birth_country": "tstr", 
  "issuing_authority": "Pilsonības un migrācijas lietu pārvalde", 
  "issuing_country": "LV", 
  "issuance_date": "tdate or full-date", 
  "expiry_date": "tdate or full-date", 
  "age_over_18": "bool" 
}
```

#### Encoding reqirements

- `tstr`, `uint`, `bstr`, `bool` and `tdate` are CDDL representation types defined in [RFC 8610](https://www.rfc-editor.org/rfc/rfc8610.html).
- All attributes having encoding format tstr SHALL have a maximum length of 150 characters
- This document specifies `full-date` as `full-date` = #6.1004(tstr), where tag 1004 is specified in [RFC 8943](https://datatracker.ietf.org/doc/html/rfc8943)
- In accordance with [RFC 8949], Section 3.4.1, a `tdate` attribute shall contain a `date-time` string as specified in [RFC 3339]. In accordance with [RFC 8943], a `full-date` attribute shall contain a `full-date` string as specified in [RFC 3339].
- The following requirements SHALL apply to the representation of dates in attributes, unless otherwise indicated:
  - Fractions of seconds **SHALL NOT** be used;
  - A local offset from UTC SHALL NOT be used; the time-offset defined in [RFC 3339] SHALL be to "Z".
