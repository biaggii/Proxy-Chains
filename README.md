<div align="center">
  <h1>ChainPort Gateway</h1>
  <p><strong>Desktop proxy manager for Base Nodes and multi-hop proxy Chains.</strong></p>
  <p>Import subscriptions or share links, test proxy connectivity, build ordered proxy routes, and optionally route system traffic through TUN.</p>
  <p>
    <a href="https://github.com/biaggii/Proxy-Chains/releases">Download</a> ·
    <a href="https://github.com/biaggii/Proxy-Chains/issues">Report a problem</a>
  </p>
</div>

## Features

- **Multiple proxy cores** — use sing-box, Xray or Mihomo with a locally installed core executable.
- **Base Nodes** — manage SOCKS5, HTTP(S), VMess, VLESS, Trojan, Shadowsocks and supported subscription nodes.
- **Subscriptions** — import Clash YAML or share-link subscriptions and refresh them on demand or automatically.
- **Share links** — import from the clipboard with `Ctrl+V`; export selected nodes with `Ctrl+C`. Supports multiple links at once.
- **Node groups** — organize manually managed nodes into custom groups without mixing them with subscription sources.
- **Multi-hop Chains** — arrange Base Nodes in Entry-to-Exit order and give each Chain its own local listener.
- **Connection tests** — run TCP ping and Core-backed real-delay tests; sort nodes by TCP ping or group.
- **Mixed local proxy** — use a single SOCKS/HTTP-compatible listener. The default address is `127.0.0.1:10800` and the port can be changed from the Base Nodes toolbar.
- **TUN mode** — bind TUN to a Base Node or an entire Chain when supported by the selected core and operating system.
- **Profiles and backups** — keep separate workspaces, move the data directory, export preferences, and create password-encrypted full-profile backups.
- **Local credential storage** — node credentials are stored in the operating system credential vault rather than in plain-text workspace records.
- **Logs** — inspect core output and runtime events inside ChainPort.

## Download and install

Download a published package for your operating system and CPU architecture from the [GitHub Releases page](https://github.com/biaggii/Proxy-Chains/releases). The release assets are the source of truth for which platforms and formats are available for each version.

| Platform | Package | Installation |
| --- | --- | --- |
| Windows | Release installer/package for the matching architecture | Download and run the published installer, or extract the archive if the release provides one. |
| Linux | DEB, RPM, AppImage or archive when published | Install the package for your distribution, or make an AppImage executable before launching it. |
| macOS | Only if a macOS package is published for that release | Download the matching Intel or Apple Silicon package. |

ChainPort does not bundle sing-box, Xray or Mihomo. Install the core you want to use separately, then open **Settings → Core Engine → Core executable path → Browse** and select its executable.

## Quick start

1. Install and launch ChainPort Gateway.
2. Open **Settings** and select sing-box, Xray or Mihomo.
3. Browse to the matching core executable.
4. Add Base Nodes by importing a subscription, pasting share links, or creating a node manually.
5. Select a Base Node and press **Enter** or double-click it to set it as Active. A single click only selects the row.
6. Press **Start**. ChainPort starts the selected core and exposes the shared local proxy listener.
7. Configure your browser or application to use `127.0.0.1:10800` (or the Mixed port you selected).

## Import and export proxies

### Paste share links

Copy one or more proxy links from another application, select the Base Nodes page, and press `Ctrl+V` or choose **Paste links**. Each valid line is imported as a Base Node; invalid lines are reported separately.

Supported link formats include SOCKS, HTTP(S), VMess, VLESS, Trojan and Shadowsocks.

### Export share links

Select one or more Base Nodes and press `Ctrl+C`, or right-click the selection and choose **Export share links to clipboard**. Multiple nodes are copied as newline-separated links.

Share links can contain usernames, passwords or UUIDs. Treat copied links as credentials and do not post them publicly.

### Subscription URLs

Open **Subscriptions**, add a subscription URL, and choose its update interval. ChainPort supports Clash YAML and supported share-link subscription payloads. Use Refresh to update a subscription immediately.

## Organize Base Nodes

- Click a row once to select it; this does not change the Active Node.
- Double-click a row or select one row and press `Enter` to set it as Active.
- Use `Ctrl`/`⌘` to select multiple rows, `Shift` to select a range, and `Ctrl+A`/`⌘+A` to select all visible rows.
- Press `Delete` or `Backspace` to delete selected nodes.
- Right-click a node for actions such as **Set as active**, **Edit**, **Clone**, **Move to group**, tests, share-link export and deletion.
- Create custom groups to organize manually managed nodes. Subscription groups remain associated with their subscription source.

## Build a multi-hop Chain

1. Open the **Chain** tab.
2. Choose **Create Chain**.
3. Add Base Nodes to the route and arrange them in the required Entry-to-Exit order.
4. Set the Chain name and local listening port, then save.
5. Start the core to use the Chain listener.

A Chain is an ordered route made from existing Base Nodes. Each saved Chain has its own local listener. A Chain can also be selected as the TUN route target where supported.

## Test nodes

- **TCP Ping** measures the time to establish a TCP connection to the node endpoint. DNS resolution is excluded from the displayed connect time.
- **Real Delay** starts a temporary core route and sends HTTP requests through the selected proxy nodes. It measures end-to-end proxy response time rather than only the TCP handshake.
- Run tests from the node context menu. Results appear in the TCP Ping and Real Delay columns; click the TCP Ping or Group / Source header to sort.

## TUN and network settings

ChainPort can bind TUN to a Base Node or a complete Chain. TUN availability and required privileges depend on the operating system and selected core. Start with the ordinary local Mixed listener if you do not need system-wide routing.

Settings include:

- Shared listener host and DNS settings.
- UDP forwarding, IPv6, sniffing, LAN access, multiplexing, TLS and QUIC options.
- Core executable path and log level.
- Application startup and tray behavior.
- Independent profiles, data-location migration, settings export/import and encrypted full-profile backup/restore.

The WebView hardware-acceleration option is shown on Linux builds using WebKitGTK. Changes to that option require restarting ChainPort.

## Data and privacy

Workspace data is stored locally. Credentials are kept in the operating system credential vault; full-profile backups include credentials only inside a password-encrypted backup. Share links copied to the clipboard may contain credentials, so handle them as secrets.

## Troubleshooting

- **Core does not start:** confirm the selected core executable exists and is compatible with the selected core type. Open **Logs** for the startup error.
- **Local proxy does not connect:** confirm ChainPort is Running and that your application uses the configured Mixed listener host and port.
- **TUN does not start:** check operating-system permissions and the selected core's TUN support. Try the local Mixed listener to separate core connectivity from TUN setup.
- **Subscription contains invalid nodes:** open the subscription details and review its parse errors; unsupported or malformed lines are skipped.

## Support

- [Issues and bug reports](https://github.com/biaggii/Proxy-Chains/issues)
- [Releases](https://github.com/biaggii/Proxy-Chains/releases)

## Legacy Python edition

The previous Python/PySide6 source is preserved on the [`backup/main-before-go-wails3-20261119` branch](https://github.com/biaggii/Proxy-Chains/tree/backup/main-before-go-wails3-20261119). New development takes place in the Go + Wails application.
