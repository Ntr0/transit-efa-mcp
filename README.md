# transit-efa-mcp

MCP server for querying German public transit data via EFA (Elektronische Fahrplanauskunft) API.

## Features

- **search_stops** - Search for transit stops by name
- **get_stop** - Get details of a specific stop by ID
- **get_departures** - Get upcoming departures from a stop
- **plan_route** - Plan a route between two stops

## Installation

```bash
# Build and install to ~/.local/bin
make install

# Add to Claude Code
claude mcp add transit-efa ~/.local/bin/transit-efa-mcp
```

Or manually add to `~/.claude.json`:

```json
{
  "mcpServers": {
    "transit-efa": {
      "command": "/home/user/.local/bin/transit-efa-mcp"
    }
  }
}
```

## Configuration

All tools accept an optional `provider_url` parameter to use a different EFA provider. Default is `https://efa.de/efa/`.

Some other EFA providers:
- VVS (Stuttgart): `https://www2.vvs.de/vvs/`
- MVV (Munich): `https://efa.mvv-muenchen.de/mvv/`
- VRR (Ruhr): `https://app.vrr.de/standard/`

## Build

```bash
make build    # Build binary
make clean    # Remove binary
make install  # Build and install to ~/.local/bin
```

## License

MIT
