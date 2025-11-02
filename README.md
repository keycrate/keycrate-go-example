# Keycrate SDK - Go Examples

Simple and full examples for the Keycrate license authentication SDK in Go.

| all examples : | [python](https://github.com/keycrate/keycrate-python-example) | [Node.js](https://github.com/keycrate/keycrate-nodejs-example) | [rust](https://github.com/keycrate/keycrate-rust-example) | [c#](https://github.com/keycrate/keycrate-cs-example) | [java](https://github.com/keycrate/keycrate-java-example) | [go](https://github.com/keycrate/keycrate-go-example) | [browser](https://github.com/keycrate/keycrate-browser-javascript-example) |
| -------------- | ------------------------------------------------------------- | -------------------------------------------------------------- | --------------------------------------------------------- | ----------------------------------------------------- | --------------------------------------------------------- | ----------------------------------------------------- | -------------------------------------------------------------------------- |

## Prerequisites

-   Go 1.21 or higher

## Setup

Install dependencies:

```bash
go mod download
```

## Running

```bash
go run main.go
```

## Examples

-   **Simple Example** - Basic authentication with license key or username/password, plus registration
-   **Full Example** - Includes HWID detection, detailed error handling, and a post-login menu

## Configuration

Update the app ID in `main.go`:

```go
client := keycrate.New(
    "https://api.keycrate.dev",
    "YOUR_APP_ID",
)
```

## Dependencies

-   **github.com/keycrate/keycrate-sdk/sdks/go** - Keycrate SDK
