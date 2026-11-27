# Pokedex CLI

A command-line Pokedex written in Go for the Boot.dev project, using PokeAPI.

## Run

Use the Go version specified in `go.mod`:

```sh
go run .
```

## Commands

| Command | Description |
| --- | --- |
| `help` | List available commands. |
| `map` | Show the next page of location areas. |
| `mapb` | Show the previous page of location areas. |
| `explore <area>` | List Pokemon found in a location area. |
| `catch <pokemon>` | Attempt to catch a Pokemon. |
| `exit` | Close the application. |

Location and Pokemon requests require an internet connection. Caught Pokemon
are stored in memory for the current session.

## Tests

```sh
go test ./...
```

The project includes input parsing tests and a separate in-memory cache package
with expiration tests. The cache is not yet connected to the API requests.
