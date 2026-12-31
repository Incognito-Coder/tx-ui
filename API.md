# TX-UI API Documentation

This document describes the HTTP REST API exposed by **TX-UI**. All endpoints return JSON responses wrapped in a standard result structure.

---

## Table of Contents

- [Overview & Architecture](#overview--architecture)
- [Authentication, Sessions & RBAC](#authentication-sessions--rbac)
- [Standard Response Format](#standard-response-format)
- [1. Authentication Endpoints](#1-authentication-endpoints)
- [2. Clients API (Node Clients)](#2-clients-api-node-clients)
- [3. Inbounds API](#3-inbounds-api)
- [4. Remote Nodes API](#4-remote-nodes-api)
- [5. Server & System API](#5-server--system-api)
- [6. Settings, Database & Staff Management](#6-settings-database--staff-management)
- [7. Xray Configuration API](#7-xray-configuration-api)
- [8. Code Examples](#8-code-examples)
  - [cURL Example](#curl-example)
  - [Python Example](#python-example)

---

## Overview & Architecture

- **Interactive In-Panel Documentation:** Accessible directly at `<base_path>panel/docs` (alias: `<base_path>panel/api-docs`) in your TX-UI web panel.
- **Base Path:** Typically `/` or custom subpath configured via `webBasePath` (default: `/`).
- **API Base:** `<base_path>panel/api/` (note that Setting endpoints are also available under `<base_path>panel/setting/` and Xray configuration endpoints live under `<base_path>panel/xray/`).
- **Protocol:** HTTP or HTTPS depending on panel configuration.
- **Content-Type:** `application/json` or `application/x-www-form-urlencoded` for POST requests (unless noted as form-only or multipart upload).
- **Session Management:** Cookie-based session (`tx-ui` cookie).
- **Core Requirement:** Xray-core **`v26.12.31`** or later is enforced when validating configs and installing core releases.

---

## Authentication, Sessions & RBAC

1. Authenticate using `POST /login` with `username`, `password`, and optional `loginSecret`. Failed login attempts are rate-limited per IP (`429 Too Many Requests`).
2. On success, the server sets a `Set-Cookie: tx-ui=...; Path=/; HttpOnly; SameSite=Lax` header (adding `Secure` when TLS is enabled).
3. Include this cookie in all subsequent API requests.
4. Sessions are re-validated against the database on every request; disabled users or changed credentials immediately invalidate existing sessions.
5. Unauthenticated requests to `/panel/api/*` return `404 Not Found`.
6. Authenticated requests missing the required role or permission return `403 Forbidden` (or `401 Unauthorized` if no valid session user exists). Access is controlled by user `role` (`admin`, `staff`, `viewer`), `permissions`, `allowedInbounds`, and capability flags (`canResetTraffic`, `canBackupDB`, `canRestoreDB`, `canOperateXray`, `canOperateGeo`, `canViewLinks`).

---

## Standard Response Format

All JSON API responses conform to the following schema:

```json
{
  "success": true,
  "msg": "Operation successful",
  "obj": {}
}
```

- **`success`** (`boolean`): Indicates whether the request succeeded (`true`) or failed (`false`).
- **`msg`** (`string`): Human-readable message or localized status message.
- **`obj`** (`any`): The returned payload (object, array, number, string, or `null`).

---

## 1. Authentication Endpoints

### 1.1 Login
Authenticate and establish a session.

- **Method:** `POST`
- **Path:** `/login`
- **Content-Type:** `application/json` or `application/x-www-form-urlencoded`
- **Request Body:**
  ```json
  {
    "username": "admin",
    "password": "your_password",
    "loginSecret": ""
  }
  ```
- **Response:**
  ```json
  {
    "success": true,
    "msg": "Login successful"
  }
  ```
- **Rate Limit Response (`429`):** Returned after repeated failed attempts from the same IP.

### 1.2 Logout
Terminate the current session.

- **Method:** `GET`
- **Path:** `/logout`
- **Response:** `302 Redirect` to the panel root/login page.

### 1.3 Check Two-Factor Secret Status
Check whether a login secret is configured.

- **Method:** `POST`
- **Path:** `/getSecretStatus`
- **Response:**
  ```json
  {
    "success": true,
    "msg": "",
    "obj": false
  }
  ```

---

## 2. Clients API (Node Clients)

Primary API for managing global client identities across local and remote node inbounds.
- **Base Route:** `/panel/api/clients`

### 2.1 List All Clients
Retrieve all clients visible within the caller's allowed inbound scope, including traffic, status, and linked inbound details.

- **Method:** `GET`
- **Path:** `/panel/api/clients/list`
- **Response `obj`:** Array of Client objects:
  ```json
  {
    "success": true,
    "obj": [
      {
        "id": 1,
        "email": "user@example.com",
        "subId": "sub_random123",
        "uuid": "9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d",
        "password": "secret_password",
        "ssPassword": "base64_shadowsocks_key",
        "masquePass": "masque_password",
        "auth": "auth_token",
        "secret": "ee000000000000000000000000000000017777772e636c6f7564666c6172652e636f6d",
        "adTag": "",
        "privateKey": "base64_curve25519_client_private_key",
        "publicKey": "base64_curve25519_client_public_key",
        "preSharedKey": "base64_preshared_key",
        "forwardedPorts": "51820",
        "security": "auto",
        "flow": "xtls-rprx-vision",
        "totalGB": 107374182400,
        "expiryTime": 1775000000000,
        "limitIp": 2,
        "tgId": 123456789,
        "enable": true,
        "reset": 30,
        "comment": "VIP user",
        "up": 1048576,
        "down": 10485760,
        "total": 11534336,
        "inboundLinks": [
          {
            "id": 1,
            "nodeClientId": 1,
            "inboundId": 1,
            "flow": ""
          }
        ]
      }
    ]
  }
  ```

### 2.2 Get Single Client
Retrieve details of a specific client by ID.

- **Method:** `GET`
- **Path:** `/panel/api/clients/get/:id`
- **Parameters:**
  - `id` (`integer`, path): Client ID.

### 2.3 Create Client
Create a new client identity and optionally link it to inbounds. Requires `clients:create` permission (or admin).

- **Method:** `POST`
- **Path:** `/panel/api/clients/create`
- **Request Body:**
  ```json
  {
    "email": "newuser@example.com",
    "subId": "custom_sub_id",
    "uuid": "auto_or_custom_uuid",
    "password": "trojan_password",
    "ssPassword": "base64_shadowsocks_key",
    "masquePass": "masque_password",
    "auth": "hysteria_auth",
    "secret": "ee000000000000000000000000000000017777772e636c6f7564666c6172652e636f6d",
    "adTag": "",
    "privateKey": "base64_curve25519_client_private_key",
    "publicKey": "base64_curve25519_client_public_key",
    "preSharedKey": "base64_preshared_key",
    "forwardedPorts": "",
    "security": "auto",
    "flow": "xtls-rprx-vision",
    "totalGB": 53687091200,
    "expiryTime": 0,
    "limitIp": 1,
    "tgId": 0,
    "enable": true,
    "reset": 0,
    "comment": "Created via API",
    "inboundIds": [1, 2]
  }
  ```
  - `totalGB` is passed in **bytes** (e.g. `50 * 1024 * 1024 * 1024 = 53687091200` for 50 GiB; `0` = unlimited).
  - `password` is used for Trojan; `ssPassword` is a 16- or 32-byte Base64 key for Shadowsocks 2022; `masquePass` is for MASQUE; `auth` is for Hysteria; `secret` is a hex MTProto secret (`ee`/`dd` + domain hex) with optional `adTag`; `privateKey`, `publicKey`, and `preSharedKey` (alias: `psk`) are Base64 Curve25519 keys for WireGuard/AmneziaWG; `security` is for VMess (`auto`, `aes-128-gcm`, `chacha20-poly1305`, etc.).

### 2.4 Bulk Create Clients
Generate multiple clients at once and link them to designated inbounds. Requires `clients:create` permission (or admin).

- **Method:** `POST`
- **Path:** `/panel/api/clients/bulkCreate`
- **Request Body:**
  ```json
  {
    "clients": [
      {
        "email": "user_1@example.com",
        "subId": "custom_sub_id_1",
        "uuid": "auto_or_custom_uuid",
        "password": "trojan_password",
        "ssPassword": "base64_shadowsocks_key",
        "masquePass": "masque_password",
        "auth": "hysteria_auth",
        "secret": "ee000000000000000000000000000000017777772e636c6f7564666c6172652e636f6d",
        "adTag": "",
        "privateKey": "base64_curve25519_client_private_key",
        "publicKey": "base64_curve25519_client_public_key",
        "preSharedKey": "base64_preshared_key",
        "security": "auto",
        "flow": "",
        "totalGB": 21474836480,
        "expiryTime": 0,
        "limitIp": 0,
        "enable": true
      }
    ],
    "inboundIds": [1, 2]
  }
  ```

### 2.5 Update Client
Update an existing client's settings. Requires `clients:edit` permission and write scope over all inbounds linked to the client.

- **Method:** `POST`
- **Path:** `/panel/api/clients/update/:id`
- **Parameters:**
  - `id` (`integer`, path): Client ID.
- **Request Body:** Same fields as create (`email`, `password`, `ssPassword`, `masquePass`, `auth`, `secret`, `adTag`, `privateKey`, `publicKey`, `preSharedKey`/`psk`, `forwardedPorts`, `security`, `flow`, `totalGB`, `expiryTime`, `enable`, `limitIp`, `tgId`, `reset`, `comment`, `inboundIds`). Accepts JSON or form-encoded payloads.

### 2.6 Delete Client
Permanently delete a client and its associated links. Requires `clients:delete` permission and write scope.

- **Method:** `POST`
- **Path:** `/panel/api/clients/del/:id`
- **Parameters:**
  - `id` (`integer`, path): Client ID.

### 2.7 Bulk Delete Clients
Delete multiple clients simultaneously. Requires `clients:delete` permission and write scope.

- **Method:** `POST`
- **Path:** `/panel/api/clients/bulkDel`
- **Request Body:**
  ```json
  {
    "ids": [1, 2, 3]
  }
  ```

### 2.8 Toggle Client Status
Enable or disable a client. Requires `clients:edit` permission and write scope.

- **Method:** `POST`
- **Path:** `/panel/api/clients/:id/toggle`
- **Parameters:**
  - `id` (`integer`, path): Client ID.
- **Request Body (optional):**
  ```json
  {
    "enable": false
  }
  ```

### 2.9 Client Links Management
- **`GET /panel/api/clients/:id/links`**: Get inbound links for this client.
- **`POST /panel/api/clients/:id/addLink`**: Add an inbound link (`inboundId`, optional `flow`). Requires `clients:edit` and write scope.
- **`POST /panel/api/clients/:id/setLinks`**: Replace all inbound links. Accepts JSON `{ "links": [{ "inboundId": 1, "flow": "" }] }` or form field `links` containing a JSON array string. Requires `clients:edit` and write scope.
- **`POST /panel/api/clients/bulkSetLinks`**: Bulk update inbound links across multiple clients. Requires `clients:edit` and write scope.
  ```json
  {
    "clientIds": [1, 2],
    "inboundIds": [1, 3],
    "action": "add",
    "flow": ""
  }
  ```
  Supported `action` values: `"add"`, `"remove"`, or `"set"` / `"replace"` (default).
- **`POST /panel/api/clients/:id/removeLink/:inboundId`**: Remove the link between client `:id` and inbound `:inboundId`. Requires `clients:edit` and write scope.

### 2.10 Client Traffic Management
- **`GET /panel/api/clients/:id/traffic`**: Get real-time upload/download bytes for a node client.
- **`POST /panel/api/clients/:id/resetTraffic`**: Reset traffic counters (up/down to `0`) and re-enable client if not expired. Requires `canResetTraffic` (or admin) and write scope.
- **`POST /panel/api/clients/resetAllTraffics`**: Reset traffic statistics for all node clients (**admin only**).
- **`POST /panel/api/clients/delDepleted`**: Delete depleted/expired node clients within scope. Requires `clients:delete` (or admin).
- **`GET /panel/api/clients/inboundLinkCounts`**: Get count of clients linked to each inbound.

### 2.11 Connected Devices Management
- **`GET /panel/api/clients/:id/devices`**: Retrieve active or recently connected devices for a client (IP, User-Agent, Client App, OS, HWID, and last seen timestamp).
- **`POST /panel/api/clients/:id/clearDevices`**: Clear recorded device history and HWIDs for a client. Requires `clients:edit` and write scope.

---

## 3. Inbounds API

Manage listening ports, protocols, and stream configurations.
- **Base Route:** `/panel/api/inbounds`
- **Supported Protocols:** `vless`, `vmess`, `trojan`, `shadowsocks`, `tunnel`, `socks`, `http`, `wireguard`, `tun`, `hysteria`, `masque`, `amneziawg`, `mtproto`.
- Inbound, stream, and routing JSON configurations are validated against Xray-core **`v26.12.31`** before saving. Supported stream/finalmask extensions include TCP/UDP `tsudoku` (replacing removed `sudoku`), TCP `proxy-protocol`, UDP `turn` (client-only), `xdns` domain `alphabet`, expanded `xmc` options (`protocolVersion`, `paddings`/`noPadding`, `dataChannel`/`paddingChannel`, `yggdrasil`), XDRIVE `db` (PostgreSQL/MySQL/Redis) with unified `endpoint` and `s3.prefix`, routing `userLevel`, and Windows TUN `guid`.

### 3.1 List Inbounds
Retrieve all configured inbounds within the caller's allowed scope.

- **Method:** `GET`
- **Path:** `/panel/api/inbounds/list`
- **Response `obj`:** Array of Inbound objects including `id`, `listen`, `port`, `extraPorts`, `protocol`, `settings`, `streamSettings`, `sniffing`, `tag`, `sort`, `nodeId`, `enable`, `expiryTime`, `up`, `down`, `total`, and `clientStats`.

### 3.2 Get Inbound
Get a single inbound by ID.

- **Method:** `GET`
- **Path:** `/panel/api/inbounds/get/:id`

### 3.3 Add Inbound
Create a new proxy inbound. Requires `inbounds:create` permission (or admin).

- **Method:** `POST`
- **Path:** `/panel/api/inbounds/add`
- **Request Body (General Example - VLESS Reality):**
  ```json
  {
    "enable": true,
    "remark": "VLESS-Reality",
    "listen": "0.0.0.0",
    "port": 443,
    "extraPorts": "",
    "protocol": "vless",
    "expiryTime": 0,
    "nodeId": 0,
    "sort": 0,
    "settings": "{\"clients\":[],\"decryption\":\"none\",\"fallbacks\":[]}",
    "streamSettings": "{\"network\":\"tcp\",\"security\":\"reality\",\"realitySettings\":{}}",
    "sniffing": "{\"enabled\":true,\"destOverride\":[\"http\",\"tls\",\"quic\"]}"
  }
  ```
  *(Set `nodeId: 0` for the local panel server, or a remote node ID to deploy the inbound on that node. `extraPorts` accepts optional additional listening ports.)*

#### 3.3.1 AmneziaWG Inbound (`amneziawg`)
AmneziaWG inbounds run the embedded `amneziawgnet` AWG 3.1 stack with configurable junk packet obfuscation and Curve25519 keypairs. The listening port lives on `Inbound.port`.

- **`protocol`:** `"amneziawg"`
- **`settings` JSON structure (`server` block):**
  ```json
  {
    "server": {
      "privateKey": "base64_server_curve25519_private_key",
      "publicKey": "base64_server_curve25519_public_key",
      "subnetIp": "10.8.1.0",
      "subnetCidr": 24,
      "mtu": 1420,
      "primaryDns": "1.1.1.1",
      "secondaryDns": "8.8.8.8",
      "externalInterface": "",
      "ipv6Enabled": false,
      "ipv6Subnet": "",
      "ipv6ExternalInterface": "",
      "jc": 4,
      "jmin": 40,
      "jmax": 70,
      "s1": 20,
      "s2": 40,
      "s3": 60,
      "s4": 80,
      "h1": "1",
      "h2": "2",
      "h3": "3",
      "h4": "4",
      "i1": ""
    },
    "clients": []
  }
  ```

#### 3.3.2 MTProto Inbound (`mtproto`)
MTProto inbounds run via the `mtg` sidecar runner with FakeTLS domain camouflage.

- **`protocol`:** `"mtproto"`
- **`settings` JSON structure:**
  ```json
  {
    "proxyProtocolListener": false,
    "debug": false,
    "adTag": "",
    "domainFronting": {
      "ip": "",
      "port": 0,
      "proxyProtocol": false
    },
    "preferIp": "",
    "throttleMaxConnections": 0,
    "pendingHandshakesMaxPerIp": 0,
    "routeThroughXray": false,
    "routeXrayPort": 0,
    "publicIpv4": "",
    "publicIpv6": "",
    "clients": [
      {
        "email": "telegram_user@example.com",
        "secret": "ee000000000000000000000000000000017777772e636c6f7564666c6172652e636f6d",
        "adTag": "",
        "enable": true,
        "totalGB": 0,
        "expiryTime": 0
      }
    ]
  }
  ```
  *(The `secret` format is a hex string prefixed with `ee` or `dd` for FakeTLS and suffixed with the hex-encoded camouflage domain, e.g. `www.cloudflare.com`. Generates `tg://proxy` and `t.me/proxy` share links.)*

#### 3.3.3 External Proxy Settings (`streamSettings.externalProxy`)
Configure one or more custom ingress endpoints, CDNs, or reverse proxies as an array to override the connection target distributed to clients without altering the local bind address.

- **`streamSettings` JSON structure:**
  ```json
  {
    "network": "tcp",
    "security": "none",
    "externalProxy": [
      {
        "forceTls": "same",
        "dest": "cdn.yourdomain.com",
        "port": 443,
        "remark": "Cloudflare / CDN Relay",
        "tlsSettings": {
          "serverName": "cdn.yourdomain.com",
          "minVersion": "1.2",
          "maxVersion": "1.3",
          "cipherSuites": "",
          "fingerprint": "chrome",
          "alpn": ["h2", "http/1.1"]
        }
      }
    ]
  }
  ```
  - **WireGuard & AmneziaWG:** Written into generated `.conf` `[Peer]` `Endpoint = dest:port` and `vpn://` / `wireguard://` share links.
  - **MTProto:** Applied to generated `tg://proxy` / `t.me/proxy` links.
  - **VLESS / VMess / Trojan / Shadowsocks / MASQUE / Hysteria:** Applied to share links and JSON subscriptions (with optional `forceTls` `"same"`/`"tls"`/`"none"` overrides). `tlsSettings` is included when `forceTls` is `"tls"`.

### 3.4 Update Inbound
Update an existing inbound configuration. Requires `inbounds:edit` and access to `:id`.

- **Method:** `POST`
- **Path:** `/panel/api/inbounds/update/:id`

### 3.5 Delete Inbound
Delete an inbound and its associated clients. Requires `inbounds:delete` and access to `:id`.

- **Method:** `POST`
- **Path:** `/panel/api/inbounds/del/:id`

### 3.6 Import Inbound
Import a serialized inbound JSON object. Requires `inbounds:create` permission (or admin).

- **Method:** `POST`
- **Path:** `/panel/api/inbounds/import`
- **Form Parameter:** `data` (JSON string matching the `Inbound` schema).

### 3.7 Reorder Inbounds
Update the display sort order of inbounds. Requires `inbounds:edit` and access to affected inbounds.

- **Method:** `POST`
- **Path:** `/panel/api/inbounds/reorder`
- **Request Body:**
  ```json
  [
    { "id": 1, "sort": 0 },
    { "id": 2, "sort": 1 }
  ]
  ```

### 3.8 Direct Inbound Client Endpoints
- **`POST /panel/api/inbounds/addClient`**: Append client(s) directly to an inbound (`id`, `settings`). Requires `clients:create` and inbound access.
- **`POST /panel/api/inbounds/:id/delClient/:clientId`**: Remove client `:clientId` from inbound `:id`. Requires `clients:delete` and inbound access.
- **`POST /panel/api/inbounds/updateClient/:clientId`**: Update client `:clientId` in an inbound (`id`, `settings`). Requires `clients:edit` and inbound access.
- **`POST /panel/api/inbounds/:id/delClientByEmail/:email`**: Delete a specific client by email from inbound `:id`.

### 3.9 Inbound Client Traffic & IP Management
- **`GET /panel/api/inbounds/getClientTraffics/:email`**: Get client traffic stats by email.
- **`GET /panel/api/inbounds/getClientTrafficsById/:id`**: Get client traffic stats by ID.
- **`POST /panel/api/inbounds/updateClientTraffic/:email`**: Set client upload/download traffic in bytes (`upload`, `download`). Requires `canResetTraffic` (non-viewer) or admin, plus email scope.
- **`POST /panel/api/inbounds/clientIps/:email`**: Get recorded IP addresses for a client.
- **`POST /panel/api/inbounds/clearClientIps/:email`**: Clear recorded IP addresses for a client.
- **`POST /panel/api/inbounds/:id/resetClientTraffic/:email`**: Reset a client's traffic counters for inbound `:id` and email, re-enabling the client.
- **`POST /panel/api/inbounds/resetAllTraffics`**: Reset aggregate up/down traffic counters for all inbounds (**admin only**).
- **`POST /panel/api/inbounds/resetAllClientTraffics/:id`**: Reset all client traffic for inbound `:id` (pass `-1` to reset across all inbounds).
- **`POST /panel/api/inbounds/delDepletedClients/:id`**: Delete expired/depleted clients from inbound `:id` (pass `-1` for all inbounds, **admin only**).
- **`POST /panel/api/inbounds/onlines`**: Get list of currently online client emails.
- **`POST /panel/api/inbounds/depleted`**: Get list of depleted client emails.
- **`POST /panel/api/inbounds/disabled`**: Get list of disabled client emails.

---

## 4. Remote Nodes API

Manage remote `x-ui-node-<port>` agents connected to the panel.
- **Base Route:** `/panel/api/nodes`
- Only `GET /panel/api/nodes/summaries` is accessible to non-admin authenticated users; all other `/panel/api/nodes/*` endpoints require the **admin** role.

### 4.1 Node Summaries
Retrieve lightweight node metadata (names, addresses, status) for resolving remote inbound targets on the Inbounds & Clients pages.

- **Method:** `GET`
- **Path:** `/panel/api/nodes/summaries`

### 4.2 Node CRUD & Operations (Admin Only)
- **`GET /panel/api/nodes/list`**: List all configured remote nodes.
- **`GET /panel/api/nodes/get/:id`**: Retrieve a single node by ID.
- **`GET /panel/api/nodes/defaultTemplate`**: Retrieve the default Xray config template for remote nodes.
- **`POST /panel/api/nodes/add`**: Register a new remote node (JSON or form body matching `Node` fields below).
- **`POST /panel/api/nodes/update/:id`**: Update node `:id`.
- **`POST /panel/api/nodes/del/:id`**: Delete node `:id`. Pass `?force=true` to force-delete even if inbounds are attached (also cleans up orphaned client IP records).
- **`POST /panel/api/nodes/:id/test`**: Probe node health and round-trip latency; returns `obj: { "health": ..., "pingMs": ... }`.
- **`POST /panel/api/nodes/:id/sync`**: Synchronize and start Xray on node `:id`. Pass `?force=true` to force a full push.
- **`POST /panel/api/nodes/syncAll`**: Synchronize all enabled nodes. Pass `?force=true` to force a full push.
- **`POST /panel/api/nodes/:id/stop`**: Stop Xray on remote node `:id`.
- **`POST /panel/api/nodes/:id/regenerateCert`**: Regenerate mTLS certificate/credentials for node `:id`.
- **`POST /panel/api/nodes/:id/resetTraffic`**: Reset traffic counters for node `:id`.
- **`GET /panel/api/nodes/:id/install`**: Generate port-scoped installation script and service details (`x-ui-node-<port>`).
- **`GET /panel/api/nodes/:id/logs`**: Fetch recent Xray logs from node `:id`. Query param: `limit` (integer, default `200`).

#### Node Object Fields
```json
{
  "id": 1,
  "name": "eu-node-1",
  "address": "203.0.113.10",
  "port": 62050,
  "token": "shared_agent_token",
  "certificate": "PEM_encoded_cert",
  "usageCoefficient": 1,
  "enable": true,
  "usePanelTemplate": false,
  "xrayConfigTemplate": "",
  "status": "online",
  "statusMessage": "",
  "xrayVersion": "26.12.31",
  "version": "1.0.2",
  "up": 0,
  "down": 0,
  "onlineCount": 0,
  "cpuUsage": 4.2,
  "memUsed": 268435456,
  "memTotal": 2147483648,
  "uptime": 86400,
  "pingMs": 32,
  "lastSeen": 1796200000,
  "createdAt": 1796100000,
  "updatedAt": 1796200000
}
```
*(Note: `privateKey` is write-only on input (`form:"privateKey"`) and omitted from JSON responses.)*

---

## 5. Server & System API

Query server status, manage Xray core, maintain geodata/templates, and handle backups.
- **Base Route:** `/panel/api/server`

### 5.1 Server Status
Retrieve CPU, memory, disk, network, and uptime metrics. Requires authenticated login.

- **Method:** `GET`
- **Path:** `/panel/api/server/status`
- **Response `obj`:**
  ```json
  {
    "cpu": 12.5,
    "mem": { "current": 1073741824, "total": 4294967296 },
    "swap": { "current": 0, "total": 2147483648 },
    "disk": { "current": 10737418240, "total": 53687091200 },
    "xray": { "state": "running", "errorMsg": "", "version": "v26.12.31" },
    "uptime": 86400,
    "loads": [0.15, 0.22, 0.18],
    "tcpCount": 42,
    "udpCount": 18,
    "netIO": { "up": 1048576, "down": 4194304 },
    "netTraffic": { "sent": 10737418240, "recv": 53687091200 }
  }
  ```

### 5.2 Xray Core, Panel & Tunnel Controls
- **`POST /panel/api/server/restartXrayService`**: Restart Xray core (`canOperateXray` or admin).
- **`POST /panel/api/server/stopXrayService`**: Stop Xray core (`canOperateXray` or admin).
- **`POST /panel/api/server/rollbackXrayConfig`**: Roll back Xray configuration to `config.json.last_working` and restore working template (`canOperateXray` or admin).
- **`GET /panel/api/server/getRollbackStatus`**: Get rollback status (`hasLastWorkingConfig`, `isRolledBack`, `lastRollbackReason`).
- **`GET /panel/api/server/getXrayVersion`**: List available Xray-core versions (cached 1 minute).
- **`GET /panel/api/server/getXrayMetrics`**: Get internal Prometheus metrics from Xray.
- **`GET /panel/api/server/getConfigJson`**: Retrieve the generated running `config.json` (**admin only**).
- **`POST /panel/api/server/installXray/:version`**: Download and install a specific Xray-core release (`>= v26.12.31`; `canOperateXray` or admin).
- **`GET /panel/api/server/getPanelVersions`**: List available TX-UI panel versions (cached 1 minute).
- **`POST /panel/api/server/installPanel`** / **`POST /panel/api/server/installPanel/:version`**: Update or install a panel version (**admin only**; optional `version` via path, `?version=`, or JSON body `{ "version": "..." }`).
- **`POST /panel/api/server/setTunnel/:ip/:port/:user/:password`**: Configure and apply an SSH/proxy tunnel (**admin only**).

### 5.3 Cryptographic & Profile Tools
All require an authenticated session:
- **`GET /panel/api/server/getNewUUID`**: Generate a random UUID v4.
- **`GET /panel/api/server/getNewX25519Cert`**: Generate a REALITY X25519 keypair (`privateKey`, `publicKey`).
- **`GET /panel/api/server/getNewCert`**: Generate a self-signed TLS certificate and private key.
- **`GET /panel/api/server/getNewmldsa65`**: Generate an ML-DSA-65 post-quantum keypair.
- **`GET /panel/api/server/getNewmlkem768`**: Generate an ML-KEM-768 post-quantum keypair.
- **`GET /panel/api/server/getNewVlessEnc`**: Generate VLESS encryption keys.
- **`POST /panel/api/server/getNewEchCert`**: Generate ECH (Encrypted Client Hello) keys and configs. Requires `sni` (JSON body, form field, or query param).
- **`POST /panel/api/server/getMinecraftProfile`**: Resolve a signed Minecraft profile from Mojang for the XMC finalmask (form field `username`).

### 5.4 Maintenance, Logs & Subscription Templates
- **`GET /panel/api/server/getDb`**: Download the SQLite database file `x-ui.db` (`canBackupDB` or admin).
- **`POST /panel/api/server/importDB`**: Restore database from an uploaded `.db` file (multipart form field `db`, max 256 MiB; `canRestoreDB` or admin). Returns `obj: { "basePath": "..." }` so clients can redirect to the restored panel path.
- **`POST /panel/api/server/logs/:count`**: Fetch the last `:count` lines of TX-UI panel logs (`logs:read` permission or admin). Optional form fields: `level`, `syslog`.
- **`POST /panel/api/server/xraylogs/:count`**: Fetch the last `:count` lines of Xray core logs (`logs:read` permission or admin). Optional form fields: `filter`, `showDirect`, `showBlocked`, `showProxy`.
- **`GET /panel/api/server/getGeoVersions`**: Check current GeoIP and GeoSite versions.
- **`POST /panel/api/server/updateGeoFiles`** / **`POST /panel/api/server/updateGeoFiles/:version`**: Update GeoIP/GeoSite databases (`canOperateGeo` or admin; optional `:version` or `?version=`). Note `geoip_IR.dat`/`geosite_IR.dat` use `FDeghy/Iran-v2ray-rules`.
- **`GET /panel/api/server/getSubTemplates`**: List available subscription templates.
- **`POST /panel/api/server/applySubTemplate`**: Apply a subscription template from a GitHub URL (`url`; restricted to `github.com` and `raw.githubusercontent.com`; **admin only**).
- **`POST /panel/api/server/resetSubTemplate`**: Reset subscription template to default (**admin only**).
- **`GET /panel/api/server/getSubTemplateContent`**: Read current custom subscription HTML template content (**admin only**).
- **`POST /panel/api/server/saveSubTemplateContent`**: Save and enable custom subscription template (`content`; **admin only**).
- **`POST /panel/api/server/previewSubTemplate`**: Render preview HTML for subscription template (`content`; **admin only**).
- **`GET /panel/api/backuptotgbot`**: Trigger an immediate Telegram database backup (`canBackupDB` or admin).

---

## 6. Settings, Database & Staff Management

Mounted under both **`/panel/setting/*`** and **`/panel/api/setting/*`**.

### 6.1 General & Authenticated User Endpoints
- **`POST /panel/setting/defaultSettings`**: Retrieve default settings for the current host (authenticated).
- **`POST /panel/setting/updateSelfPassword`**: Change the currently logged-in user's own password (`oldPassword`, `newPassword`; available to **all authenticated roles** including staff and viewers).

### 6.2 Panel Settings & Maintenance (Admin Only)
- **`POST /panel/setting/all`**: Get all panel settings (key-value object).
- **`POST /panel/setting/update`**: Update panel settings (JSON or form fields matching `AllSetting`).
- **`POST /panel/setting/updateUser`**: Change admin username and password (`oldUsername`, `oldPassword`, `newUsername`, `newPassword`).
- **`POST /panel/setting/restartPanel`**: Gracefully restart the TX-UI web process (after 3s delay).
- **`GET /panel/setting/getDefaultJsonConfig`**: Retrieve the default Xray template JSON config.
- **`POST /panel/setting/getUserSecret`**: Retrieve the user's current login secret (`obj: { "loginSecret": "..." }`).
- **`POST /panel/setting/updateUserSecret`**: Set or clear the user's login secret (`loginSecret`; returns `obj: { "loginSecret": "..." }`).
- **`GET` / `POST /panel/setting/dbStatus`**: Inspect database size, WAL size (SQLite), integrity check result (`ok` / `ok (PostgreSQL)`), and orphaned/corrupted row counts.
- **`POST /panel/setting/optimizeDatabase`**: Optimize database storage/statistics (SQLite `wal_checkpoint(TRUNCATE)` / `PRAGMA optimize` / `ANALYZE`, or PostgreSQL maintenance) and return updated status.
- **`POST /panel/setting/vacuumDatabase`**: Reclaim unused disk space and defragment pages (`VACUUM`); returns `beforeSize`, `afterSize`, and `reclaimedBytes`.
- **`POST /panel/setting/cleanDatabase`**: Scan and delete orphaned or corrupted database rows (`client_traffics`, `node_client_links`, duplicate links, corrupted `node_clients`, orphaned `inbound_client_ips`).
- **`POST /panel/setting/factoryReset`**: Reset panel configuration to factory defaults, restart Xray, and destroy the current session.

### 6.3 Staff & RBAC Management (Admin Only)
- **`GET /panel/setting/staff/list`**: List all panel accounts (passwords stripped from response).
- **`POST /panel/setting/staff/add`**: Create a staff or viewer account.
  ```json
  {
    "username": "support1",
    "password": "strong_password",
    "role": "staff",
    "permissions": "inbounds:read,clients:read,clients:create,clients:edit,logs:read",
    "allowedInbounds": "[1,2]",
    "canResetTraffic": true,
    "canBackupDB": false,
    "canRestoreDB": false,
    "canOperateXray": false,
    "canOperateGeo": false,
    "canViewLinks": true
  }
  ```
- **`POST /panel/setting/staff/update/:id`**: Update staff account `:id` (same fields as `add`, plus optional `status`, e.g. `"active"` or `"disabled"`). Protects against removing the last admin account.
- **`POST /panel/setting/staff/delete/:id`**: Delete staff account `:id` (cannot delete the currently logged-in account).

---

## 7. Xray Configuration API

- **Base Route:** `/panel/xray` (all endpoints require **admin** role).

- **`POST /panel/xray/`**: Retrieve Xray template configuration and metadata. Returns `obj` as a JSON string containing `xraySetting`, `inboundTags`, `clientReverseTags`, and `outboundTestUrl`.
- **`POST /panel/xray/update`**: Validate against Xray-core **`v26.12.31`** and save the Xray template configuration. Form fields: `xraySetting` (JSON string), optional `outboundTestUrl`. Legacy `vnext`, `servers`, `mux`, Freedom `finalRules`/`proxyProtocol`/`noises`/`fragment`, and XDRIVE `"Google Drive"`/`remoteFolder`/`s3.{endpoint,bucket,pathStyle}` are normalized automatically before validation.
- **`GET /panel/xray/getDefaultJsonConfig`**: Retrieve the default Xray JSON configuration template (default blocking outbounds use `freedom` with `firewall` rules rather than deprecated `blackhole`).
- **`POST /panel/xray/rollback`**: Roll back to the last working configuration.
- **`GET /panel/xray/getRollbackStatus`**: Retrieve rollback status flag and reason.
- **`GET /panel/xray/getXrayResult`**: Retrieve the latest Xray startup/validation result string.
- **`POST /panel/xray/testOutbound`**: Test outbound connectivity and latency. Form fields: `outbound` (JSON string), optional `allOutbounds` (JSON array string to resolve `sockopt.dialerProxy`).
- **`GET /panel/xray/getOutboundsTraffic`**: Get cumulative traffic per outbound tag.
- **`POST /panel/xray/resetOutboundsTraffic`**: Reset outbound traffic counters (form field `tag`; pass `"-alltags-"` to reset all).
- **`POST /panel/xray/warp/:action`**: Manage Cloudflare WARP integration. Supported `:action` values:
  - `data` — read stored WARP registration data
  - `del` — delete stored WARP registration
  - `config` — generate WARP outbound config
  - `reg` — register WARP device (optional form fields `privateKey`, `publicKey`)
  - `license` — apply WARP+ license (form field `license`)
  - `tunnel` — switch WARP tunnel mode (form field `tunnel`)

---

## 8. Code Examples

### cURL Example

```bash
# 1. Login and save session cookie
curl -s -c cookies.txt -X POST "http://YOUR_SERVER:2053/login" \
  -H "Content-Type: application/json" \
  -d '{"username": "admin", "password": "your_password"}'

# 2. Get server status
curl -s -b cookies.txt "http://YOUR_SERVER:2053/panel/api/server/status"

# 3. List all clients
curl -s -b cookies.txt "http://YOUR_SERVER:2053/panel/api/clients/list"

# 4. Create a new client
curl -s -b cookies.txt -X POST "http://YOUR_SERVER:2053/panel/api/clients/create" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user1@example.com",
    "totalGB": 53687091200,
    "expiryTime": 0,
    "enable": true,
    "inboundIds": [1]
  }'

# 5. List remote nodes (admin)
curl -s -b cookies.txt "http://YOUR_SERVER:2053/panel/api/nodes/list"

# 6. Restart Xray core
curl -s -b cookies.txt -X POST "http://YOUR_SERVER:2053/panel/api/server/restartXrayService"
```

### Python Example

```python
import requests

BASE_URL = "http://YOUR_SERVER:2053"
USERNAME = "admin"
PASSWORD = "your_password"

session = requests.Session()

# 1. Login
login_resp = session.post(f"{BASE_URL}/login", json={
    "username": USERNAME,
    "password": PASSWORD
})
login_data = login_resp.json()
if not login_data.get("success"):
    raise Exception(f"Login failed: {login_data.get('msg')}")
print("Logged in successfully!")

# 2. Fetch all clients
clients_resp = session.get(f"{BASE_URL}/panel/api/clients/list")
clients = clients_resp.json().get("obj", [])
print(f"Found {len(clients)} clients:")
for c in clients:
    print(f"  - [{c.get('id')}] {c.get('email')} (Enabled: {c.get('enable')})")

# 3. Create a client with 50 GiB traffic limit
new_client_payload = {
    "email": "py_client@domain.com",
    "totalGB": 50 * 1024 * 1024 * 1024,  # 50 GiB in bytes
    "expiryTime": 0,                     # 0 = indefinite
    "limitIp": 2,
    "enable": True,
    "inboundIds": [1]                    # Link to Inbound #1
}
create_resp = session.post(f"{BASE_URL}/panel/api/clients/create", json=new_client_payload)
print("Create client response:", create_resp.json())

# 4. Check Server System Status
status_resp = session.get(f"{BASE_URL}/panel/api/server/status")
status = status_resp.json().get("obj", {})
print("Xray State:", status.get("xray", {}).get("state"))
print("Xray Version:", status.get("xray", {}).get("version"))
print("CPU Usage:", status.get("cpu"), "%")
print("Memory Used:", status.get("mem", {}).get("current"), "/", status.get("mem", {}).get("total"))
```
