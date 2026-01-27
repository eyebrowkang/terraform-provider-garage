# Terraform Provider Garage

Terraform provider for managing [Garage](https://garagehq.deuxfleurs.fr/) resources via the admin API. Garage is an open-source, self-hosted, S3-compatible distributed object storage service designed for self-hosting.

## Coverage

This provider currently covers a subset of the Garage admin API: access keys, buckets, bucket aliases, and bucket key permissions. Other admin endpoints (cluster, layout, node, tokens, metrics, etc.) are not exposed.

## Resources

- `garage_access_key` - Manages access keys
- `garage_bucket` - Manages buckets
- `garage_bucket_alias` - Manages bucket aliases (global or local)
- `garage_bucket_key_permission` - Manages access key permissions on buckets

## Data Sources

- `garage_access_key` - Fetches access key information
- `garage_bucket` - Fetches bucket information

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.0
- [Go](https://golang.org/doc/install) >= 1.25

## Configuration

The provider can be configured via HCL attributes or environment variables:

| Attribute  | Environment Variable | Description                           | Required |
|------------|---------------------|---------------------------------------|----------|
| `endpoint` | `GARAGE_ENDPOINT`   | Garage admin API endpoint             | Yes      |
| `token`    | `GARAGE_TOKEN`      | Garage admin API token                | Yes      |
| `insecure` | `GARAGE_INSECURE`   | Skip TLS verification                 | No       |
| `timeout`  | `GARAGE_TIMEOUT`    | HTTP client timeout (e.g. `30s`)      | No       |

### Example

```hcl
provider "garage" {
  endpoint = "https://garage.example.com"
  token    = var.garage_admin_token
}
```

## Building The Provider

1. Clone the repository
1. Enter the repository directory
1. Build the provider using the Go `install` command:

```shell
go install
```

## Adding Dependencies

This provider uses [Go modules](https://github.com/golang/go/wiki/Modules).
Please see the Go documentation for the most up to date information about using Go modules.

To add a new dependency `github.com/author/dependency` to your Terraform provider:

```shell
go get github.com/author/dependency
go mod tidy
```

Then commit the changes to `go.mod` and `go.sum`.

## Developing the Provider

If you wish to work on the provider, you'll first need [Go](http://www.golang.org) installed on your machine (see [Requirements](#requirements) above).

To compile the provider, run `go install`. This will build the provider and put the provider binary in the `$GOPATH/bin` directory.

To generate or update documentation, run `make generate`.

In order to run the full suite of Acceptance tests, run `make testacc`.

*Note:* Acceptance tests create real resources and require a running Garage instance.

```shell
export GARAGE_ENDPOINT="http://localhost:3903"
export GARAGE_TOKEN="your-admin-token"
make testacc
```
