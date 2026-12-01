[English](/README.md) | [中文](/README.zh_CN.md) | [Español](/README.es_ES.md) | [Русский](/README.ru_RU.md) | [فارسی](/README.fa_IR.md) | [العربية](/README.ar_EG.md)

<p align="center">
  <picture>
    <img alt="tx-ui" src="./media/tx-ui-dark.png" style="width:512px;height:512px;">
  </picture>
</p>

**An Advanced Web Panel • Built on Xray Core**
**This project is a fork of 3x-ui panel.**

[![](https://img.shields.io/github/v/release/Incognito-Coder/tx-ui.svg)](https://github.com/Incognito-Coder/tx-ui/releases)
[![](https://img.shields.io/github/actions/workflow/status/Incognito-Coder/tx-ui/release.yml.svg)](#)
[![GO Version](https://img.shields.io/github/go-mod/go-version/Incognito-Coder/tx-ui.svg)](#)
[![Downloads](https://img.shields.io/github/downloads/Incognito-Coder/tx-ui/total.svg)](#)
[![License](https://img.shields.io/badge/license-GPL%20V3-blue.svg?longCache=true)](https://www.gnu.org/licenses/gpl-3.0.en.html)

> **Disclaimer:** This project is only for personal learning and communication, please do not use it for illegal
> purposes, please do not use it in a production environment

**If this project is helpful to you, you may wish to give it a**:star2:

**USDT(TON):** ```UQD6dwK0jcZuJfH-xMPu4HcnXru9xMKVIzTy_2oZZm-HZzCl```

## Install & Upgrade

```sh
bash <(curl -Ls https://raw.githubusercontent.com/Incognito-Coder/tx-ui/master/install.sh)
```

For OpenWrt routers / POSIX `sh` (musl libc, BusyBox `ash`, no `bash` needed):

```sh
wget -qO- https://raw.githubusercontent.com/Incognito-Coder/tx-ui/master/install.sh | sh
# or with curl:
curl -Ls https://raw.githubusercontent.com/Incognito-Coder/tx-ui/master/install.sh | sh
```

## SSL Certificate

<details>
  <summary>Click for SSL Certificate details</summary>

### ACME

To manage SSL certificates using ACME:

1. Ensure your domain is correctly resolved to the server.
2. Run the `x-ui` command in the terminal, then choose `SSL Certificate Management`.
3. You will be presented with the following options:

    - **Get SSL:** Obtain SSL certificates.
    - **Revoke:** Revoke existing SSL certificates.
    - **Force Renew:** Force renewal of SSL certificates.
    - **Show Existing Domains:** Display all domain certificates available on the server.
    - **Set Certificate Paths for the Panel:** Specify the certificate for your domain to be used by the panel.

### Certbot

To install and use Certbot:

```sh
apt-get install certbot -y
certbot certonly --standalone --agree-tos --register-unsafely-without-email -d yourdomain.com
certbot renew --dry-run
```

### Cloudflare

The management script includes a built-in SSL certificate application for Cloudflare. To use this script to apply for a
certificate, you need the following:

- Cloudflare registered email
- Cloudflare Global API Key
- The domain name must be resolved to the current server through Cloudflare

**How to get the Cloudflare Global API Key:**

1. Run the `x-ui` command in the terminal, then choose `Cloudflare SSL Certificate`.
2. Visit the link: [Cloudflare API Tokens](https://dash.cloudflare.com/profile/api-tokens).
3. Click on "View Global API Key" (see the screenshot below):
   ![](media/APIKey1.PNG)
4. You may need to re-authenticate your account. After that, the API Key will be shown (see the screenshot below):
   ![](media/APIKey2.png)

When using, just enter your `domain name`, `email`, and `API KEY`. The diagram is as follows:
![](media/DetailEnter.png)


</details>

## Manual Install & Upgrade

<details>
  <summary>Click for manual install details</summary>

#### Usage

1. To download the latest version of the compressed package directly to your server or OpenWrt router, run the following command:

```sh
ARCH=$(uname -m)
case "${ARCH}" in
  x86_64 | x64 | amd64) XUI_ARCH="amd64" ;;
  i*86 | x86) XUI_ARCH="386" ;;
  armv8* | armv8 | arm64 | aarch64) XUI_ARCH="arm64" ;;
  armv7* | armv7) XUI_ARCH="armv7" ;;
  armv6* | armv6) XUI_ARCH="armv6" ;;
  armv5* | armv5) XUI_ARCH="armv5" ;;
  riscv64) XUI_ARCH="riscv64" ;;
  ppc64le | powerpc64le) XUI_ARCH="ppc64le" ;;
  loongarch64 | loong64) XUI_ARCH="loong64" ;;
  s390x) XUI_ARCH="s390x" ;;
  mips64el) XUI_ARCH="mips64le" ;;
  mips64)
    if printf '\1' | od -to1 2>/dev/null | head -n1 | grep -q '001$'; then XUI_ARCH="mips64le"; else XUI_ARCH="mips64"; fi
    ;;
  mipsel) XUI_ARCH="mipsle" ;;
  mips)
    if [ -f /etc/openwrt_release ] && grep -qiE "mipsel|ramips|mt7621|mt7620|mt76x8" /etc/openwrt_release 2>/dev/null; then
      XUI_ARCH="mipsle"
    elif printf '\1' | od -to1 2>/dev/null | head -n1 | grep -q '001$'; then
      XUI_ARCH="mipsle"
    else
      XUI_ARCH="mips"
    fi
    ;;
  *) XUI_ARCH="amd64" ;;
esac

# Tip: On OpenWrt routers with limited flash, cd /tmp before downloading
wget https://github.com/Incognito-Coder/tx-ui/releases/latest/download/x-ui-linux-${XUI_ARCH}.tar.gz
```

2. Once the compressed package is downloaded, execute the following commands to install or upgrade x-ui (supports both `systemd` Linux and OpenWrt `procd`):

```sh
# Ensure XUI_ARCH is set as in step 1, then run in the download directory:
rm -rf x-ui/ /usr/local/x-ui/ /usr/bin/x-ui
tar zxvf x-ui-linux-${XUI_ARCH}.tar.gz
chmod +x x-ui/x-ui x-ui/bin/* x-ui/x-ui.sh x-ui/x-ui.init 2>/dev/null || true
cp -f x-ui/x-ui.sh /usr/bin/x-ui
mkdir -p /usr/local /etc/x-ui

if [ -f /etc/openwrt_release ] || { [ -x /sbin/procd ] && ! command -v systemctl >/dev/null 2>&1; }; then
  # OpenWrt prerequisites (if missing): opkg update && opkg install ca-bundle
  cp -f x-ui/x-ui.init /etc/init.d/x-ui
  chmod +x /etc/init.d/x-ui
  mv x-ui/ /usr/local/
  /etc/init.d/x-ui enable
  /etc/init.d/x-ui restart
else
  cp -f x-ui/x-ui.service /etc/systemd/system/
  mv x-ui/ /usr/local/
  systemctl daemon-reload
  systemctl enable x-ui
  systemctl restart x-ui
fi
```

</details>

## Install with Docker

<details>
  <summary>Click for Docker details</summary>

#### Usage

1. **Install Docker:**

   ```sh
   bash <(curl -sSL https://get.docker.com)
   ```

2. **Clone the Project Repository:**

   ```sh
   git clone https://github.com/Incognito-Coder/tx-ui.git
   cd tx-ui
   ```

3. **Start the Service:**

   ```sh
   docker compose up -d
   ```

Add ```--pull always``` flag to make docker automatically recreate container if a newer image is pulled.
See https://docs.docker.com/reference/cli/docker/container/run/#pull for more info.

**OR**

   ```sh
   docker run -itd \
      -e XRAY_VMESS_AEAD_FORCED=false \
      -v $PWD/db/:/etc/x-ui/ \
      -v $PWD/cert/:/root/cert/ \
      --network=host \
      --restart=unless-stopped \
      --name tx-ui \
      ghcr.io/incognitocoder/tx-ui:latest
   ```

4. **Update to the Latest Version:**

   ```sh
   cd tx-ui
   docker compose down
   docker compose pull tx-ui
   docker compose up -d
   ```

5. **Remove tx-ui from Docker:**

   ```sh
   docker stop tx-ui
   docker rm tx-ui
   cd --
   rm -r tx-ui
   ```

</details>

## Nginx Settings

<details>
  <summary>Click for Reverse Proxy Configuration</summary>

#### Nginx Reverse Proxy

```nginx
location / {
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header Host $http_host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header Range $http_range;
    proxy_set_header If-Range $http_if_range; 
    proxy_redirect off;
    proxy_pass http://127.0.0.1:2053;
}
```

#### Nginx sub-path

- Ensure that the "URI Path" in the `/sub` panel settings is the same.
- The `url` in the panel settings needs to end with `/`.

```nginx
location /sub {
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header Host $http_host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header Range $http_range;
    proxy_set_header If-Range $http_if_range; 
    proxy_redirect off;
    proxy_pass http://127.0.0.1:2053;
}
```

</details>

## Recommended OS

- Ubuntu 22.04+
- Debian 12+
- CentOS 8+
- OpenEuler 22.03+
- Fedora 36+
- Arch Linux
- Parch Linux
- Manjaro
- Armbian
- AlmaLinux 9.5+
- Rocky Linux 9.5+
- Oracle Linux 8+
- OpenSUSE Tubleweed
- Amazon Linux 2023
- Windows x64 / x86 / ARM64
- macOS (Intel & Apple Silicon M1/M2/M3/M4)
- FreeBSD
- OpenBSD

## Supported Architectures and Devices

<details>
  <summary>Click for Supported Architectures and devices details</summary>

Our platform offers compatibility with a diverse range of architectures and devices, ensuring flexibility across various
computing environments. The following are key architectures that we support:

- **amd64**: This prevalent architecture is the standard for personal computers and servers, accommodating most modern
  operating systems seamlessly.

- **x86 / i386**: Widely adopted in desktop and laptop computers, this architecture enjoys broad support from numerous
  operating systems and applications, including Windows, macOS, Linux, FreeBSD, and OpenBSD systems.

- **armv8 / arm64 / aarch64**: Tailored for contemporary mobile, desktop, and embedded devices (Apple Silicon M1/M2/M3/M4, Raspberry Pi 4/5, Orange Pi 3/5, etc.).

- **armv7 / arm / arm32**: Serving as the architecture for mobile and embedded devices like Orange Pi Zero LTS, Orange Pi PC Plus, Raspberry Pi 2/3, among others.

- **armv6 / arm / arm32**: Geared towards low-power embedded devices (Raspberry Pi 1, Raspberry Pi Zero/Zero W).

- **armv5 / arm / arm32**: An older architecture primarily associated with legacy embedded devices.

- **mips64 / mips64le / mips32 / mips32le**: MIPS architectures for routers, networking hardware (OpenWrt/embedded Linux platforms), and enterprise systems.

- **riscv64**: 64-bit RISC-V open instruction set architecture for modern embedded hardware and single-board computers (SiFive, Milk-V, StarFive).

- **ppc64 / ppc64le**: 64-bit PowerPC architecture for enterprise servers (IBM Power systems).

- **s390x**: This architecture is commonly used in IBM mainframe computers and offers high performance and reliability for enterprise workloads.

- **loong64**: 64-bit LoongArch architecture for Loongson platforms.

</details>

## Languages

- Arabic
- English
- Persian
- Traditional Chinese
- Simplified Chinese
- Japanese
- Russian
- Vietnamese
- Spanish
- Indonesian
- Ukrainian
- Turkish
- Português (Brazil)

## Features

- **Remote Nodes & Multi-Panel Host Isolation (`/panel/nodes`)**: Connect external edge servers running `x-ui node` while keeping client records, quotas, expirations, online limits, and subscriptions centralized on the panel. Supports port-scoped node services (`x-ui-node-<port>`), isolated data/config/log directories (`/etc/x-ui/node-<port>`), multiple independent panels sharing one node host, single-RTT telemetry + batched traffic sync, and in-panel Xray log streaming/tailing.
- **Terminal Node Control & Safe SQLite ↔ PostgreSQL Migration**: Manage single or multi-port node daemons from CLI (`x-ui node list|status|start|stop|restart|enable|disable|log|info|uninstall`, interactive Menu Option 29) across `systemd`, OpenWrt `procd`, and Alpine `openrc`. Migrate and switch database engines safely via `x-ui migrate sqlite-to-pg`, `x-ui migrate pg-to-sqlite`, and `x-ui migrate test-pg` with pre-switch connectivity verification and full boolean fidelity.
- **In-Panel Live Subscription Template Editor**: Built-in CodeMirror code editor with upload support (`sub.html`/`.tpl`), real-time sandbox preview iframe (`/previewSubTemplate`), Go template and HTML syntax highlighting, instant syntax validation, and atomic hot-apply without restarting.
- **PostgreSQL Multi-Engine Database Support (GORM)**: First-class PostgreSQL support alongside SQLite with high-concurrency connection pooling, configurable via `XUI_DB_TYPE=postgres`, `XUI_DB_POSTGRES_DSN`, or interactive CLI (`x-ui database` / `x-ui migrate`).
- **Hardened Multi-Staff RBAC Management & Inbound Scoping**: Granular multi-user access control (`admin`, `staff`, `viewer` roles) with fail-closed defaults, quick permission presets, multi-select `AllowedInbounds` scoping, operational permissions (logs, database backup/restore, Xray control, Geo updates, traffic reset, link viewing), self-service password change (`/panel/setting/updateSelfPassword`), last-admin protection, and custom 403 Forbidden pages.
- **Direct Client Connection URI & QR Access**: Viewers and staff can directly copy connection URIs (`vless://`, `vmess://`, `trojan://`, `wg://`, etc.) or generate single/multi-inbound QR code modals directly from the clients table.
- **WireGuard Outbound Parser (`wireguard://` & `.conf`)**: Direct `.conf` file upload and automatic parsing in the Outbound modal for WireGuard configurations.
- **One-Click Factory Reset in CLI & Web UI**: Complete database purge and re-initialization via `x-ui reset`, CLI Option 28, or Web UI Database Maintenance with automatic session destruction.
- **Pure-Go SQLite Driver for CGO_ENABLED=0 Cross-Compilation**: Automatic dual SQLite driver architecture (`gorm.io/driver/sqlite` with CGO, `github.com/glebarez/sqlite` pure-Go fallback for `CGO_ENABLED=0`), ensuring error-free cross-compilation without C cross-compilers.
- **AmneziaWG Protocol Support (AWG 3.1)**: Native runner and kernel integration, configurable DPI-resistant junk packet obfuscation (`jc`, `jmin`, `jmax`, `s1`-`s4`, `h1`-`h4`), RFC 7748 Curve25519 keypair generation, one-click `.conf` client configuration download, and mobile share links (`vpn://`, `wireguard://`).
- **MTProto Proxy with FakeTLS**: Native `mtg` multi-tenant sidecar runner, automated FakeTLS secret generation with domain camouflage (`ee...`/`dd...`), direct Telegram connection links (`tg://proxy`, `t.me/proxy`), and QR codes.
- **External Proxy Endpoint Overrides**: Configurable ingress host and port applied across WireGuard/AmneziaWG `.conf` files, `vpn://` / `wireguard://` share links, and Telegram `tg://proxy` URIs.
- **Interactive In-Panel API Documentation (`/panel/docs`)**: Explore, search, copy endpoints, and view live cURL and code snippets directly inside the web UI.
- **Automatic & Manual Config State Rollback**: Pre-flight verification, instant core exit detection, and automatic recovery to `config.json.last_working` preventing service disruptions.
- **Updated Xray Core (v26.11.9)**: Integrated modern uTLS fingerprints with `hellochrome_155`, expanded TUN WFP leak protection (`all`, `allexceptlan`, `icmp`, ports, port ranges, CIDR prefixes), Freedom outbound `finalRules` with configurable `delay` and granular `logLevel`, optimized XDRIVE Google Drive transport backend with pre-warmed pools and automatic slot defaults, and increased VLESS Mux default concurrency (128 / 1024).
- **Protocol-Separated Client Credentials**: Dedicated, isolated password generation and persistence for Trojan, Shadowsocks 2022 (strict 16/32-byte Base64 key generator & auto-repair), MASQUE, Hysteria, MTProto, and WireGuard/AmneziaWG.
- **Connected Devices Management**: Track and manage connected devices (IP, client app, OS, user-agent, last seen) per client with history clearing.
- **Database Health & Maintenance**: In-panel SQLite & PostgreSQL diagnostics, WAL truncation, PRAGMA optimization, vacuum, and orphaned row cleanup.
- **Modern Fluid UI & Theming**: Dark, Ultra Dark, and comfortable Slate Light themes (`#e8edf4`), high-contrast disabled tags, responsive checklist card tiles, GPU-friendly modal/card styling without heavy backdrop blur lag, visibility-aware polling timers, and responsive mobile controls across nodes, inbounds, and clients.
- **Force HTTPS installation of panel**
- **System Status Monitoring** (CPU, RAM, swap, disk, TCP/UDP sockets, live traffic)
- **Search and filter** within all inbounds and clients
- **Supports multi-user and multi-protocol**: VMess, VLESS, Trojan, Shadowsocks, WireGuard, AmneziaWG (AWG 3.1), MTProto (FakeTLS), MASQUE, Hysteria, Tunnel, Socks, HTTP
- **Supports XTLS native protocols**: RPRX-Direct, Vision, REALITY
- **Traffic statistics, traffic limit, expiration time limit**
- **Customizable Xray configuration templates**
- **Supports HTTPS access panel** (self-provided domain name + SSL certificate)
- **One-Click SSL certificate application and automatic renewal**
- **Complete 100% Internationalization (i18n)** across 13 languages
- **Export/import database from the panel**
- **Built-in application updater**

## Default Panel Settings

<details>
  <summary>Click for default settings details</summary>

### Username, Password, Port, and Web Base Path

If you choose not to modify these settings, they will be generated randomly (this does not apply to Docker).

**Default Settings for Docker:**

- **Username:** admin
- **Password:** admin
- **Port:** 2053

### Database Management:

You can conveniently perform database Backups and Restores directly from the panel.

- **Supported Engines:**
  - **SQLite (Default):** `/etc/x-ui/x-ui.db`
  - **PostgreSQL:** Configure via `x-ui database` or environment variables
- **CLI Database & Migration:** Run `x-ui database` (Option 27 in `x-ui.sh`) to configure or switch engines with automatic connectivity checks, `x-ui postgres` to install a local PostgreSQL cluster, or run direct migrations via `x-ui migrate sqlite-to-pg`, `x-ui migrate pg-to-sqlite`, and `x-ui migrate test-pg`.
- **CLI Node Management:** Run `x-ui node <list|status|start|stop|restart|enable|disable|log|info|uninstall>` (or interactive Option 29) to inspect and control multi-port `x-ui-node-<port>` services and legacy node installations from the terminal.
- **Factory Reset:** Run `x-ui reset` (Option 28 in `x-ui.sh`) or use "Factory Reset" in Web UI Settings under Database Maintenance to wipe and re-initialize the database with default admin credentials.

### Web Base Path

1. **Reset Web Base Path:**
    - Open your terminal.
    - Run the `x-ui` command.
    - Select the option to `Reset Web Base Path`.

2. **Generate or Customize Path:**
    - The path will be randomly generated, or you can enter a custom path.

3. **View Current Settings:**
    - To view your current settings, use the `x-ui settings` command in the terminal or `View Current Settings` in
      `x-ui`

### Security Recommendation:

- For enhanced security, use a long, random word in your URL structure.

**Examples:**

- `http://ip:port/*webbasepath*/panel`
- `http://domain:port/*webbasepath*/panel`

</details>

## IP Limit

<details>
  <summary>Click for IP limit details</summary>

#### Usage

**Note:** IP Limit won't work correctly when using IP Tunnel.

To enable the IP Limit functionality, you need to install `fail2ban` and its required files by following these steps:

1. Run the `x-ui` command in the terminal, then choose `IP Limit Management`.
2. You will see the following options:

    - **Change Ban Duration:** Adjust the duration of bans.
    - **Unban Everyone:** Lift all current bans.
    - **Check Logs:** Review the logs.
    - **Fail2ban Status:** Check the status of `fail2ban`.
    - **Restart Fail2ban:** Restart the `fail2ban` service.
    - **Uninstall Fail2ban:** Uninstall Fail2ban with configuration.

3. Add a path for the access log on the panel by setting `Xray Configs/log/Access log` to `./access.log` then save and
   restart xray.

</details>

## Telegram Bot

<details>
  <summary>Click for Telegram bot details</summary>

#### Usage

The web panel supports daily traffic, panel login, database backup, system status, client info, and other notification
and functions through the Telegram Bot. To use the bot, you need to set the bot-related parameters in the panel,
including:

- Telegram Token
- Admin Chat ID(s)
- Notification Time (in cron syntax)
- Expiration Date Notification
- Traffic Cap Notification
- Database Backup
- CPU Load Notification

**Reference syntax:**

- `30 * * * * *` - Notify at the 30s of each point
- `0 */10 * * * *` - Notify at the first second of each 10 minutes
- `@hourly` - Hourly notification
- `@daily` - Daily notification (00:00 in the morning)
- `@weekly` - weekly notification
- `@every 8h` - Notify every 8 hours

### Telegram Bot Features

- Report periodic
- Login notification
- CPU threshold notification
- Threshold for Expiration time and Traffic to report in advance
- Support client report menu if client's telegram username added to the user's configurations
- Support telegram traffic report searched with UUID (VMESS/VLESS) or Password (TROJAN) - anonymously
- Menu-based bot
- Search client by email (only admin)
- Check all inbounds
- Check server status
- Check depleted users
- Receive backup by request and in periodic reports
- Multi-language bot

### Setting up Telegram bot

- Start [Botfather](https://t.me/BotFather) in your Telegram account:
  ![Botfather](./media/botfather.png)

- Create a new Bot using /newbot command: It will ask you 2 questions, A name and a username for your bot. Note that the
  username has to end with the word "bot".
  ![Create new bot](./media/newbot.png)

- Start the bot you've just created. You can find the link to your bot here.
  ![token](./media/token.png)

- Enter your panel and config Telegram bot settings like below:
  ![Panel Config](./media/panel-bot-config.png)

Enter your bot token in input field number 3.
Enter the user ID in input field number 4. The Telegram accounts with this id will be the bot admin. (You can enter more
than one, Just separate them with ,)

- How to get Telegram user ID? Use this [bot](https://t.me/useridinfobot), Start the bot and it will give you the
  Telegram user ID.
  ![User ID](./media/user-id.png)

</details>

## API Routes

<details>
  <summary>Click for API routes details</summary>

#### Full Documentation

- **Interactive In-Panel Documentation:** Accessible directly at `/panel/docs` in your TX-UI web panel.
- **Full API Specification & Code Examples:** See [API.md](API.md)
- [Postman Collection](https://www.postman.com/incognito-coder/tx-ui/collection/q1l5l0u/tx-ui)
- Authentication: `POST /login` with `{ "username": "admin", "password": "..." }` sets session cookie.

#### Clients API (`/panel/api/clients`)

| Method | Path | Action |
|:------:|------|--------|
| `GET`  | `"/list"` | Get all clients with details & inbound links |
| `GET`  | `"/get/:id"` | Get single client by ID |
| `POST` | `"/create"` | Create a new client with protocol credentials (`password`, `ssPassword`, `masquePass`, `auth`, `secret`, `privateKey`, `publicKey`, `preSharedKey`) |
| `POST` | `"/bulkCreate"` | Bulk generate clients |
| `POST` | `"/update/:id"` | Update client configuration |
| `POST` | `"/del/:id"` | Delete client |
| `POST` | `"/bulkDel"` | Bulk delete clients |
| `POST` | `"/:id/toggle"` | Enable or disable client |
| `GET`  | `"/:id/links"` | Get inbounds linked to client |
| `POST` | `"/:id/addLink"` | Link client to inbound |
| `POST` | `"/:id/setLinks"` | Set client inbound links |
| `POST` | `"/:id/removeLink/:inboundId"` | Remove link to inbound |
| `GET`  | `"/:id/traffic"` | Get real-time traffic statistics |
| `POST` | `"/:id/resetTraffic"` | Reset client traffic |
| `POST` | `"/resetAllTraffics"` | Reset all clients' traffic |
| `POST` | `"/delDepleted"` | Delete all expired/depleted clients |
| `GET`  | `"/:id/devices"` | Get connected device history (IP, user-agent, OS, app) |
| `POST` | `"/:id/clearDevices"` | Clear connected devices log |

#### Nodes API (`/panel/api/nodes`)

| Method | Path | Action |
|:------:|------|--------|
| `GET`  | `"/summaries"` | Get light node summaries (scoped authenticated users) |
| `GET`  | `"/list"` | List all remote nodes with live telemetry and status |
| `GET`  | `"/get/:id"` | Get single remote node details |
| `GET`  | `"/defaultTemplate"` | Get default Xray template JSON for remote nodes |
| `POST` | `"/add"` | Register a remote node and generate node TLS credentials |
| `POST` | `"/update/:id"` | Update node settings, usage coefficient, or template |
| `POST` | `"/del/:id"` | Remove a remote node |
| `POST` | `"/:id/test"` | Probe remote node connectivity and agent telemetry |
| `POST` | `"/:id/sync"` | Force-sync Xray config to a remote node |
| `POST` | `"/syncAll"` | Synchronize all enabled remote nodes concurrently |
| `POST` | `"/:id/stop"` | Stop Xray core on a remote node |
| `POST` | `"/:id/regenerateCert"` | Rotate node TLS certificate and Bearer token |
| `POST` | `"/:id/resetTraffic"` | Reset accumulated traffic counter for a node |
| `GET`  | `"/:id/install"` | Generate port-scoped setup script (`x-ui-node-<port>`) & credentials |
| `GET`  | `"/:id/logs"` | Tail recent Xray core logs from remote node (`?count=` / `?limit=`) |

#### Inbounds API (`/panel/api/inbounds`)

| Method | Path                               | Action                                             |
|:------:|------------------------------------|----------------------------------------------------|
| `GET`  | `"/list"`                          | Get all inbounds                                   |
| `GET`  | `"/get/:id"`                       | Get inbound with inbound.id                        |
| `GET`  | `"/getClientTraffics/:email"`      | Get client traffics with email                     |
| `GET`  | `"/getClientTrafficsById/:id"`     | Get client's traffic by ID                         |
| `POST` | `"/add"`                           | Add inbound                                        |
| `POST` | `"/del/:id"`                       | Delete inbound                                     |
| `POST` | `"/update/:id"`                    | Update inbound                                     |
| `POST` | `"/reorder"`                       | Reorder inbounds                                   |
| `POST` | `"/clientIps/:email"`              | Get client IP address log                          |
| `POST` | `"/clearClientIps/:email"`         | Clear client IP address log                        |
| `POST` | `"/addClient"`                     | Add client to inbound                              |
| `POST` | `"/:id/delClient/:clientId"`       | Delete client by clientId                          |
| `POST` | `"/updateClient/:clientId"`        | Update client by clientId                          |
| `POST` | `"/updateClientTraffic/:email"`    | Update client traffic by email (bytes)             |
| `POST` | `"/:id/resetClientTraffic/:email"` | Reset client traffic                               |
| `POST` | `"/resetAllTraffics"`              | Reset traffic of all inbounds                      |
| `POST` | `"/resetAllClientTraffics/:id"`    | Reset traffic of all clients in an inbound         |
| `POST` | `"/delDepletedClients/:id"`        | Delete depleted clients (-1: all)                  |
| `POST` | `"/onlines"`                       | Get online users (list of emails)                  |
| `POST` | `"/depleted"`                      | Get depleted users (list of emails)                |
| `POST` | `"/disabled"`                      | Get disabled users (list of emails)                |

#### Server & System API (`/panel/api/server`)

| Method | Path                    | Action                             |
|:------:|-------------------------|------------------------------------|
| `GET`  | `"/status"`             | Get CPU, memory, disk & Xray state |
| `POST` | `"/restartXrayService"` | Restart Xray core service          |
| `POST` | `"/stopXrayService"`    | Stop Xray core service             |
| `POST` | `"/rollbackXrayConfig"` | Roll back Xray to last working state |
| `GET`  | `"/getRollbackStatus"`  | Get config rollback status & reason |
| `GET`  | `"/getXrayVersion"`     | Get installed Xray version         |
| `GET`  | `"/getConfigJson"`      | Get active Xray config.json        |
| `GET`  | `"/getDb"`              | Download database backup           |
| `POST` | `"/importDB"`           | Restore database from backup       |
| `POST` | `"/logs/:count"`        | View panel log lines               |
| `POST` | `"/xraylogs/:count"`    | View Xray core log lines           |
| `GET`  | `"/getNewUUID"`         | Generate UUID v4                   |
| `GET`  | `"/getNewX25519Cert"`   | Generate Reality keypair           |
| `POST` | `"/installPanel"`       | Update or install panel package    |

#### Settings & Database Maintenance (`/panel/setting`)

| Method | Path                  | Action                                             |
|:------:|-----------------------|----------------------------------------------------|
| `POST` | `"/all"`              | Retrieve all panel settings                        |
| `POST` | `"/update"`           | Update panel settings                              |
| `POST` | `"/updateSelfPassword"` | Change signed-in account's own password (all roles) |
| `POST` | `"/restartPanel"`     | Gracefully restart panel web process               |
| `POST` | `"/dbStatus"`         | Check database size, WAL size & integrity          |
| `POST` | `"/optimizeDatabase"` | Optimize database (WAL truncate, PRAGMA optimize)  |
| `POST` | `"/vacuumDatabase"`   | Reclaim unused disk space via VACUUM               |
| `POST` | `"/cleanDatabase"`    | Scan and delete orphaned or corrupted rows         |
| `POST` | `"/factoryReset"`     | Factory reset database and destroy active sessions |
| `GET`  | `"/staff/list"`       | List staff members with roles and permissions      |
| `POST` | `"/staff/add"`        | Create new staff member with custom scope          |
| `POST` | `"/staff/update/:id"` | Update staff roles, permissions, and status        |
| `POST` | `"/staff/delete/:id"` | Delete a staff account                             |
| `GET`  | `"/getSubTemplateContent"` | Get active subscription HTML template         |
| `POST` | `"/saveSubTemplateContent"`| Validate, save, and apply subscription template   |
| `POST` | `"/previewSubTemplate"`    | Render live sandboxed template preview HTML       |
| `POST` | `"/resetSubTemplate"`      | Reset subscription template to built-in default   |

#### Xray Configuration API (`/panel/xray`)

| Method | Path                  | Action                                             |
|:------:|-----------------------|----------------------------------------------------|
| `POST` | `"/"`                 | Get advanced Xray JSON configuration               |
| `POST` | `"/update"`           | Validate and save advanced configuration           |
| `POST` | `"/rollback"`         | Roll back to last working configuration            |
| `GET`  | `"/getRollbackStatus"`| Retrieve rollback status flag and reason           |
| `POST` | `"/testOutbound"`     | Test outbound connectivity and latency             |
| `GET`  | `"/getOutboundsTraffic"` | Get cumulative traffic per outbound tag         |
| `POST` | `"/resetOutboundsTraffic"` | Reset outbound traffic counters               |

</details>

## Environment Variables

<details>
  <summary>Click for environment variables details</summary>

#### Usage

| Variable               |   Type    | Default     | Description |
|------------------------|:---------:|:------------|:------------|
| XUI_LOG_LEVEL          |  "debug"  | "info"      | "warn" \| "error" |
| XUI_DEBUG              | `boolean` | `false`     | Enable debug mode |
| XUI_BIN_FOLDER         | `string`  | "bin"       | Binary assets directory |
| XUI_DB_FOLDER          | `string`  | "/etc/x-ui" | Database directory |
| XUI_LOG_FOLDER         | `string`  | "/var/log"  | Log directory |
| XUI_DB_TYPE            | `string`  | "sqlite"    | Database engine (`sqlite` or `postgres`) |
| XUI_DB_POSTGRES_DSN    | `string`  | ""          | Full PostgreSQL connection string |
| XUI_DB_HOST            | `string`  | "localhost" | PostgreSQL host |
| XUI_DB_PORT            | `integer` | 5432        | PostgreSQL port |
| XUI_DB_USER            | `string`  | "postgres"  | PostgreSQL username |
| XUI_DB_PASSWORD        | `string`  | ""          | PostgreSQL password |
| XUI_DB_NAME            | `string`  | "x_ui"      | PostgreSQL database name |
| XUI_DB_SSLMODE         | `string`  | "disable"   | PostgreSQL SSL mode |

Example:

```sh
XUI_BIN_FOLDER="bin" XUI_DB_FOLDER="/etc/x-ui" go build main.go
```

</details>

## Building from Source & Cross Compilation

You can compile TX-UI locally or cross-compile and package for multiple platforms using the build scripts:

### Windows (PowerShell)
```powershell
# Build for current host
.\build.ps1

# Cross-compile for Linux (e.g. amd64, arm64)
.\build.ps1 linux-amd64
.\build.ps1 linux-arm64

# Build and create full release package (.tar.gz / .zip with Xray-core, mtg, and geodata)
.\build.ps1 linux-amd64 -Package
.\build.ps1 windows-amd64 -Package

# Build and package all supported targets
.\build.ps1 all -Package

# View all supported target architectures
.\build.ps1 -ListTargets
```

### Linux / macOS / Bash
```bash
# Build for current host
./build.sh

# Cross-compile and package release
./build.sh linux-amd64 --package
./build.sh all --package
```

### Using Make
```bash
make build          # Build for host
make build-linux    # Cross-compile for linux-amd64
make build-arm64    # Cross-compile for linux-arm64
make cross          # Build linux-amd64, linux-arm64, windows-amd64
make package        # Build and bundle release package for host
make package-all    # Build and bundle release packages for all targets
```

## Subscription UI

You can use this repository to create a subscription UI for your
panel [TX-UI Theming Hub](https://github.com/Incognito-Coder/TX-ThemeHub)

## Acknowledgment

- [Iran v2ray rules](https://github.com/chocolate4u/Iran-v2ray-rules) (License: **GPL-3.0**): _Enhanced v2ray/xray and
  v2ray/xray-clients routing rules with built-in Iranian domains and a focus on security and adblocking._
- [Russia v2ray rules](https://github.com/runetfreedom/russia-v2ray-rules-dat) (License: **GPL-3.0**): _This repository
  contains automatically updated V2Ray routing rules based on data on blocked domains and addresses in Russia._

## Star History

[![Star History Chart](https://api.star-history.com/chart?repos=incognito-coder/tx-ui&type=date&legend=bottom-right)](https://www.star-history.com/?repos=incognito-coder%2Ftx-ui&type=date&legend=bottom-right)
