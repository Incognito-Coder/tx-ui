# Changelog

All notable changes to **TX-UI** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [v1.0.2] - 2026-12-31

### 🚀 Features & Enhancements
- **Xray-core v26.12.31 Sync & Compatibility**:
  - Require Xray-core `v26.12.31` or later (`minSupportedXrayVersion`, `build.sh`, `build.ps1`, `DockerInit.sh`, `.github/workflows/release.yml`, `API.md`, `docs.html`, and all 13 locales).
  - **Finalmask `tsudoku` (replacing removed `sudoku`)**: Replaced `sudoku` TCP/UDP mask models and forms (`inbound.js`, `outbound.js`, `stream_finalmask.html`, `stream_finalmask_fields.html`, `outbound.html`) with `tsudoku` (`password` UUID with generator button, `paddingRate` 0–1, `lowEntropy`) and 13-locale translations.
  - **XDRIVE `db` Backend & Unified Schema**: Added `db` storage backend (PostgreSQL, MySQL, Redis) with scheme-aware Redis (`db.prefix`) vs SQL (`autoCreateTable`, `deleteBatchSize`, `disablePrefetch`, `prefetchCount`, `prefetchBytes`, `maxOpenConns`, `maxIdleConns`) controls; migrated UI models and forms to unified `endpoint` and `s3.{region,prefix}`; and added `xray.NormalizeXDriveLegacy` in `xray/finalmask.go` (invoked from `NormalizeStreamSettings` and `internal/sub/subJsonService.go`) to migrate legacy `"Google Drive"` service aliases, `remoteFolder`, and `s3.{endpoint,bucket,pathStyle}`.
  - **Routing `userLevel`**: Added `userLevel` PortList matching field to `xray_rule_modal.html`, routing table info popover in `xray.html`, and all 13 locales.

### 🐛 Bug Fixes & Improvements
- **Outbound Modal & Table Fixes**:
  - Fixed `ObjectUtil.isArrEmpty` in `utils.js` returning `false` for `null`/`undefined` (fixing `Outbound.VLESSSettings.fromJson` / `VmessSettings.fromJson` crash on flat outbounds) and guarded `vnext` with `Array.isArray` checks in `outbound.js`.
  - Added missing `TlsStreamSettings.fromLinkParams` and set `security: 'tls'` in `Outbound.fromHysteriaLink` so Hysteria2 link imports preserve `tlsSettings` (including `pinSHA256`, `sni`, `alpn`, `vcn`, `fp`, and `ech`).
  - Fixed `findOutboundAddress` in `xray.html` for `Protocols.Socks` (was mismatched `Protocols.SOCKS`), added missing `Protocols.Hysteria`, removed undefined `Protocols.MIXED`, avoided `undefined:undefined` for empty `DNS` addresses, and guarded array/endpoint entries.
- **Modal Rendering & UI Fixes**:
  - Replaced decoded `&#10;` with `\n` inside the XDRIVE `db` `:placeholder` JS expression in `stream_xdrive.html` and `outbound.html`, fixing silent Vue template compile failures that broke `#inbound-modal` (Add/Edit Inbound) and `#out-modal` (Add/Edit Outbound).
  - Fixed light-mode unfilled progress bar and dashboard gauge tracks in `panel.css` (using `var(--ui-border)` and overriding Ant Design Vue's `#f3f3f3` trail color via `html:not(.dark)`), scoped track backgrounds to `.ant-progress-line .ant-progress-inner`, and kept `.ant-progress-circle .ant-progress-inner` transparent in both light and dark themes.
  - Aligned the Remark Model multi-select and separator select in `settings.html` using a flex layout (`gap: 8px`, `align-items: flex-start`) so both sit flush at `38px` and keep proper spacing in LTR and RTL.

### 🔧 Dependencies
- Updated Go modules in `go.mod` / `go.sum` and synced `vendor/`:
  - `github.com/xtls/xray-core`: `v1.260327.1-0.20261222153708-cb0b20ee851d` (v26.12.22) → `v1.260327.1-0.20261231044821-b1ed35bdafa1` (v26.12.31)
  - Removed unused indirect `github.com/gorilla/websocket` (`v1.5.3`)

## [v1.0.1] - 2026-12-22

### 🐛 Bug Fixes & Improvements
- **Xray-core v26.12.22 Sync & Config Compatibility**: Require Xray-core `v26.12.22` or later (`minSupportedXrayVersion`, `build.sh`, `build.ps1`, `DockerInit.sh`, `.github/workflows/release.yml`, translations, and docs); validate inbound, outbound, routing, and template settings with Xray-core before saving; flatten legacy VLESS/VMess `vnext` and Trojan/Shadowsocks/SOCKS/HTTP `servers` outbounds in backend normalization, `Outbound.fromJson`/`VLESSSettings`/`VmessSettings`, Xray outbound address display, and subscription JSON (`subJsonService.go`); strip removed `flow` from legacy Trojan outbounds; migrate top-level `mux` to VLESS/VMess `settings.multiplex` (`maxInnerConns`, `xudpMaxInnerConns`, `maxReuseTimes`, `xudpMaxReuseTimes`, clamping negatives to `0`) and omit deprecated top-level `mux` and empty `reverse`; migrate Freedom `finalRules` (`blockDelay` → `delay`) to `firewall` and `proxyProtocol` to TCP `proxy-protocol` finalmask; replace default `blackhole` templates with Freedom `firewall` blocking rules; restrict QUIC `brutal` congestion to Hysteria transports in UI forms; and preserve geodata, version, and form settings cleanly.
- **PostgreSQL DSN TimeZone Quoting (`config/config.go`)**: Sanitize and unquote `XUI_DB_TIMEZONE` in `sanitizePGTimeZone` and place unquoted `TimeZone` before `password` in `GetPostgresDSN()` so `gorm.io/driver/postgres` does not forward literal single quotes to PostgreSQL (`SQLSTATE 22023`).
- **TLS, REALITY & Transport Handling**: Keep valid TLS and REALITY defaults, accept TLS handshakes without SNI when the panel domain is an IP, add ECH config lists to share links and Hysteria 2 certificate pins, omit unsupported ECH force-query values from subscription output, and preserve form settings that do not have dedicated fields.
- **Runtime & Routing Reliability**: Keep active clients online through traffic resets, normalize live VLESS user updates, share probe results across balancers, clear stale flow and mux values, and avoid exposing a Shadowsocks 2022 server key when every multi-user client is disabled.
- **Link & Host Validation**: Correct mKCP, SIP002, Trojan, Hysteria 2, and other legacy proxy-link imports; parse brutal bandwidth units using decimal (`1000`-base) powers matching Xray-core `Bandwidth.Bps()`; and normalize IP domains during host validation.
- **Backup Restore & Xray Restart Handling**: Redirect to the restored panel base path after a database import and restart Xray once around the import, reporting startup failures.
- **UI Text Alignment & Vertical Padding**: Replace asymmetric vertical text offsets with symmetric vertical padding and flexbox centering across buttons, tags, badges, single/multi selects, text/number/date inputs, login fields, sidebar and Theme submenu items, tabs, radio buttons, checkboxes, switches, pagination, tooltips/popovers/toasts, and calendar controls (`panel.css`, `login.html`, `clients.html`, `docs.html`, `inbounds.html`, `xray.html`).
- **Web Security, Auth & Access Control**: Add per-IP failed-login rate limiting, persist session writes on credential/secret/inbound updates, enable TLS `Secure` cookies and encrypted cookie stores, use timing-safe secret comparisons and cryptographic random secrets, remove duplicate unauthenticated server routes, enforce login/permission/inbound scopes across server, inbound, API backup, and node-client handlers, validate JSON/form request payloads and forwarded IP/host headers, restrict remote sub-template downloads cleanly, and escape rendered logs against XSS.
- **Concurrency, Networking & Runtime Fixes**: Synchronize `XrayAPI`, `xray.Process`, and `ServerController` caches; isolate per-locale HTML rendering and thread-safe `i18nBundle` initialization; eliminate `sync.Mutex` value copies in subscription services; track `mtproto` process generations in traffic polling and `CheckClientIpJob` local loggers; close `amneziawgnet` DNS, egress, netstack, and port-forward lifecycle leaks; rotate node-agent traffic batch IDs across merges; tighten CLI flag/reset/startup shutdown checks, WireGuard key validation, PostgreSQL DSN escaping, and Linux `/proc/net/*` counting; and fix the Minecraft profile API path in inbound/outbound JS models.

### 🚀 Features & Enhancements
- **Xray-core v26.12.22 Finalmask, Freedom & TUN Features**: Add UDP `"turn"` finalmask (with socket-opening UDP mask ordering in `xray/finalmask.go` and JS models), TCP `"proxy-protocol"` finalmask, `xdns` domain `alphabet`, expanded `xmc` options (`protocolVersion`, `paddings`/`noPadding`, `dataChannel`/`paddingChannel`, `yggdrasil`), Freedom `firewall` block `reply` (`none`/`http`/`custom` base64 response), Windows TUN adapter `guid`, VLESS/VMess `settings.multiplex` controls (`settings.html`, `outbound.html`), and matching 13-locale translations.
- **Outbound and Finalmask Support**: Add DNS outbound rules, loopback sniffing, dial socket options, WireGuard UDP masks, and the supported finalmask ordering; write Trojan, Shadowsocks, SOCKS, and HTTP outbounds in flat core format while continuing to read legacy settings.
- **Xray Settings & Transports**: Expose missing transport, TLS, REALITY, and XHTTP settings, including the supported XHTTP session ID placement; add Freedom socket strategy handling and extra inbound listening ports.
- **Routing Rules**: Expose process matching and webhooks with deduplication settings, preserving existing webhook headers when editing rules.

### 🔧 Dependencies
- Updated Go modules in `go.mod` / `go.sum` and synced `vendor/`:
  - `github.com/xtls/xray-core`: `v1.260327.1-0.20261109052709-676eaf66f8f0` (v26.11.9) → `v1.260327.1-0.20261222153708-cb0b20ee851d` (v26.12.22)
  - `golang.org/x/crypto`: `v0.60.0` → `v0.61.0`
  - `golang.org/x/net`: `v0.63.0` → `v0.65.0`
  - `golang.org/x/sys`: `v0.50.0` → `v0.51.0`
  - `google.golang.org/grpc`: `v1.85.0` → `v1.86.0`
  - Indirect updates: `github.com/apernet/quic-go` (`→ v0.65.1-0.20261109005002-2895f039137a`), `github.com/miekg/dns` (`v1.1.73` → `v1.1.74`), `lukechampine.com/blake3` (`v1.4.1` → `v1.5.3`)
  - `github.com/valyala/fasthttp`: `v1.81.0` → `v1.82.0` (#245)
  - `golang.org/x/text`: `v0.44.0` → `v0.45.0` (#248)

## [v1.0.0] - 2026-12-21

### 🐛 Bug Fixes & Improvements
- **Iran Geodata Rules Source (`x-ui.sh`, `build.sh`, `build.ps1`, `DockerInit.sh`, `.github/workflows/release.yml`, `README*.md`)**:
  - Switched `geoip_IR.dat` and `geosite_IR.dat` download URLs, GitHub release API checks, `update_geo` CLI labels, and localized README acknowledgments from `chocolate4u/Iran-v2ray-rules` to [`FDeghy/Iran-v2ray-rules`](https://github.com/FDeghy/Iran-v2ray-rules).
- **Installer & Shell CLI Update Reliability (`install.sh`, `x-ui.sh`)**:
  - Defined missing `LOGW`, `ui_box_top`, `ui_box_line`, `ui_kv_item`, `ui_box_bottom`, and `cyan`/`white` colors in `install.sh` so installer summaries render cleanly on `/bin/sh`.
  - Replaced in-place overwrites of `/usr/bin/x-ui` in `install.sh`, `update_menu()`, and `update_shell()` with atomic temp-file staging (`mv -f`) and interactive `reload_or_show_menu` (`exec /usr/bin/x-ui`), preventing running `/bin/sh` (`dash`) scripts from hitting offset/syntax errors during self-upgrades.
  - Restored true UTF-8 box-drawing characters (`╭─╮│├─┤╰─╯`) and consistent 58-column padding across `ui_box_*` helpers and PostgreSQL summary boxes in `x-ui.sh`.
- **Database Integrity Status Badge (`internal/web/html/xui/settings.html`, `internal/database/maintenance.go`)**:
  - Fixed PostgreSQL `ok (PostgreSQL)` integrity status rendering as a red error tag in `settings.html` by matching `ok`, `ok ...`, and `ok(...)` in `dbIntegrityOk` (with a `blue` spinning `sync` state while loading).
  - Updated `GetDBStatus()` for PostgreSQL to verify connectivity via `SELECT 1;` if `pg_database_size(current_database())` fails instead of unconditionally reporting `"ok (PostgreSQL)"`.
- **404 & Favicon Security (`internal/web/controller/util.go`, `internal/web/web.go`, `internal/web/html/404.html`)**:
  - Prevented unauthenticated and out-of-base-path 404 pages from exposing the configured panel path or navigation links, and removed the root favicon redirect that disclosed the base path.
- **Client Device HWID Persistence (`internal/sub/device.go`, `internal/web/service/node_client.go`)**:
  - Corrected the database column used to store and clear client device HWIDs so device records persist against `device_hw_id`.
- **UI, Theme & Responsive Layout Fixes**:
  - **Light Mode & Theme Submenu Polish (`themeSwitch.html`, `panel.css`)**: Removed pre-mount `.dark` class mutations on `#app` (preventing Vue 2 `staticClass` lock-in) and exposed reactive `currentTheme` so switching between Dark, Ultra-Dark, and Light modes updates cleanly; compacted theme swatch spacing with auto scroll-into-view and scoped `.panel-menu-logout` rules away from `:last-child` so `Theme Color` no longer displays a logout divider or red hover tint.
  - **Sidebar Rendering & Dark Empty-State SVGs (`common_sider.html`, `panel.css`, `controller/util.go`)**: Removed `breakpoint="md"` from `#sider` and disabled `.anticon + span` width/opacity transition lag so sidebar labels remain unclipped at full width during `fullPage` captures and desktop collapses cleanly; styled Ant Design Vue 1.7 `<svg>` empty-state placeholders for Dark Mode; and used `c.Request.URL.Path` for `request_uri` so routes with query parameters (e.g., `/panel/clients?inboundId=1`) keep the sidebar selection active.
  - **Page & Modal Audits (`clients.html`, `xray.html`, `settings.html`, `docs.html`, `login.html`, `inbound_info_modal.html`, `vless.html`, `outbound.html`, `common.js`, `translate.*.toml`)**: Fixed mobile `Clients` table column widths/scrolling at `390px`, added localized `pages.xray.infoDesc` across all 13 languages and widened `Routing Rules` column widths, removed stray `<td>` and empty badges in `inbound_info_modal.html`, capitalized/localized VLESS `Decryption`/`Encryption` and API Docs Light/Dark button labels, aligned the Secret Token `Confirm` button in `settings.html`, fixed login `autocomplete` attributes (`current-password`, `one-time-code`), and declared `const now` in `common.js`.
- **Subscriptions & Database Portability (SQLite & PostgreSQL)**:
  - **Ended/Disabled Subscriptions (`internal/sub/`)**: Kept disabled, expired, and quota-depleted local and node clients in `SubService.GetSubs` and `SubJsonService.GetJson` responses while fixing unlimited/expired/exhausted display status in `sub.html`, and replaced SQLite-only `JSON_EACH`/`JSON_EXTRACT`/`JSON_TYPE` SQL in `getInboundsBySubId`, `getInboundsByEmail`, and `getFallbackMaster` with DB-agnostic GORM + Go JSON queries and nil safety checks.
  - **DB-Agnostic Services & Safe Cleanup (`inbound.go`, `node.go`, `setting.go`)**: Replaced SQLite-specific `JSON_EACH`, `JSON_EXTRACT`, `INSTR`, and unconditional `VACUUM "main"` calls in `InboundService` using shared JSON extraction helpers; removed the global unlinked `node_clients` wipe from `DelInbound`; added `mtproto` `users` handling in `DelInboundClient`; fixed `NodeService.DeleteNode` force cleanup for `InboundClientIps` by orphan email; and treated missing IP-limit log files as disabled in `GetIpLimitEnable`.
- **Xray Core & Outbound Deprecation Fixes**:
  - **Freedom `noises` & `fragment` Migration (`xray/finalmask.go`, `xray/process.go`, `service/xray.go`, `xray_setting.go`, `outbound.go`, `subJsonService.go`, `outbound.js`, `outbound.html`)**: Extracted canonical `xray.NormalizeFreedomLegacyMasks` and `xray.NormalizeOutboundsJSON` helpers to migrate deprecated Freedom `settings.noises` and `settings.fragment` into `streamSettings.finalmask.udp` (`noise`) and `streamSettings.finalmask.tcp` (`fragment`) across Xray config generation, DB template saves (`SaveXraySetting`), outbound testing (`createTestConfig`), disk-based fallback/rollback startup (`process.Start`), and generated JSON subscription `direct_out` configs (`streamSettings.sockopt.domainStrategy: "UseIP"`); removed deprecated `Fragment` and `Noises` inputs from the Freedom form, exposed `FinalMask` controls for Freedom outbounds (`canEnableFinalMask`), and auto-migrated legacy Freedom JSON when opened in `Outbound.fromJson()`.
- **Backend Reliability, Concurrency & Node Sync**:
  - **Client Updates, Renewal & Auto-Delete (`service/node_client.go`, `controller/node_client.go`, `auto_delete_depleted_clients_job.go`)**: Passed `database.GetDB()` instead of the committed transaction in `AutoRenewNodeClients`, unified JSON and form field binding (`secret`, `adTag`, `preSharedKey`/`psk`, `publicKey`, `privateKey`, `forwardedPorts`, `limitIp`, `tgId`, `auth`, `security`) in `NodeClientController.update`, and scoped `AutoDeleteDepletedClientsJob` client lookups to `traffic.InboundId` across all supported protocols.
  - **Localization, Node Agent & Input Guards (`locale.go`, `internal/node/`, `node_manager.go`, `server.go`, `warp.go`)**: Added `sync.RWMutex`, request-scoped localizers, nil checks, and parameter separator guards in `locale`; persisted `NewConfig` payloads in `Agent.handleHotSync` and added a 2-second mutex cache on `collectHostTelemetry`; guarded `GetXrayLogs` negative counts/line bounds and Xray key-pair parsing in `ServerService`; and added 30s HTTP client timeouts and safe JSON assertions in `WarpService`.

### 🚀 Features & Enhancements
- **Port-Scoped Remote Node Services & Multi-Panel Host Isolation**:
  - **Per-Port Service, Env & Data Isolation**: `NodeService.GetInstallDetails` (`internal/web/service/node.go`) now generates port-scoped node service names (`x-ui-node-<port>`), environment files (`/etc/x-ui/x-ui-node-<port>.env`), and working directories (`/etc/x-ui/node-<port>`) across systemd, OpenWrt `procd`, and Alpine OpenRC so multiple independent panels can attach to different ports on the same node host without overwriting services or configs. Includes safe migration detection for legacy `x-ui-node` installs on matching ports.
  - **Isolated Node Xray Core & Log Files**: `xray.NewNodeProcess` (`xray/process.go`) and `node.Agent` (`internal/node/agent.go`) isolate per-instance Xray `config.json`, config test temp files (`.test.json`), and relative log filenames inside each node instance's `DataDir`, defaulting empty Xray `"error"` logs to `<DataDir>/xray-error.log`.
- **Full CLI & Interactive Node Management (`x-ui node`)**:
  - **Dedicated Node CLI (`x-ui.sh`, `cmd/node.go`)**: Added `x-ui node <list|status|start|stop|restart|enable|disable|log|info|uninstall> [port]` and interactive Menu Option `29` supporting multi-port `x-ui-node-<port>` instances as well as legacy `x-ui-node` across systemd, OpenWrt `procd`, and Alpine OpenRC, plus `--env` support on `x-ui node` (`cmd/node.go`).
- **Database Migration & Safe SQLite ↔ PostgreSQL Switching (`cmd/migrate.go`, `internal/database/`, `x-ui.sh`)**:
  - **Transactional Table Transfer & Zero-Value Preservation**: Replaced duplicate table loops in `internal/database/maintenance.go` with `copyTableBatch` and `transferPanelData`, mapping rows via GORM schema column maps so `gorm:"default:true/false"` fields (`User.CanResetTraffic`, `User.CanViewLinks`, `Inbound.Enable`, `Node.Enable`, `NodeClient.Enable`) preserve exact `false` zero values across migrations, validating SQLite headers + checkpointing WAL on import, and staging PostgreSQL-to-SQLite exports atomically before replacing the target DB file.
  - **Terminal Switching & Connection Pre-Checks**: Added `x-ui migrate test-pg` (`database.TestPostgresConnection`), `--sqlite` override flag, automatic connectivity verification (`test_pg_env_*`) before committing PostgreSQL `.env` settings, fixed `install_postgresql()` (`psql -d "$pg_dbname"`), removed silent error suppression in `run_db_migration`, and routed panel database config cleanly without cross-loading node `.env` files.
- **Hardened Staff & Admin RBAC Controls**:
  - **Fail-Closed Backend Authorization (`internal/web/controller/`)**: Added `requireLoginUser`, `requireAdminUser`, `requireUserPermission`, and `requireStaffWrite` helpers; removed fail-open `if user != nil` checks; enforced `inbounds:edit` + scoping on `reorderInbounds`, `logs:read` on `server/logs` and `server/xraylogs`, admin-only guards on `getConfigJson`/`getSubTemplateContent`/`previewSubTemplate`, scope filtering across client/online/depleted/disabled endpoints, `/panel/setting/updateSelfPassword` for all authenticated accounts, and last-admin protection in `UserService.UpdateStaffUser`.
  - **RBAC UI, Self-Password Bar & Staff Presets (`internal/web/html/`, `common.js`)**: Added shared `XuiPerms` permission evaluator, `user-account-bar` component in the sidebar (with centered collapsed icon mode and saved desktop collapse state preservation) for self-service password changes across all roles, fail-closed `currentUser` defaults and `userCaps` enforcement on `index.html`, `inbounds.html`, `inbound_client_table.html`, and `clients.html`, plus localized quick staff permission presets and multi-select `AllowedInbounds` scoping in `settings.html`.
- **13-Language Localization Completeness (`internal/web/translation/`, `locale_test.go`)**: Completed all missing and untranslated UI/FinalMask/Outbound/Telegram Bot translation strings across all 13 supported locales (`en_US`, `ar_EG`, `es_ES`, `fa_IR`, `id_ID`, `ja_JP`, `pt_BR`, `ru_RU`, `tr_TR`, `uk_UA`, `vi_VN`, `zh_CN`, `zh_TW`) and added automated TOML/template key parity tests.
- **Documentation**: Updated localized `README` files (`README.md`, `README.fa_IR.md`, `README.ar_EG.md`, `README.es_ES.md`, `README.ru_RU.md`, `README.zh_CN.md`) with v1.0.0 multi-panel node isolation, CLI `x-ui node` & `x-ui migrate` guides, RBAC upgrades, and `/panel/api/nodes` API documentation.

### ⚡ Performance & UI Improvements
- **Dashboard Startup Hydration & Background CPU Spike Reduction (`controller/server.go`, `service/`, `job/`, `xray/process.go`)**:
  - **Immediate Overview Status Hydration**: Warm `ServerController.lastStatus` at startup, refresh synchronously on `/panel/api/server/status` when nil/stale, prevent `startStatusLoop()` / `startDataRefreshLoop()` from skipping the initial load when `document.hidden` is true, and refresh immediately on `visibilitychange`.
  - **Reduced Idle Background CPU & Allocation Spikes**: Cached `xray.GetAccessLogPath()` by `config.json` size/mtime, replaced 10-second full inbound JSON unmarshaling in `CheckClientIpJob.hasLimitIp()` with a targeted regex pre-filter on enabled inbounds, cached unchanged `xrayTemplateConfig` outbounds in `AmneziaWGJob`, pooled `XrayService.GetXrayTraffic()` gRPC connections, throttled idle empty-traffic DB sweeps in `XrayTrafficJob` to 15s, cached geofile `.version` lookups by size/mtime, and smoothed sub-second `cpu.Percent` probes in `ServerService.GetStatus`.
- **Remote Node Agent & Panel Manager Optimizations**:
  - **Single-RTT Telemetry & Batched Sync (`internal/node/`, `internal/web/service/node_manager.go`)**: Enriched `TrafficResponse` with host/Xray telemetry so panel polling fetches status and traffic deltas in one request (falling back to `/health` only for older agents), eliminated duplicate `GetXrayConfigForNode` rebuilds via `SyncNodeWithConfig`, coalesced polled node traffic deltas into a single DB transaction per cycle, and added `POST /panel/api/nodes/syncAll`.
  - **Lock Separation, Hash Fast-Path & Pooled gRPC (`internal/node/agent.go`, `xray/process.go`)**: Split `Agent` locking (`configMu` vs `mu` `sync.RWMutex`) so `/health` and `/logs` do not block during Xray restarts, skipped redundant JSON unmarshaling via payload SHA-256 fast-path, pooled persistent Xray API gRPC connections in `Agent`, and cached `xray -version` output by binary size/mtime.
- **Remote Node Xray Log Viewer Fix (`xray/log_writer.go`, `internal/node/agent.go`, `nodes.html`)**: Added a 300-line thread-safe ring buffer to `xray.LogWriter` (`RecentLines`) as an automatic fallback when Xray logs to memory/stderr, added bounded tail file reading (`readLastLines`, 128KB window, `?limit=`/`?count=` up to 500 lines) in `/logs`, and enhanced `nodes.html` with line-count selection, log source metadata, and auto-scroll.
- **UI Responsiveness & Polished Shell Scripts**:
  - **High-FPS UI Cleanup & Sidebar Page-Switch Effect (`panel.css`, `common_sider.html`, `index.html`)**: Removed GPU-heavy card/collapse/modal-mask `backdrop-filter: blur(...)`, broad `transition: all`, and hover `scale` transforms; added a subtle GPU-composited sidebar page-switch fade + top accent progress bar with `pageshow` bfcache restoration and `prefers-reduced-motion` support; replaced busy `while(true)` polling loops with visibility-aware cancellable `setTimeout` loops and deep Vue watchers; added debounced removable `resize` listeners.
  - **Unified Go & Polished Shell CLI (`main.go`, `cmd/`, `x-ui.sh`, `install.sh`, `build.sh`)**: Consolidated legacy flag handling through `cmd.NormalizeCLIArgs` + `cmd.Execute()`, ensured DB initialization in setting commands, cached `detect_init_system`/`detect_libc` in shell scripts, coalesced redundant `setting -show true` invocations, replaced unsafe env sourcing with `awk`-based key readers, and standardized uniform box-drawing UI helpers and logging across `x-ui.sh`, `install.sh`, and `build.sh`.

### 🔧 Dependencies
- Updated Go modules in `go.mod` / `go.sum`:
  - `github.com/mymmrac/telego`: `v1.12.1` → `v1.14.0`
  - `github.com/shirou/gopsutil/v4`: `v4.26.10` → `v4.26.11`
  - `github.com/valyala/fasthttp`: `v1.80.0` → `v1.81.0`
  - `golang.org/x/crypto`: `v0.59.0` → `v0.60.0`
  - `modernc.org/sqlite`: `v1.62.0` → `v1.64.0`
  - `github.com/jackc/pgx/v5`: `v5.10.0` → `v5.13.0` (`github.com/jackc/puddle/v2`: `v2.2.2` → `v2.2.3`)
  - `github.com/mattn/go-sqlite3`: `v1.14.52` → `v1.14.53`
  - `github.com/bytedance/sonic`: `v1.15.4` → `v1.15.5`, `github.com/go-playground/validator/v10`: `v10.30.5` → `v10.30.6`, `github.com/klauspost/compress`: `v1.20.4` → `v1.20.5`, and `github.com/ebitengine/purego`: `v0.11.2` → `v0.11.3` (pruned unused `github.com/grbit/go-json`)

## [v0.9.9] - 2026-11-29

### 🚀 Features & Enhancements
- **Remote Nodes & External Inbounds (Multi-Server Architecture)**:
  - **Centralized Control Plane + Remote Traffic Exit**: Assign any inbound to execute on an external node server while keeping all client records, quotas, expirations, online limits, and subscriptions centralized on the main panel (`internal/database/model`, `internal/web/service/node.go`).
  - **Standalone `x-ui node` Agent (`cmd/node.go`, `internal/node/`)**: Lightweight node daemon secured with panel-generated pinned ECDSA TLS certificates and per-node Bearer tokens, managing remote Xray lifecycle, incremental config sync, health telemetry (CPU, RAM, uptime, Xray version/state), live log streaming, and traffic delta reporting.
  - **One-Click Node Setup (`systemd` & OpenWrt `procd`)**: Built-in install script generator with automatic environment setup (`/etc/x-ui/x-ui-node.env`), per-node traffic usage coefficient multipliers (`0.5x`, `1x`, `1.5x`, `2x`, custom), and either panel-inherited or per-node validated Xray JSON templates.
  - **Live Sync, Traffic Aggregation & Subscriptions**: Automatic `HotSyncSession` config pushes on inbound/client mutations, background `NodeMonitorJob` health & traffic collection, and automatic node host substitution in client links and `/sub` endpoints (`internal/sub`).
  - **Nodes Management UI & 13-Language Localization**: New `/panel/nodes` page (`nodes.html`) featuring cluster KPI cards, status filter pills, empty-state onboarding, click-to-copy endpoints, CPU/RAM usage bars, searchable node logs modal, inbound node selector (`dbinbound.js`, `inbounds.html`), and full translations across all 13 supported locales.
- **Full OpenWrt & `musl` libc Router Support**:
  - **Static `musl` Release Binaries & Build Tooling**: Updated `.github/workflows/release.yml`, `build.sh`, and `build.ps1` to cross-compile Linux release binaries statically against `musl` (`cross-tools/musl-cross` toolchains with `CGO_CFLAGS="-D_LARGEFILE64_SOURCE"`, `-linkmode external -extldflags '-static'`, `GOMIPS=softfloat` for 32-bit MIPS, or pure-Go `CGO_ENABLED=0` static fallback on non-MIPS targets), bundle `x-ui.init`, add `openwrt-*` target aliases, pass `-mod=readonly` when `vendor/` is out of sync (`build.sh`, `build.ps1`, `Dockerfile`, `release.yml`), and guard GitHub Release uploads with `startsWith(github.ref, 'refs/tags/')` for branch workflow runs.
  - **OpenWrt `procd` Init Script (`x-ui.init`)**: Added native `/etc/init.d/x-ui` `procd` service support loading `/etc/x-ui/x-ui.env`, exporting `XUI_BIN_FOLDER`, `XUI_DB_FOLDER`, and `XUI_LOG_FOLDER`, setting `nofile` limits, and cleaning up child processes on stop.
  - **Pure POSIX `/bin/sh` Installer & Management Script**: Rewrote `install.sh` and `x-ui.sh` with LF line endings and zero `bash` dependencies to run natively on OpenWrt BusyBox `ash`, `opkg`/`apk`, `procd`, UCI firewall rules, `logread` logs, `kmod-tcp-bbr`, `musl` detection, MIPS/MIPSLE endianness detection, and `wget`/`uclient-fetch`/`curl`.
  - **Runtime OpenWrt Portability & Manual Install Docs**: Updated Go binary path resolution (`config/config.go`, `main.go`, `xray/process.go`, `internal/mtproto/process.go`), in-panel self-update & restart/log fallbacks (`internal/web/controller/server.go`, `internal/web/service/server.go`), and added POSIX `sh` + `procd` manual installation guides across all localized READMEs (`README.md`, `README.fa_IR.md`, `README.ar_EG.md`, `README.es_ES.md`, `README.ru_RU.md`, `README.zh_CN.md`).

- **Subscription Template File Upload & Live Editor Controls**:
  - **Local `sub.html` Template Upload Section**: Added a dedicated "Upload File" tab with an interactive drag-and-drop zone (`a-upload-dragger`) in the Sub Template Manager modal (`settings.html`) to upload local `sub.html`, `index.html`, or `.tpl` files with direct file apply and editor-load options.
  - **Editor Upload Toolbar Action**: Added an "Upload File" button directly inside the Live Editor toolbar (`settings.html`), allowing administrators to import local HTML files directly into CodeMirror and inspect live rendered output immediately.
  - **`subCustomUI` Persistence on Save**: Updated `ServerController.saveSubTemplateContent` (`internal/web/controller/server.go`) to persist `SetSubCustomUI(true)` when saving template content.
  - **13-Language i18n**: Added translation keys for all new upload actions and tabs across all 13 supported languages.

### 🐛 Bug Fixes & Improvements
- **Panel and Xray CPU Usage**: Reduced repeated status, traffic, and node polling work; bounded concurrent node checks, cached slower-changing status data, processed access logs incrementally, and removed redundant Xray traffic work. Restored 5s and 10s auto-refresh choices for nodes, clients, and inbounds (15s remains the default).
- **Nodes Page Mobile Layout**: Refined the mobile toolbar and table spacing, moved row actions into the overflow menu, removed inline IP and template badges, and aligned status badges.
- **Remote Node Polling Load**: Reduced health and traffic polling from every 2 seconds to every 10 seconds, limited full config drift checks to once per minute unless a node is dirty or unhealthy, scoped config reads to the target node, and serialized telemetry writes with traffic commits. Skipped duplicate idle client sweeps while local Xray's per-second traffic job is active.
- **Node Client Quota Sweep Cost**: Replaced per-client traffic queries inside quota enforcement with one batched read per sweep, shortening SQLite write transactions as the node-client count grows.
- **Remote Node Client Enforcement & Traffic Retention**: Keep disabled, expired, and quota-exhausted clients out of active inbound configs, force remote node syncs when client eligibility changes, and preserve pending traffic totals across Xray restarts.
- **Sub Template Modal Mobile Layout & CodeMirror Scrolling**:
  - **Mobile Card Button Overlap Resolution**: Eliminated action button overlap on theme catalog cards across mobile screens by switching to standardized `<a-button>` components and responsive flex wrappers (`.sub-theme-card-actions`).
  - **Smooth CodeMirror Scrolling & Mobile Sizing**: Fixed code editor scrolling and touch trapping on iOS and mobile devices by removing `overflow: hidden !important;` on `.CodeMirror`, enabling `-webkit-overflow-scrolling: touch` and `overscroll-behavior: contain` on `.CodeMirror-scroll`, making editor and preview panes responsive (`100%` width on mobile), and auto-refreshing CodeMirror layout on tab switches.
- **Documentation & Stargazers Links**:
  - Updated the "Star History" section and replaced stargazers chart links across all localized READMEs (`README.md`, `README.ar_EG.md`, `README.es_ES.md`, `README.fa_IR.md`, `README.ru_RU.md`, `README.zh_CN.md`).

### 🔧 Dependencies
- Updated Go modules in `go.mod` / `go.sum`:
  - `github.com/valyala/fasthttp`: `v1.78.0` → `v1.80.0`
  - `github.com/amnezia-vpn/amneziawg-go/v3`: `v3.1.20260828` → `v3.1.20261116`
  - `modernc.org/sqlite`: `v1.55.0` → `v1.62.0`
  - `modernc.org/libc`: `v1.74.1` → `v1.81.2`
  - `golang.org/x/net`: `v0.62.0` → `v0.63.0`
  - `golang.org/x/crypto`: `v0.58.0` → `v0.59.0`
  - `github.com/quic-go/quic-go`: `v0.64.1` → `v0.65.0`
  - `github.com/klauspost/compress`: `v1.20.3` → `v1.20.4`
  - Indirect dependency updates: `golang.org/x/text` (`v0.43.0` → `v0.44.0`), `golang.org/x/sync` (`v0.24.0` → `v0.25.0`), `github.com/dustin/go-humanize` (`v1.0.1` → `v1.1.0`), `github.com/ncruces/go-strftime` (`v1.0.0` → `v1.1.0`), and `modernc.org/memory` (`v1.11.0` → `v1.12.1`).

## [v0.9.8] - 2026-11-13

### 🚀 Features & Enhancements
- **WireGuard Outbound Protocol Parser (`wireguard://` & `.conf`)**:
  - **Dual Format Parser**: Enhanced the Outbound creation modal with native parsing for both standard WireGuard INI configuration files (`.conf` format containing `[Interface]` and `[Peer]` sections) and `wireguard://` link URIs in `outbound.js`.
  - **Direct `.conf` File Upload**: Added an upload button (`Upload .conf`) in the Outbound modal (`outbound.html`, `xray_outbound_modal.html`) that reads and automatically parses `.conf` and `.txt` files directly into outbound form fields and JSON representations.
  - **Full Parameter Extraction**: Seamlessly extracts private key, address/CIDR, MTU, reserved bytes (`0,0,0`), peer public key, preshared key (PSK), endpoint host/port, allowed IPs, persistent keepalive, and workers.
  - **Interactive Import UI**: Updated outbound modal input placeholders and toasts (`outbound.html`, `xray_outbound_modal.html`) to guide administrators in importing WireGuard configs as easily as VMess, VLESS, Trojan, SS, and Hysteria2.

- **In-Panel Live Subscription Template Editor & Dynamic Preview**:
  - **Interactive Live Editor**: Added a full-featured subscription template editor directly inside the Settings Sub Template modal (`settings.html`). Features a side-by-side layout with code editor on the left and a live sandbox preview iframe on the right.
  - **Syntax Highlighting & Responsive Width**: Integrated CodeMirror 5 XML & HTML-Mixed modes with syntax highlighting for HTML tags, attributes, strings, comments, and Go template tags `{{ ... }}`. Extended modal dialog width to 1420px (96vw) for an expansive coding environment.
  - **Real-Time Dynamic Preview API**: Added `POST /previewSubTemplate` endpoint rendering realistic mock subscription profiles across multiple protocol links (VLESS Reality, VMess WS, Trojan TLS, WireGuard, Hysteria2), formatted traffic usage stats, expire date counters, and QR code details.
  - **Instant Save & Core Synchronization**: Implemented `POST /saveSubTemplateContent` with template syntax pre-validation, mock execution test run, persistent atomic disk synchronization across `/etc/x-ui/html` and `sub/html`, automatic `subCustomUI` activation, and graceful panel hot-reloading.
  - **Template Content Management**: Added `GET /getSubTemplateContent` with automatic fallback to embedded template assets (`htmlFS`) when custom templates are absent.

- **Multi-Staff RBAC Management & Inbound Scoping**:
  - **Role-Based Access Control (RBAC)**: Added multi-staff administrative support with granular role tiers (`admin`, `staff`, `viewer`) and permission management stored in the `User` database model.
  - **Granular Operational Scopes**: Added explicit scoped rules and permissions for database backup/export (`CanBackupDB`), database restore/import (`CanRestoreDB`), Xray service control (`CanOperateXray`), Geo data updates (`CanOperateGeo`), and viewing configs/QR codes (`CanViewLinks`).
  - **Viewer Restrictions & Capabilities**: Strictly forbidden `viewer` accounts from performing database backups/restores, Xray operations (stop/restart/rollback/install), and Geofile updates on both backend APIs and UI, while explicitly empowering viewers to inspect connection configurations and display QR codes across `clients.html` and `inbounds.html`.
  - **Direct Client Connection URI & QR Access**: Added one-click **Copy URI** button and single-inbound **QR Code** button directly inside each linked inbound menu item in `clients.html`. Dynamically generates full protocol connection URIs (`vless://`, `vmess://`, `trojan://`, `wg://`, etc.) for instant clipboard copying.
  - **Tabbed QR Code Modal**: Added multi-inbound tabbed QR modal and direct QR modal support for viewers across `clients.html` and `inbound_client_table.html`.
  - **Inbound Data Visibility for Viewers**: Resolved inbound retrieval filtering in `InboundController.getInbounds` so viewer and staff accounts receive the inbound list to populate `inboundMap` and generate client connection links without permission errors.
  - **403 Forbidden Action Feedback**: Enforced immediate 403 Forbidden alerts and toasts across `index.html`, `inbounds.html`, and `clients.html` whenever an unauthorized user touches or triggers restricted operations.
  - **Inbound Access Scoping**: Implemented inbound-level scoping (`AllowedInbounds`), allowing administrators to restrict staff users to managing specific inbounds (e.g. `[1, 2, 5]` or comma-separated `1, 2, 5`) or full panel access (`*`). Inbound listings, edits, and operations are strictly filtered by user scope in `inbound.go`.
  - **Node Client Controller Scoping**: Scoped all operations in `node_client.go` (`list`, `create`, `bulkCreate`, `update`, `del`, `bulkDel`, `setLinks`, `bulkSetLinks`, `toggle`, `resetTraffic`, `clearDevices`) so staff can only view and manage clients linked to their allowed inbounds.
  - **Permission Guards & Viewer Role**: Restricted `viewer` accounts to read-only access across the board, automatically disabling or hiding action buttons (add inbound, add client, bulk operations, edit, delete, enable toggles) across `inbounds.html` and `clients.html`.
  - **Traffic Reset Permissions**: Added fine-grained permissions for traffic resets (`CanResetTraffic`), restricting client and node traffic reset capabilities to authorized staff or full admins.
  - **403 Forbidden Access Control & i18n**: Added custom themed 403 Forbidden page (`403.html`) and backend HTTP 403 responses on unauthorized page or API access. Fully localized across all 13 supported languages.
  - **Staff Administration UI**: Enhanced the "Staff & Access Control" management tab in Settings (`settings.html`) with interactive user listing, operational scope tags (`Traffic Reset`, `Xray Control`, `Geo Updates`, `DB Backup`, `DB Restore`, `Configs & QR`), and expanded modal forms for configuring custom scoped rules and granular permissions.
  - **Security Safeguards**: Enforced admin-only authorization on all staff management API endpoints (`/staff/list`, `/staff/add`, `/staff/update/:id`, `/staff/delete/:id`), prevented self-deletion of active accounts, and protected against deleting the last remaining administrator.

- **Factory Reset in CLI & Web UI (with Session Destruction)**:
  - **Web UI Factory Reset**: Added interactive Factory Reset option under the "Database Maintenance" section in Settings (`settings.html`) with dual-confirmation popconfirm modal.
  - **CLI Factory Reset**: Added `x-ui reset` CLI command (`cmd/reset.go`), root CLI command `reset`, and interactive option 28 in `x-ui.sh`.
  - **Clean State Restoration**: Cleanly wipes SQLite database file or PostgreSQL schema, re-initializes tables, recreates default admin credentials, and automatically restarts Xray core.
  - **Immediate Session Destruction**: In `session.go`, `ClearSession(c)` purges session data, sets cookie `MaxAge: -1`, deletes `tx-ui` cookies on both root and `base_path`, purges `localStorage` and `sessionStorage`, and invalidates all lingering browser sessions across user recreate, immediately forcing redirection to `/login`.

- **PostgreSQL Multi-Engine Database Support (GORM)**:
  - **Universal Database Engine**: Added first-class PostgreSQL support alongside existing SQLite engine via `gorm.io/driver/postgres` (`v1.6.3`) and `pgx/v5` (`v5.10.0`), allowing horizontal scalability, cloud RDS/Aurora hosting, and high-availability multi-instance setups.
  - **Flexible Configuration Options**: Configure via `XUI_DB_TYPE=postgres` with connection strings through `XUI_DB_POSTGRES_DSN`, `DATABASE_URL`, or individual environment variables (`XUI_DB_HOST`, `XUI_DB_PORT`, `XUI_DB_USER`, `XUI_DB_PASSWORD`, `XUI_DB_NAME`, `XUI_DB_SSLMODE`, `XUI_DB_TIMEZONE`).
  - **Production Connection Pooling**: Configured connection pool parameters (50 max open connections, 10 max idle connections, 1-hour connection max lifetime) for high performance under heavy concurrent subscriber load.
  - **Interactive CLI & Systemd Environment**: Added database configuration submenu (Option 27 & `x-ui database`) in `x-ui.sh` to switch engines, configure credentials, and save to `/etc/x-ui/x-ui.env`. Updated `x-ui.service` with `EnvironmentFile=-/etc/x-ui/x-ui.env` and `cmd/run.go` to load environment files automatically.
  - **Automated PostgreSQL Installer & Setup in `x-ui.sh`**: Added automated PostgreSQL server installation and cluster setup accessible via `x-ui postgres` (or Option 27 submenu). Automatically detects Linux package managers (`apt`, `dnf`, `yum`, `pacman`, `apk`), installs packages, initializes cluster directories, starts and enables `postgresql.service`, creates database and user with secure random credentials, configures `pg_hba.conf` and schema ownership for PostgreSQL 15+, and saves configuration to `/etc/x-ui/x-ui.env`.
  - **Cross-Engine Backup & Restore**: Added `database.ImportSQLiteToPostgres` and `database.ExportPostgresToSQLite`. When tx-ui is running on PostgreSQL, exporting a backup downloads a standard SQLite database containing all records, and importing an SQLite database seamlessly populates PostgreSQL with automatic sequence synchronization.
  - **Zero Data-Loss Engine Switching**: Added bidirectional CLI data migration prompts and commands (`x-ui migrate sqlite-to-pg` and `x-ui migrate pg-to-sqlite`, `x-ui migrate-to-pg`, `x-ui migrate-to-sqlite`) when switching engines in `x-ui.sh`. Automatically transfers existing users, inbounds, clients, traffics, seeders, and settings between SQLite and PostgreSQL, eliminating data loss when toggling database backends.
  - **Live PostgreSQL Telegram Bot Backups**: Updated `Tgbot.sendBackup` to dynamically export live PostgreSQL data into SQLite format before transmitting via Telegram, preventing empty or stale backup delivery when using PostgreSQL.
  - **Engine-Aware Database Maintenance**: Adapted database health checks (`GetDBStatus`), maintenance optimization (`Optimize`), and space reclamation (`Vacuum`) to conditionally run PostgreSQL-native queries (`pg_database_size`, `ANALYZE`, `VACUUM`) while preserving SQLite-specific `PRAGMA wal_checkpoint` and WAL pragmas.

- **Themed 404 Not Found Page & Unmatched Route Handling**:
  - **Dedicated Error Page (`404.html`)**: Added a custom, beautifully styled 404 page adhering to TX-UI design language, consistent with the existing 403 Forbidden page, supporting light, dark, and ultra-dark themes.
  - **Graceful Unmatched Path Handling**: Attached Gin `engine.NoRoute(...)` and `controller.Render404` to handle incorrect paths cleanly. Intelligently serves JSON error responses for API, server, and AJAX calls, and renders the 404 template with navigational actions ("Back to Inbounds", "Go Back", "Logout", or "Back to Home") for browser requests.
  - **Complete 13-Locale Translations**: Localized `[pages.notFound]` (`title`, `subtitle`, `desc`, `backToInbounds`, `backHome`, `back`, `logout`) across all 13 supported languages.

- **Extended Multi-Architecture Cross-Compilation & Builder Tooling**:
  - **Expanded Architecture Matrix**: Extended cross-compilation scripts (`build.ps1`, `build.sh`, `Makefile`) to support 10 additional architecture targets: `linux-riscv64`, `linux-mips`, `linux-mipsle`, `linux-mips64`, `linux-mips64le`, `linux-ppc64le`, `linux-loong64`, `freebsd-amd64`, `freebsd-arm64`, and `freebsd-386` (increasing total platform matrix from 12 to 22 platforms).
  - **Pure-Go SQLite Driver for CGO-Free Cross-Compilation**: Implemented automatic dual-driver SQLite support with build tags ([sqlite_cgo.go](file:///c:/Users/mrali/GolandProjects/tx-ui/internal/database/sqlite_cgo.go) and [sqlite_nocgo.go](file:///c:/Users/mrali/GolandProjects/tx-ui/internal/database/sqlite_nocgo.go)). Upgraded pure-Go driver dependencies to `modernc.org/sqlite v1.55.0` and `modernc.org/libc v1.74.1`, providing full CGO-free support for `windows/386` and `linux/loong64` and resolving runtime stub errors when running on target systems without C cross-compilers.
  - **Platform-Neutral Connection Counters**: Added [sys_other.go](file:///c:/Users/mrali/GolandProjects/tx-ui/internal/util/sys/sys_other.go) with `//go:build !darwin && !linux && !windows` implementing `GetTCPCount()` and `GetUDPCount()` via `gopsutil/v4/net`, enabling clean cross-compilation for FreeBSD (`freebsd-amd64`, `freebsd-arm64`, `freebsd-386`).
  - **Installer Architecture Support**: Updated `install.sh` architecture detection to automatically recognize all 7 cross-builder Linux architectures (`riscv64`, `mips`, `mipsle`, `mips64`, `mips64le`, `ppc64le`, `loong64`).
  - **MIPS Toolchain & ABI Compatibility**: Aligned 32-bit MIPS cross-compilation (`linux-mips`, `linux-mipsle`) with standard `mips-linux-gnu` toolchain ABI, preventing `gnu/stubs-o32_soft.h` header missing errors in CI/CD environments.
  - **GitHub Actions Release CI/CD Expansion & Fixes**: Updated `.github/workflows/release.yml` with cross-compilation matrix entries, cross-compiler toolchains, pure-Go fallback modes, exit-code validation on Windows, missing Xray asset bundling for `linux-loong64`, and automated packaging for all 22 target platforms.

### 🐛 Bug Fixes & Performance Improvements
- **Database Backup Restore & WAL Salt Collision (`SQLITE_NOTADB: 26`)**:
  - **Eliminated `file is not a database (26)`**: Resolved the restore failure when importing database backups by ensuring the uploaded file descriptor is explicitly flushed (`tempFile.Sync()`) and closed (`tempFile.Close()`) before SQLite attempts to inspect or lock it.
  - **Isolated Database Pre-Validation**: Implemented `database.ValidateSQLiteDB` to verify database schema and run `PRAGMA integrity_check` in an isolated connection without touching or mutating the global application database handle.
  - **Clean WAL Teardown & Salt Synchronization**: Properly closed active database connections (`database.CloseDB()`) before file operations, and purged old stale `-wal` and `-shm` files to prevent SQLite from attempting WAL crash recovery against mismatched salts from a previous database instance.
  - **Safe Rollback**: Implemented automatic backup and rollback safeguards that restore the previous database files if imported database migration fails.

- **CPU Throttling & Sampling Optimization**:
  - **Eliminated Cooldown CPU Waste**: Resolved excessive CPU usage caused by the Telegram CPU monitoring job by checking the 10-minute alert cooldown window *before* invoking the blocking 1-second `cpu.Percent(time.Second, false)` sampling call in `check_cpu_usage.go`. During cooldown, the job now returns immediately in nanoseconds instead of wasting 1 second blocking a goroutine every 10 seconds.
  - **Dynamic Scheduling**: Registered CPU check job unconditionally with dynamic evaluation in `web.go`, allowing `tgBotCpuNotify` and `tgCpu` threshold changes in Settings to take effect immediately without requiring a panel restart.
  - **Cooldown Reset Helper**: Added `ResetCpuAlertCooldown()` to clear cooldown state when CPU settings are updated.

- **Package Import Cycle Decoupling**:
  - **Clean Circular Dependency Resolution**: Decoupled circular import between `internal/sub` and `internal/web/service` by housing subscription template preview and persistence routines in `internal/sub/template.go` and referencing them directly from `controller/server.go`.

- **Modern Fluid UI, Contrast & Animation Refinements**:
  - **Comfortable Light Theme Tone**: Refined light-mode panel background (`--ui-bg: #e8edf4`) to eliminate eye glare while preserving crisp card surfaces.
  - **High-Contrast Disabled Action Tags**: Fixed invisible disabled action items in light mode (`Stop`, `Restart`, `Backup & Restore`, etc.) with high-contrast text (`#475569`), clear slate borders (`#cbd5e1`), and soft backgrounds (`#e2e8f0`).
  - **Double-Border & Corner Clipping Elimination**: Removed outer container borders around CodeMirror in Live Subscription Template Editor (`.sub-template-cm`) and unified gutter border-radius, eliminating jagged corner clipping.
  - **Padded Check List Tiles**: Transformed staff permission checkboxes into styled, responsive card tiles (`.staff-perm-grid` & `.staff-perm-item`) with comfortable padding, hover transitions, and full RTL layout support.
  - **Refined Action Dropdown Layout**: Contained QR code triggers strictly within the client table 3-dot dropdown menu.
  - **Fluid Global Easing & Speed Tuning**: Re-tuned global animation timing (`panelTabEnter`, `list`, dialog easing) to ensure smooth, natural transitions rather than rushed animations.

- **WireGuard Subscription URI Parameter Aliases & Client Compatibility**:
  - **Multi-Client Query Parameter Aliasing**: Added parameter alias mapping in `subService.go` for server public key (`publickey`, `pubkey`, alongside `public_key`) and pre-shared key (`presharedkey`, `psk`, alongside `preshared_key`), resolving configuration import failures in V2Box, Shadowrocket, and Happ while preserving full compatibility with Streisand.
  - **Dual Casing & Format Support in JSON Subscriptions**: Supported dual casing (`publicKey` / `public_key`, `presharedKey` / `preshared_key`, `privateKey` / `private_key`) and snake_case aliases in `subJsonService.go` and `inbound.js`.

- **CodeMirror JSON Editor Visual Polish & Corner Clipping**:
  - **Corner Radius & Stroke Clipping**: Refined CodeMirror JSON editor borders, outline box-shadows, and gutter border-radius inside inbound and outbound modal tabs, eliminating sharp corner clipping and double borders in both light and dark themes.

- **Safe HTML Template Formatting & Lexer Compliance**:
  - **Parser Stability**: Normalized HTML attribute formatting and indentation across all 63 template files while ensuring Go template actions (`{{ ... }}`) remain strictly atomic on single lines, preventing template lexer syntax errors (`unterminated quoted string`).

- **Index & Inbounds Template Syntax & Runtime Stabilization**:
  - **HTML Attribute Quote Nesting**: Fixed premature attribute tokenization in `index.html` where nested double quotes inside `:title="... '{{ i18n "..." }}' ..."` broke HTML parsing and risked syntax errors on localized strings containing apostrophes; introduced a dedicated `forbiddenText` data map for clean Vue property binding.
  - **Eliminated Premature Method Closure in `inbounds.html`**: Removed an errant duplicate closing brace after `pagination(obj)` that prematurely closed `methods: {}` and triggered fatal JavaScript syntax errors (`missing ) after argument list` / `Unexpected token '}'`).
  - **Static Attribute Title Binding**: Replaced dynamic binding `:title="'{{ i18n "pages.inbounds.autoRefreshInterval" }}'"` with standard static attribute `title='{{ i18n "pages.inbounds.autoRefreshInterval" }}'` in `inbounds.html` and `clients.html`, eliminating inner quote collisions.
  - **Strict Mode Compliance & Global Scope Leak Prevention**: Eliminated deprecated `with (msg.obj)` in `inbounds.html` `getDefaultSettings` in favor of direct object property assignments, and declared all implicit globals (`dbInbound`, `clientId`, `clientStats`, `remained`, `now`, `sizeOptions`, `p`, etc.) with `const`/`let` across all client table calculation routines and modals.
  - **Runtime State & Property Normalization**: Initialized `hostName: ''` and full `appStats` object (`tx_update`, `panel_version`) in `index.html` `Status` constructor to prevent `undefined` interpolation and guarded update popovers. Defaulted `backupModal.show({ ... } = {})` parameters and ensured non-mutating copy for `xraylogModal.formatLogs` to avoid array mutation on reverse.

## [v0.9.7] - 2026-11-10

### 🚀 Features & Enhancements
- **Xray-core v26.11.9 Integration & Core Alignment**:
  - **Dependency Upgrade**: Upgraded `github.com/xtls/xray-core` from commit `a4a3dff5b20c` (`v26.10.31`) to commit `676eaf66f8f0` (`v26.11.9`), alongside `golang.org/x/net` (`v0.62.0`), `klauspost/cpuid/v2` (`v2.4.2`), `refraction-networking/utls` (`20261108164504`), and `xtls/reality` (`20261108101329`).
  - **Modern Fingerprints & uTLS Integration**:
    - Registered modern uTLS fingerprints in `inbound.js` and `outbound.js`, including `hellochrome_155` (new default fingerprint in Xray-core #7135), `hellochrome_133`, `hellochrome_131`, `hellochrome_120`, `hellofirefox_148`, `hellofirefox_120`, `hellosafari_26_3`, `helloios_14`, `helloedge_106`, `hello360_11_0`, and `helloqq_11_1`.
  - **TUN Inbound Windows Filtering Platform (WFP) Leak Protection**:
    - Significantly expanded `autoSystemWfpBlockLeak` in `tun.html` (matching Xray-core #7315) with options for `"all"`, `"allexceptlan"`, `"icmp"`, `"tcp"`, `"udp"`, ports alone (`53`, `853`), port ranges (`tcp/8000-9000`), and CIDR prefixes (e.g. `[::/0]:all`, `1.1.1.0/24:53`).
    - Added Windows IPv6 TUN setup error handling and fallback logic (Xray-core #7325, #7332, #7341).
  - **Direct/Freedom Outbound Final Rules**:
    - Added native `finalRules` configuration support to `Outbound.FreedomSettings` (`outbound.js`) and Freedom form UI (`outbound.html`), supporting granular actions (`block`, `allow`), network protocols (`tcp`, `udp`), port specifications, IP matchers (`geoip:private`, CIDRs), configurable `delay` (superseding legacy `blockDelay`), and per-rule `logLevel` (`none`, `debug`, `info`, `warning`, `error`) (Xray-core #7329).
    - Applied default safe routing policy on MASQUE inbounds.
  - **XDRIVE Transport Google Drive Optimizations**:
    - Google Drive backend optimizations with slot path defaults (`concurrency: 64`, `flushIntervalMs: 10`, `maxPollIntervalMs: 200`), pre-warmed spare ring pools (`warmSpares`), and Windows file sharing violation retries for local backend (Xray-core #7316, #7340, #7352).
  - **VLESS Mux (mux.cool) Concurrency & Connection Scalability**:
    - Increased default Mux concurrency to `128` (was `8`) and connection capacity to `1024` (was `128`) in client settings and models to optimize throughput for modern high-concurrency transports including XDRIVE, XDNS, and XHTTP (Xray-core #4231).
  - **Log Configuration & Geodata Enhancements**:
    - Standardized root log level support (`logLevel` alongside `loglevel`) in `config.json` and web settings.
    - Automatic `.dat.gz` compression download support for XTLS/Xray-rules-dat assets (Xray-core #7334).
  - **Docker & CI/CD Alignment**:
    - Updated `DockerInit.sh` binary download URL to `v26.11.9`.
    - Updated GitHub Actions release workflows (`release.yml`) for Linux and Windows to download `v26.11.9`.
    - Updated interactive documentation (`docs.html`) mock Xray version to `v26.11.9`.
  - **Internationalization (i18n)**:
    - Added localized `delay` and expanded `autoSystemWfpBlockLeakDesc` across all 13 supported languages.

- **Telegram Bot CPU Notification Controls & Throttling**:
  - **Dedicated Toggle Switch**: Added `tgBotCpuNotify` switch in Settings UI (`settings.html`) allowing administrators to enable or disable CPU load alert notifications sent to Telegram.
  - **Zero-Threshold Disabling**: Setting `tgCpu` to `0` also safely disables CPU notifications, preventing continuous alert loops.
  - **Immediate Reaction**: Enhanced `CheckCpuJob.Run()` to check bot status, `tgBotCpuNotify`, and `threshold <= 0` on each run, applying changes immediately without requiring a panel restart.
  - **Notification Rate Limiting**: Added an alert cooldown (10-minute minimum interval between notifications) to prevent Telegram admin spam during prolonged periods of high CPU load.
  - **Conditional Cron Registration**: Guarded `CheckCpuJob` registration on server startup in `web.go` to only schedule when `tgBotCpuNotify` is enabled and `tgCpu > 0`.
  - **Complete 13-Locale Translations**: Added `tgBotCpuNotify` and `tgBotCpuNotifyDesc` localization across all 13 supported languages.

- **Local Cross-Compilation & Multi-Platform Packaging Tooling**:
  - **PowerShell Cross-Build Script (`build.ps1`)**: Complete cross-compilation and packaging script for Windows supporting 12 target architectures, host auto-detection, C compiler resolution (Host GCC, cross-GCC, Zig), pure Go fallback, and release packaging.
  - **Bash Cross-Build Script (`build.sh`)**: Feature-complete cross-compilation and packaging script for Linux, macOS, WSL, and Git Bash.
  - **GNU Makefile**: Added root `Makefile` with targets (`make build`, `make build-linux`, `make build-arm64`, `make build-windows`, `make cross`, `make package`, `make package-all`, `make test`, `make clean`).
  - **Automated Dependency Staging**: Automatically downloads and bundles matching Xray-core (`v26.11.9`), mtg-multi (`v1.16.0`), and geodata rules (`geoip.dat`, `geosite.dat`, Iranian and Russian rule variants) into `.tar.gz` and `.zip` archives matching GitHub release structures.
  - **Local Caching & Offline Fallback**: Caches downloaded core assets in `build/.cache/` and falls back to existing local `bin/` files for offline builds.
  - **Windows TUN Bundling**: Automatically packages `wintun.dll` and no-window launch scripts into Windows release packages.
  - **Documentation**: Documented local compilation and cross-compilation workflows in `README.md`.

- **Client Traffic Management in Edit Modals**:
  - **Inline Traffic Editing**: Added an interactive traffic editor directly inside both the Inbound Client edit modal (`form/client.html`, `client_modal.html`) and the Global Clients list edit modal (`clients.html`), allowing administrators to adjust upload and download counters in gigabytes (GB).
  - **Reactive Synchronization**: Connected the edit modal to `POST /panel/api/inbounds/updateClientTraffic/:email` with automatic unit conversion, live state updates, and dynamic core hot-reloading.

### 🐛 Bug Fixes
- **Freedom Outbound Noise Deprecation & Migration**:
  - **Warning Elimination**: Resolved Xray-core runtime deprecation warning (`WARNING - XRAY: common/errors: This feature "noises" in Freedom is deprecated, will be removed soon and being migrated to "noise" in "streamSettings.finalmask.udp"`).
  - **Template Cleanup**: Removed deprecated empty `"noises": []` and `"fragment": {}` from `config.json` and `default.json` default templates.
  - **Automatic Migration**: Implemented outbound normalizer in `xray.go` that automatically strips empty noise/fragment structures and migrates active Freedom noise arrays to `streamSettings.finalmask.udp` with `type: "noise"`.
  - **Automated Verification**: Added comprehensive unit test `TestNormalizeLegacyOutboundsFreedomNoises` in `traffic_reset_test.go`.

- **Depleted Client Quota Modification & Re-Enablement**:
  - **Connection Timeout Resolution**: Resolved client connection timeouts after traffic reset and client updates for depleted users.
  - **Dynamic Client Re-Enablement Without Core Restart**: Fixed an issue where depleted clients (`up + down >= total`) remained disconnected after increasing their `totalGb` until a full manual Xray restart.
  - **State-Aware Hot-Syncing**: Enhanced `NodeClientService.Update` and `InboundService.UpdateClientTrafficByEmail` to track previous exhaustion state (`wasTrafficDisabled`) and dynamically add the re-enabled client back into running Xray inbounds via the `HandlerService` API (`hotAddUserToInbound`).

- **Core Lifecycle & Rollback Nil-Safety**:
  - **Nil Pointer Protection**: Guarded against nil config pointers during rollback on core restart (`refreshAPIPort`).
  - **Config Equality Check Safety**: Ensured `p.GetConfig()` is checked for non-nil before performing equality checks in `RestartXray`, and reset restart flags when recovering with the last working configuration.

## [v0.9.6] - 2026-11-02

### 🚀 Features & Enhancements
- **WireGuard Client Configuration & QR Code Preshared Keys**:
  - **Interoperable PSK Delivery**: Standardized preshared key handling (`preSharedKey` and `psk`) across client configuration file downloads (`.conf`) and share link URLs.
  - **Complete URL Query Parameters**: Added `pre_shared_key`, `preshared_key`, and `psk` URL parameters to `wireguard://` links and QR codes, ensuring compatibility across diverse client apps (v2rayN, NekoBox, Shadowrocket, Streisand, etc.).
  - **Client Modal & Bulk Sync**: Synchronized `preSharedKey` and `psk` across client creation/edit forms, bulk client generation, and detail modal downloads.
  - **Key Transparency**: Added Public Key, Private Key, and Preshared Key fields directly into the Client Details modal table.
  - **Subscription Service Parity**: Ensured preshared keys are preserved in both standard URI (`subService.go`) and JSON (`subJsonService.go`) subscription outputs.

- **Xray-core v26.10.31 Integration (26.10.21 -> 26.10.31)**:
  - **Dependency Upgrade**: Upgraded `github.com/xtls/xray-core` from commit `1b1647cd9ddf` (`v26.10.21`) to commit `a4a3dff5b20c` (`v26.10.31`).
  - **XHTTP Transport Enhancements**:
    - Added support for `OPTIONS` as `uplinkHTTPMethod` in `stream_xhttp.html` (matching Xray-core #7290).
    - Added configurable HTTP/2 server parameters (`h2Params`) in `xHTTPStreamSettings` model (`inbound.js`) and UI (`stream_xhttp.html`) for fine-grained tuning of Go's `http.HTTP2Config` on SplitHTTP servers (Xray-core #7295).
  - **XDRIVE Transport S3 Storage Backend**:
    - Integrated native `"s3"` service backend in `XDriveStreamSettings` (`inbound.js`, `outbound.js`), inbounds (`stream_xdrive.html`), and outbounds (`outbound.html`).
    - Added support for S3 endpoint, region, bucket, path-style addressing, and S3 credentials (AccessKeyID, SecretAccessKey, session token) (Xray-core #7231).
    - Integrated multi-slot ring buffering session management for Google Drive backend (Xray-core #7217).
  - **TUN Inbound WFP Leak Protection**:
    - Enhanced `autoSystemWfpBlockLeak` in `tun.html` with tag mode to support custom `tcp/<port>` and `udp/<port>` leak-blocking rules (e.g. `tcp/853`, `udp/853`), alongside `windnsclient`, `dns`, and `misconfigtun` (Xray-core #7288).
  - **Security & Network Core Fixes**:
    - Disabled MPTCP by default on listeners to mitigate Linux CVE-2026-98432 while preserving explicit `sockopt.tcpMptcp` opt-in (Xray-core #7291).
    - Geodata streaming gzip decompression for asset downloads, download size limit (256 MiB), and mandatory `.dat` file extensions with >= 1 minute interval guards (Xray-core #7267, #7294).
    - Freedom outbound deprecation warnings guiding migration of legacy `fragment` and `noises` to Finalmask (Xray-core #7242).
    - WebSocket transport EOF handling on normal close frames (Xray-core #7236).
    - API commands fix for `xray api bi balancer1 balancer2` (Xray-core #7299) and `xray api adrules` (Xray-core #7276).
    - QUIC sniffer gap rejection in CRYPTO data (Xray-core #7292).
  - **Internationalization (i18n)**:
    - Added localized S3 parameters (`s3Endpoint`, `s3Region`, `s3Bucket`, `s3PathStyle`, `s3SecretsDesc`) across all 13 supported languages.
  - **Docker & Documentation Alignment**:
    - Updated `DockerInit.sh` binary download URL to `v26.10.31`.
    - Updated mock Xray version in interactive documentation (`docs.html`) to `v26.10.31`.
    - Updated feature lists in all language `README` files to reflect v26.10.31 features.

### 🐛 Bug Fixes
- **WireGuard Inbound Client Management & Stability**:
  - **Idempotent Client Traffic Creation**: Resolved `UNIQUE constraint failed: client_traffics.inbound_id, client_traffics.email` on inbound updates by making `AddClientStat` update existing records without wiping traffic usage counters.
  - **Dynamic Inbound Client Addition (Zero Restart)**: Implemented `AddUser` support for the `wireguard` protocol in `xray/api.go` via Xray's `HandlerService` gRPC API, eliminating forced Xray restarts when adding WireGuard clients.
  - **AllowedIPs CIDR Normalization**: Guaranteed valid subnet prefixes (`/32` for IPv4, `/128` for IPv6) in WireGuard peer configurations, fixing client ping/connectivity issues caused by unadorned IP addresses.
  - **Schema Fallback Resiliency**: Added fallback between `peers` and `clients` setting keys in `GetClients`, `BuildInboundConfig`, `AddInboundClient`, and `wireguardClientsAsPeers` to prevent empty peer arrays.
- **Core Lifecycle & API Port Readiness**:
  - **Eliminated Transient Connection Refusals**: Resolved `connection refused` debug errors during Xray restarts by verifying that the gRPC API port is actively accepting TCP connections before `Process.Start()` returns.
  - **Graceful Termination Wait in `Process.Stop()`**: Added process exit tracking via `doneChan` and `isStopping` flag, ensuring the terminated Xray core fully exits and releases all network ports/sockets before a new instance is spawned.
  - **Atomic Restart Lifecycle Tracking**: Added `isRestarting` state tracking in `XrayService` to prevent concurrent traffic jobs from dialing unready endpoints.
  - **Duplicate Log Suppression**: Removed redundant `Failed to fetch Xray traffic` debug logging in `GetXrayTraffic`.
- **Auto-Delete Depleted Clients Enforcement**:
  - Updated `AutoDeleteDepletedClientsJob` to check `autoDeleteDay <= 0` at the very entry point, ensuring the job does not run or log when disabled (`autoDeleteDay = 0`).
- **UI & Inbound API Robustness**:
  - **Login Secret Reactivity**: Initialized `loginSecret` in the `User` class constructor (`login.html`) to guarantee Vue reactivity and eliminated button spinner flickering on page load.
  - **Comprehensive Xray Process Nil-Guards**: Added nil-safe checks to `*xray.Process` methods and guarded live Xray API invocations across `InboundService` with `p != nil && p.IsRunning()`.
  - **API Timeout Contexts**: Added 5-second timeout contexts to `AddInbound`, `DelInbound`, and `AddUser` gRPC calls in `XrayAPI`.

## [v0.9.5] - 2026-10-26

### 🚀 Features & Enhancements
- **Telegram Bot Multi-Protocol & Core Management Overhaul**:
  - **Full Protocol Credential Support**: Upgraded Telegram Bot client addition in `internal/web/service/tgbot.go` and `inbound.go` to support automated Curve25519 keypair generation and subnet IP allocation for AmneziaWG (AWG 3.1) and WireGuard, FakeTLS secret generation for MTProto (`mtg`), cipher-compliant Shadowsocks 2022 key generation, Trojan passwords, Hysteria auth credentials (`Auth`), and Masque passwords (`MasquePass`).
  - **Direct `.conf` Profile Delivery**: Automatically decodes AmneziaWG `vpn://` configuration share links and delivers native `.conf` profile files directly to Telegram users as document attachments.
  - **Interactive Core Control & Rollback**: Added `/rollback` administrative command with status checks and confirmation handling, added quick-action buttons for `Restart Xray` and `Rollback Config` in the Telegram bot admin keyboard, and relaxed `/restart` to support both `/restart` and `/restart force`.
  - **Multi-Protocol Telegram ID Linking**: Upgraded `SetClientTelegramUserID` to resolve `clientId` across all protocols (Trojan, Shadowsocks, Hysteria, WireGuard, AmneziaWG, MTProto, Masque) and synchronize `tgId` between inbounds and the `node_clients` database.
  - **Resilient Traffic Queries**: Enhanced `GetClientTrafficTgBot` to parse both JSON spacing variants (`"tgId": %d` and `"tgId":%d`) as well as `node_clients` database records.
  - **Nil-Safety & Process Stability**: Added safeguards against nil-pointer dereferences in server usage reporting, online client statistics, and client status lookups when Xray core is restarting, uninitialized, or stopped.

- **Comprehensive Internationalization & Translation Synchronization**:
  - **Full 13-Locale Key Parity**: Completed all missing translation keys across all 13 supported languages (`en_US`, `fa_IR`, `ar_EG`, `es_ES`, `id_ID`, `ja_JP`, `pt_BR`, `ru_RU`, `tr_TR`, `uk_UA`, `vi_VN`, `zh_CN`, `zh_TW`), achieving 100% key parity with 1,156 keys per language.
  - **MTProto Proxy Localization**: Translated `[pages.xray.mtproto]` parameters (`secret`, `adTag`, `routeThroughXray`, `routeXrayPort`, `preferIp`, `proxyProtocolListener`, `throttleMaxConnections`, `pendingHandshakesMaxPerIP`) across all 13 locales.
  - **AmneziaWG Obfuscation Localization**: Added complete AWG 3.1 obfuscation parameter translations for Traditional Chinese (`zh_TW`).
  - **Telegram Bot Control Localization**: Added localized labels for quick-action buttons (`restartXray`, `rollbackConfig`, `confirmRestart`, `confirmRollback`) and updated administrative command documentation.
- **XTLS/Xray-Examples Parity & Core Configuration Fixes**:
  - **SplitHTTP (`splithttp`) Alias Parity**: Full bidirectional compatibility for `splithttp` and `xhttp` transport identifiers and settings across JSON import/export, subscription generators (`subService.go`), and JSON subscription services (`subJsonService.go`).
  - **xHTTP Transport Advanced Features**: Added UI and model support for `noGRPCHeader` (disabling gRPC headers in `stream-up` and `stream-one` modes) and `scMinPostsIntervalMs` (configurable minimum interval for POST uploads in `packet-up` mode), as well as `downloadSettings` parsing in outbound configurations.
  - **Tunnel Protocol & Modern Xray Migration**: Standardized protocol identifier as native `"tunnel"` across configuration generation, models, and UI (migrating legacy `dokodemo-door`), and prevented emission of empty `address: ""` during transparent proxy / `followRedirect` mode.
  - **REALITY `target` & `dest` Compatibility**: Dual-key synchronization for `target` (Xray >= 24.10.31) and `dest` (backwards compatibility), and preserved user-configured custom `spiderX` paths across subscription and client link generators.
  - **TLS OCSP Stapling**: Added configurable `ocspStapling` duration support for certificate file configurations in `TlsStreamSettings` and UI.
  - **Sniffing & ALPN Options**: Added `fakedns+others` to `destOverride` sniffing options and `fromMitm` to ALPN options for domain fronting and MITM forwarding configurations.
  - **Reverse Proxy Section**: Added `reverse` section (`bridges` & `portals`) to top-level `xray.Config` model and equality comparator.
  - **Shadowsocks Single-User Omission Fix**: Omitted empty `clients: []` array on single-user Shadowsocks inbounds to prevent Xray-core from discarding the primary password.
  - **Outbound TLS Peer Verification**: Added array parsing support for `verifyPeerCertInNames` matching Xray v25.2.21+ MITM and domain fronting configurations.

- **Auto-Delete Depleted Clients Setting Enforcement**:
  - **Immediate Exit on Disabled State**: Updated `AutoDeleteDepletedClientsJob` to check `autoDeleteDay <= 0` at the very entry point before emitting debug start/finish logs or executing database queries, ensuring the job does not run or log when disabled (`autoDeleteDay = 0`) in the panel.

## [v0.9.4] - 2026-10-23

### 🚀 Features & Enhancements
- **AmneziaWG Protocol Support (AWG 3.1)**:
  - **Native Runner & Kernel Integration**: Added full support for AmneziaWG (AWG 3.1) inbounds and outbounds alongside WireGuard.
  - **DPI-Resistant Obfuscation**: Implemented configurable handshake obfuscation parameters (`jc`, `jmin`, `jmax`, `s1`, `s2`, `s3`, `s4`, `h1`, `h2`, `h3`, `h4`) designed to evade Deep Packet Inspection (DPI) while preserving high wire-speed performance.
  - **Downloadable Client Configurations**: Built one-click `.conf` file download generator creating complete `[Interface]` and `[Peer]` configuration profiles with custom DNS, MTU, client private keys, server public keys, and obfuscation parameters.
  - **Mobile & Desktop Share Links**: Added support for standard `vpn://` (AmneziaWG format) and `wireguard://` share links, client QR codes, and clipboard export.

- **MTProto Proxy Integration with FakeTLS (`mtg`)**:
  - **Integrated `mtg` Sidecar**: Embedded process supervisor for `mtg-multi` (v1.16.0) across all Linux architectures (amd64, arm64, armv7, armv6, armv5, 386, s390x) and Darwin with automatic lifecycle and process monitoring.
  - **FakeTLS Domain Camouflage**: Built generator and validator for FakeTLS secrets (`ee...` / `dd...` + 32-hex secret + hex-encoded domain) enabling Telegram traffic to masquerade as standard TLS traffic to camouflage hosts (e.g., Cloudflare).
  - **One-Click Telegram Connection Links**: Direct `tg://proxy` and `t.me/proxy` link generation, interactive QR codes, and clipboard actions for seamless mobile integration.
  - **Multi-Tenant User Accounting**: Support for multiple Telegram clients under a single inbound with independent credentials, email identifiers, and status tracking.

- **External Proxy Endpoint Application Across Client Configs & URIs**:
  - **Dynamic Ingress Endpoint Overrides**: Extended `streamSettings.externalProxy` (`dest`, `port`, `remark`, `forceTls`, `clientTlsSettings`) to override client connection endpoints without changing local server listening ports.
  - **WireGuard & AmneziaWG `.conf` Export**: Configured external proxy host and port are automatically populated as `Endpoint = dest:port` in generated client `.conf` downloads, QR codes, and `vpn://` / `wireguard://` links.
  - **Telegram Proxy Share Links**: Applied external proxy host and port to `tg://proxy?server=dest&port=port&secret=...` links across frontend modals (`inbound_info_modal.html`, `qrcode_modal.html`, `clients.html`) and backend subscription services (`subService.go`, `subJsonService.go`).
  - **Automated Unit Testing**: Created comprehensive test suite in `internal/sub/sub_external_proxy_test.go` verifying endpoint overrides for AmneziaWG, WireGuard, and MTProto subscriptions and config downloads.

- **Curve25519 Cryptographic Keypair Architecture**:
  - **RFC 7748 Standard Clamping**: Implemented native `GenerateWireguardKeypair()`, `DerivePublicKey()`, and `GenerateWireguardPSK()` in `internal/util/wireguard/wireguard.go`.
  - **Client Credential Decoupling**: Fixed client private key generation for AmneziaWG and WireGuard to ensure standard 32-byte Base64-encoded Curve25519 keys are always produced, resolving issues where Trojan password strings were previously reused.
  - **Automatic Public Key Derivation**: Automatically calculates and validates the Curve25519 public key from the private key if omitted during client creation or update.

- **Finalmask Obfuscation & Stream-Masking System Overhaul**:
  - **Modular Reusable Templates**: Created `stream_finalmask_fields.html` consolidating shared mask components (`xdnsDomains`, `noiseFields`, `fragmentFields`, `sudokuFields`, `filterFields`, `udpHopFields`, `headerCustomTcp`, `headerCustomUdp`).
  - **Inbound & Outbound Parity**: Unified `stream_finalmask.html`, `stream_settings.html`, and `outbound.html` with support for all mask types across TCP and UDP (including `filter` IP ACLs, `realm`, and QUIC parameters for `masque` and `hysteria`).
  - **Standalone QUIC Parameters**: Fixed `hasFinalMask` and `toJson` in both `inbound.js` and `outbound.js` so QUIC parameters (congestion, brutal upload/download, window sizes) are saved and retained without requiring non-empty TCP/UDP mask arrays.
  - **Core Compatibility & udpHop Migration**: Stripped server-side `quicParams.udpHop` in `GenXrayInboundConfig` and `BuildInboundConfig` via `xray.TakeUDPHop` to prevent Xray-core rejection; transformed client udpHop to the required `udphop` UDP mask in `subService.go` and `subJsonService.go`.
  - **Safe Client Distribution**: Implemented `getClientFinalMaskString` and deep-cloning in subscription services to strip server-side `filter` IP ACLs and prevent leaking internal filters to client links.
  - **Expanded Share Links**: Added `fm` query/JSON export to VMess and Masque share links and link parsers.
  - **Unit Test Coverage**: Created `xray/finalmask_test.go` verifying `TakeUDPHop`, `MoveUDPHopToMask`, `UpgradeXDNSMasks`, and `StripFilterMasks`.

- **Bash Management Scripts & Aliases**:
  - **Command Alias**: Added `/usr/bin/tx-ui` symlink in `install.sh` and `x-ui.sh`, allowing users to manage the panel using either `tx-ui` or `x-ui`.
  - **Version Tag Normalization**: Enhanced `install.sh` and `legacy_version` in `x-ui.sh` to automatically normalize version inputs with or without the `v` prefix.
  - **Menu Option Range**: Fixed main menu selection prompt and error validation in `x-ui.sh` from `[0-25]` to `[0-26]` to fully include Theme Management.
  - **Branch Sync**: Fixed uninstall script URL to use the `main` branch instead of deprecated `master`.

## [v0.9.3] - 2026-10-22

### 🚀 Features & Enhancements
- **Interactive In-Panel REST API Documentation (`/panel/docs`)**:
  - Built a dedicated, interactive REST API Documentation dashboard (`docs.html`) directly inside the TX-UI web panel.
  - Added primary navigation entry in `common_sider.html` with an API icon and full localization across all 13 supported languages.
  - Features real-time endpoint search, category filtering (Auth, Clients, Inbounds, Server, Settings, Xray), HTTP method badges, parameter tables, request body schemas, and response previews.
  - Included interactive cURL generator tailored to current host/port/basePath, one-click copy buttons with instant toast feedback, and multi-language integration code examples (Python, Bash, Node.js).
  - Added `/panel/docs` and `/panel/api-docs` route mappings in `XUIController` (`xui.go`).
- **Comprehensive Documentation & README Synchronization**:
  - Synchronized all 6 project READMEs (`README.md`, `README.fa_IR.md`, `README.zh_CN.md`, `README.ru_RU.md`, `README.es_ES.md`, `README.ar_EG.md`) with the latest v0.9.3 feature set.
  - Updated API reference tables across all READMEs with Node Client connected device management, Xray core rollback controls, SQLite database optimization/cleanup endpoints, and advanced Xray configuration routes.
  - Updated `API.md` with in-panel documentation links and dedicated protocol credential documentation (`password`, `ssPassword`, `masquePass`, `auth`).
- **Automatic & Manual Config State Rollback on Core Error**:
  - **Pre-flight Configuration Verification**: Added `TestConfigFile` via `xray -test -c <path>` to validate configuration files before overwriting active `config.json`, preventing malformed JSON or incompatible options from reaching production.
  - **Immediate Core Exit Detection**: Implemented startup monitoring window in `xray/process.go` to catch instant runtime core exits (e.g., port binding conflicts or core initialization errors) and capture detailed diagnostic logs.
  - **Automatic Fallback to Last Working State**: On restart failures or core exit errors, `RestartXray` automatically reverts `config.json` to `config.json.last_working` and restores the database template (`lastWorkingXrayTemplateConfig`), immediately restarting Xray with the known-good configuration to prevent service disruption.
  - **Crash Recovery in Background Job**: Enhanced `CheckXrayRunningJob` to automatically recover and rollback to `config.json.last_working` if the core exits unexpectedly and restarting with the current config fails.
  - **Failed Config Preservation**: Automatically archives invalid configurations to `config.json.failed` upon test or startup errors for post-mortem troubleshooting.
  - **Manual Rollback API & UI Controls**:
    - Added backend endpoints: `POST /panel/api/server/rollbackXrayConfig` and `POST /panel/xray/rollback`.
    - Added status endpoints: `GET /panel/api/server/getRollbackStatus` and `GET /panel/xray/getRollbackStatus`.
    - Added rollback action tag and rolled-back warning badge to the Dashboard Xray status card (`index.html`).
    - Added "Rollback Config" action button and rollback notice alert to the Xray Settings page (`xray.html`).
    - Added localization strings across English (`translate.en_US.toml`) and Persian (`translate.fa_IR.toml`).
- **Xray-core Update to v26.10.21**:
  - Updated Xray-core to latest release commit `1b1647cd9ddf` (`v26.10.21`).
  - Synchronized `go.mod`, `go.sum`, and vendor dependencies.
- **Xray v26.10.21 Features**:
  - **Finalmask Source IP ACL Filter**: Added `filter` mask type to TCP and UDP Finalmask streams with `allowedSourceIPs` and `blockedSourceIPs` tag-based multi-input controls in Web UI (`stream_finalmask.html`) and models (`inbound.js`, `outbound.js`).
  - **Automatic Filter Mask Stripping**: Implemented `StripFilterMasks` in `xray/finalmask.go` and integrated with `subService.go`, `subJsonService.go`, and `inbound.js` (`getFinalMaskForShare`) to ensure server-side access control lists are stripped from client share links and subscriptions.
  - **XDRIVE Transport Enhancements**: Migrated Google Drive service option to canonical `google-drive` while preserving backward compatibility with existing databases; added `eagerWindowMs` and `holeTimeoutMs` configuration fields in both inbound (`stream_xdrive.html`) and outbound (`outbound.html`) modals; enabled UDP mask configuration for XDRIVE.
  - **Extended TLS Cipher Suites**: Expanded `TLS_CIPHER_OPTION` across `inbound.js` and `outbound.js` to include RSA-AES-GCM/CBC, ECDHE-CBC-SHA256, and 3DES cipher suites supported by Xray-core.
- **Design Pattern Consistency & UI Optimization**:
  - Standardized all newly added form components, tag selectors, and modal inputs with Ant Design Vue design tokens and theme-aware dropdown styling (`:dropdown-class-name="themeSwitcher.currentTheme"`).
  - Added comprehensive localization for Finalmask filter and XDRIVE settings in `translate.en_US.toml` and `translate.zh_CN.toml`.

### 🐛 Bug Fixes & Shadowsocks Protocol Alignment
- **Complete Shadowsocks & Shadowsocks 2022 Architecture Overhaul & Bug Fixes**:
  - **Single-User vs Multi-User 2022 Protocol Enforcement**: Fixed Xray core crash (`shadowsocks 2022 (multi-user): only blake3-aes-*-gcm methods are supported`) by enforcing single-user mode for `2022-blake3-chacha20-poly1305` in `CheckShadowsocks2022Keys` and automatically stripping `clients` array in `BuildInboundConfig`.
  - **Traditional Multi-User Shadowsocks Method Injection**: Added automatic client `method` assignment for legacy ciphers (`aes-128-gcm`, `aes-256-gcm`, `chacha20-ietf-poly1305`, `xchacha20-ietf-poly1305`) in `BuildInboundConfig`, eliminating `unsupported cipher method` errors while stripping `method` for SS 2022 users as strictly required by core spec.
  - **Graceful Single-User Hot-Add Promotion**: Resolved `proxy is not a UserManager` error in `hotAddUserToInbound` and `hotRemoveUserFromInbound`; gracefully catches single-user proxy states and schedules seamless core reload into multi-user mode without alarming warning logs.
  - **Accurate Subscription Link Credential Routing**: Updated `subService.go` and `subJsonService.go` to prioritize `client.SSPassword` over generic `Password` for Shadowsocks inbounds, guaranteeing valid SIP002 and Shadowsocks 2022 links (`method:serverKey:clientKey@host:port`).
  - **Clarified Inbound & Client UI Form Semantics**: Labeled Shadowsocks 2022 inbound password field as `Server PSK (Master Key)` in `form/protocol/shadowsocks.html` to eliminate ambiguity with user client passwords, added warning alert on selecting `2022-blake3-chacha20-poly1305` single-user cipher, and improved placeholder text and password generation in `clients.html`.
- **Full Protocol-Separated Password Generation & Persistence (Trojan, Shadowsocks & MASQUE)**:
  - Added dedicated `RandomUtil.randomMasquePassword()` in `utils.js` alongside `randomTrojanPassword()` and `randomShadowsocksPassword(method)`.
  - Fully decoupled credentials in Node Clients modal (`clients.html`): provided distinct form items with dedicated generator controls for **Password (Trojan)**, **Key (Shadowsocks)**, and **Password (MASQUE)**, eliminating shared password fields.
  - Added `ssPassword` and `masquePass` fields to `NodeClient` and `Client` structs in `model.go` with automatic GORM database migration, ensuring each protocol preserves its dedicated credential.
  - Resolved password reversion bug across all protocols: updated `NodeClientController.update` to properly bind and persist `ssPassword` and `masquePass`, ensuring edited passwords are not reverted or overwritten.
  - Synchronized `node_client.go` (`credsChanged`, `synthesiseClient`, `MergeIntoInboundConfig`) and `inbound.go` (`syncNodeClientOnUpdate`, `BuildInboundConfig`) to route distinct credentials per protocol and protect against cross-protocol overwrite.
  - Added proactive Shadowsocks 2022 key auto-repair in `BuildInboundConfig` to prevent core startup failures (`proxy/shadowsocks_2022: bad key`) and unwanted config rollbacks.
  - Added safe fallback polyfills in `common/js.html`, `clients.html`, and `form/client.html` preventing cached asset runtime exceptions.
- **Complete Internationalization (i18n) Synchronization Across All 13 Languages**:
  - Audited all TOML localization files against `translate.en_US.toml`, achieving 100% key coverage (0 missing keys across all languages).
  - Added natural, native translations for missing core rollback keys, Finalmask IP ACL filters, XDRIVE configuration, Node Client device management, bulk linking, and protocol credential tooltips across:
    - Persian (`translate.fa_IR.toml`)
    - Simplified Chinese (`translate.zh_CN.toml`)
    - Traditional Chinese (`translate.zh_TW.toml`)
    - Russian (`translate.ru_RU.toml`)
    - Arabic (`translate.ar_EG.toml`)
    - Spanish (`translate.es_ES.toml`)
    - Indonesian (`translate.id_ID.toml`)
    - Japanese (`translate.ja_JP.toml`)
    - Portuguese (`translate.pt_BR.toml`)
    - Turkish (`translate.tr_TR.toml`)
    - Ukrainian (`translate.uk_UA.toml`)
    - Vietnamese (`translate.vi_VN.toml`)
- **Decoupled Trojan & Shadowsocks Client Password Generation**:
  - Separated client password generation across all views: introduced dedicated `RandomUtil.randomTrojanPassword()` (alphanumeric string) and `RandomUtil.randomShadowsocksPassword(method)` (strict 16/32-byte Base64 key).
  - Refactored `form/client.html` into distinct form items for Trojan, Shadowsocks, and MASQUE, eliminating mixed password generators.
  - Enhanced Node Clients management (`clients.html`): added distinct Trojan (`Trojan ⟳`) and Shadowsocks (`SS 🔑`) generator badges, dynamic placeholder hinting key format, intelligent default protocol detection in `showAdd()`, and automatic cipher-aware Base64 key generation in bulk creation (`handleBulkModalOk`).
  - Added backend safeguards in `node_client.go` (`addClientToInboundSettings` and `hotAddUserToInbound`) guaranteeing valid Shadowsocks 2022 Base64 keys when attaching or dynamically loading clients into Shadowsocks 2022 inbounds.
  - Updated `fix_client_passwords.py` script: separated Trojan and Shadowsocks generators, added automatic validation and repair of bad Shadowsocks 2022 keys (`ErrBadKey` fix), added MASQUE protocol support, and synchronized credentials with `node_clients`.
- **Shadowsocks 2022 Key Generation & "Bad Key" Resolution**:
  - Fixed `RandomUtil.randomShadowsocksPassword(method)` in `utils.js` to generate correct key lengths: 16 bytes (Base64) for 128-bit ciphers (`2022-blake3-aes-128-gcm`, `aes-128-gcm`) and 32 bytes (Base64) for 256-bit ciphers (`2022-blake3-aes-256-gcm`, `2022-blake3-chacha20-poly1305`, etc.), completely resolving the `ErrBadKey` failure.
  - Added automatic Base64 key length validation and re-generation on method change in `inbound_modal.html`.
  - Fixed inbound method resolution in `client_modal.html`, `client_bulk_modal.html`, and `form/client.html` when generating client passwords.
- **Single-User Legacy Shadowsocks Password Visibility**:
  - Corrected conditional visibility in `form/protocol/shadowsocks.html` so single-user legacy Shadowsocks correctly displays the password input field.
- **Cipher Suite Cleanup**:
  - Removed duplicate and redundant Shadowsocks ciphers (`chacha20-poly1305`, `xchacha20-poly1305`) from `SSMethods` across `inbound.js` and `outbound.js`, standardizing on canonical `chacha20-ietf-poly1305` and `xchacha20-ietf-poly1305`.
- **Xray API Dynamic User Alteration**:
  - Fixed `xray.AddUser` for Shadowsocks 2022: corrected protobuf account payload from `shadowsocks_2022.ServerConfig` to `shadowsocks_2022.Account{Key: password}` and added fallback to `method` when `cipher` is not explicitly passed.
- **Backend Validation & Subscription Alignment**:
  - Enforced client and single-user password presence checks in `internal/web/service/inbound.go`.
  - Enhanced `genShadowsocksLink` in `subService.go` and `genServer` in `subJsonService.go` to support single-user Shadowsocks link generation and correct multi-user SIP002/SIP022 formatting.
- **MASQUE Subscription Link & JSON Generation**:
  - Included `masque` in database subscription queries in `subService.go` (`getInboundsBySubId`, `getInboundsByEmail`) and added fallback to `users` settings array, resolving HTTP 400 errors when fetching subscriptions for MASQUE users.
  - Implemented `genMasqueLink` in `subService.go` with full support for external proxies, TLS parameters (`sni`, `alpn`, `fp`, `insecure`, `ech`), and Finalmask export.
  - Implemented `genMasque` in `subJsonService.go` generating valid Xray client proxy outbounds with `network: "masque"`, TLS settings, and MASQUE credentials (`user`, `pass`).
  - Added unit test coverage in `sub_test.go` (`TestMasqueSubService_LinkAndExternalProxy`, `TestMasqueSubJsonService`).

## [v0.9.2] - 2026-10-20

### 🚀 Features & Enhancements
- **Client-Side TLS Configuration for External Proxy**:
  - Added dedicated client-side TLS configuration section when External Proxy is enabled with TLS mode (`forceTls === 'tls'`) in the inbound configuration modal (`external_proxy.html`, `inbound_modal.html`).
  - Implemented configurable client TLS options matching server TLS configuration:
    - **SNI**: Custom Server Name Indication (`serverName`).
    - **Cipher Suites**: Granular cipher suite selection (`cipherSuites`).
    - **Min / Max Version**: TLS protocol version boundaries (`TLS 1.2` / `TLS 1.3`).
    - **uTLS Fingerprint**: Browser fingerprint simulation (`chrome`, `firefox`, `safari`, `ios`, `edge`, etc.).
    - **ALPN**: Multi-select Application-Layer Protocol Negotiation (`h2`, `http/1.1`, etc.).
    - **Allow Insecure**: Certificate verification skip toggle for self-signed certificates.
    - **System CA**: Option to trust system certificates or built-in Mozilla RootCAs.
    - **ECH Config**: Support for Encrypted Client Hello configuration payload.
  - Built `ExternalProxy.TlsSettings` model class in `inbound.js` and `outbound.js` with full JSON serialization, clone, and form binding support.
  - **Subscription Share Links**:
    - Upgraded link generation across `subService.go` (`genVlessLink`, `genVmessLink`, `genTrojanLink`, `genShadowsocksLink`, `genHysteriaLink`) and Web UI (`inbound.js`).
    - Injects external proxy TLS parameters (`sni`, `alpn`, `fp`, `insecure`, `ech`) into share links when `forceTls` is set to `tls`.
  - **JSON Subscription Outbounds**:
    - Enhanced `SubJsonService.getConfig` and `SubJsonService.tlsData` (`subJsonService.go`) to propagate external proxy client-side TLS configurations into Xray client outbound definitions.
  - **Unit Testing**:
    - Added automated test coverage in `sub_test.go` (`TestExternalProxy_CustomClientTLS`) validating link generation and JSON outbound configurations for external proxies with custom client TLS.
  - **Comprehensive Localization**:
    - Added `clientTlsSettings` and `allowInsecure` translations across all 13 supported languages (`ar_EG`, `en_US`, `es_ES`, `fa_IR`, `id_ID`, `ja_JP`, `pt_BR`, `ru_RU`, `tr_TR`, `uk_UA`, `vi_VN`, `zh_CN`, `zh_TW`).

### 🐛 Bug Fixes & Refinements
- **FinalMask TCP Profile Runtime Error**:
  - Fixed `TypeError: Cannot read properties of undefined (reading 'push')` in `StreamSettings.addTcpMask` and `TcpMask.addProfile` triggered when adding non-`xmc` masks (such as `header-custom`) whose structure does not contain a `profiles` array.

## [v0.9.1] - 2026-10-17

### 🚀 Features & Enhancements
- **Client HWID & Device Model Tracking via Subscription**:
  - Implemented automatic extraction and recording of client device Hardware ID (`HWID`), device/phone model, operating system, and proxy client application from subscription requests.
  - **URL Query Parameters**: Supported explicit parameters: `?hwid=...` (aliases: `?device_id=...`, `?deviceId=...`, `?client_id=...`, `?uid=...`) and `?model=...` (aliases: `?device=...`, `?device_model=...`, `?phone=...`, `?deviceName=...`).
  - **Custom HTTP Headers**: Added support for `X-HWID`, `X-Device-Id`, `X-Device-ID`, `X-Client-HWID`, `HWID`, `X-Device-Model`, `X-Model`, `X-Device-Name`, and `Device-Model`.
  - **Zero-Config Intelligent User-Agent Resolver**:
    - **Apple iOS / iPadOS**: Maps internal hardware identifiers (e.g., `iPhone15,2` → `iPhone 14 Pro`, `iPhone16,1` → `iPhone 15 Pro`, iPads, etc.) and resolves Darwin/CFNetwork kernel versions to exact iOS versions (`Darwin/24` → `iOS 18`, `Darwin/23` → `iOS 17`, etc.).
    - **Android Devices**: Accurately parses Samsung Galaxy model numbers (e.g., `SM-S928B` → `Samsung Galaxy S24 Ultra`), Google Pixel series, Xiaomi, Redmi, POCO, OnePlus, and Android OS versions.
    - **Desktop Platforms**: Distinguishes Windows PC (`Windows 10/11`, etc.), macOS (Intel & Apple Silicon), and Linux.
    - **Client Applications**: Built-in support for V2Box, Streisand, Throne, Happ/HappProxy, v2rayNG, Exclave, Hiddify/HiddifyNext, Shadowrocket, Sing-box (SFA/SFM/SFW), Clash/ClashMeta/Clash Verge/FlClash/Stash, NekoBox/NekoRay, Surge, Loon, Quantumult X, Karing, FoXray, and a generic `<AppName>/<Version>` fallback.
  - **Database Persistence**: Extended `model.NodeClient` with device metadata and created `model.ClientDevice` table for retaining multi-device session history with automatic GORM SQLite migration.
  - **REST API Endpoints**: Added `GET /panel/api/clients/:id/devices` and `POST /panel/api/clients/:id/clearDevices`.
- **Modern Device & Subscription UI in Client Detail Modal**:
  - Built a modern 2×2 Bento Grid layout for the Client Detail Modal:
    - **Device Model Card**: Prominently shows detected or reported device model (or clean `None` status).
    - **Device HWID Card**: Features a compact code pill for the hardware ID with a one-click copy button.
    - **Client App & OS Card**: Displays styled pill badges for client application and operating system.
    - **Last Subscription Sync Card**: Shows formatted sync timestamp alongside an IP pill badge.
  - Theme-aware vector SVG icons eliminating missing font square glyphs across all operating systems and browsers.
  - Connected devices history table displaying each device's model, app/OS, IP, HWID (with copy button), and last seen timestamp.
  - Clear Devices action with instant UI state reset and confirmation toast.
  - Client search filter upgraded to search by `deviceModel` and `deviceHwid`.

### 🐛 Bug Fixes & Refinements
- **Connected Devices Deduplication & Consolidation**:
  - Fixed duplicate device entries in the connected devices list caused by IP changes, cellular/Wi-Fi transitions, and app updates.
  - Implemented multi-tier device deduplication (`DeduplicateDevices` and `MatchesDeviceInfo`) prioritizing HWID, specific hardware model, client app family, and OS.
  - Added automatic database duplicate pruning during subscription check-ins to cleanly consolidate historical records.
- **Client Detail Modal UI Cleanup**:
  - Removed subscription URL device parameter hint banner (`deviceParamHint`) to streamline the client detail interface.
- **mKCP & QUIC Congestion Localization**:
  - Fixed `Failed to localize message: message "pages.inbounds.stream.kcp.congestion" not found in language` by defining `pages.inbounds.stream.kcp.congestion` and `pages.inbounds.stream.finalmask.congestion` across all 13 supported languages (`en_US`, `zh_CN`, `zh_TW`, `fa_IR`, `ru_RU`, `uk_UA`, `tr_TR`, `pt_BR`, `es_ES`, `ja_JP`, `vi_VN`, `id_ID`, `ar_EG`).
  - Localized Congestion switches in mKCP inbound form (`stream_kcp.html`) and outbound stream settings (`outbound.html`).
- **Inbound & Client Creation Separation**:
  - Adding an inbound now defaults to 0 clients without creating dummy or random users, enforcing clean separation between inbound management and client management.
  - Protocol templates (`VLESS`, `VMess`, `Trojan`, `Shadowsocks`, `WireGuard`, `Hysteria`, `MASQUE`) updated to initialize with empty client arrays.
  - Inbounds table now displays an orange "Add Client" badge when an inbound has 0 clients.
  - Added "Add Client" and "Add Bulk" row menu actions directly in the inbounds table.
  - Updated client deletion logic to permit deleting the last client of an inbound.
  - Guarded link and subscription QR exports with warning toasts when an inbound has no clients.
- **Shadowsocks-2022 Validation & FinalMask Upstream Sync**:
  - Implemented validation for Shadowsocks-2022 multi-user passwords and single-user keys (`2022-blake3-aes-128-gcm`, `2022-blake3-aes-256-gcm`, `2022-blake3-chacha20-poly1305`) adhering to base64 length constraints.
  - Synchronized FinalMask transport stream configuration fields across inbounds (`stream_finalmask.html`, `stream_finalmask_fields.html`), outbounds, and database inbound models.
  - Added Cloudflare WARP MASQUE transport stream settings and modal generation.
  - Added Mojang Minecraft server profile generator service for authentic masquerade configurations.
- **Xray-core Alignment (v26.9.9 to v26.10.10 and Latest Main Commit)**:
  - Upgraded core dependency to latest `xray-core` (`0f3d884786f9` / v26.10.10 release) alongside updated `reality` (`83f621788ca8`), `gopher-lua`, and `x509roots/fallback` modules in `go.mod` and `vendor/`.
  - Updated default Xray-core download URLs in `DockerInit.sh` and release workflow (`release.yml`) from `v26.9.30` to `v26.10.10`.
- **TLS Built-in RootCAs & `useSystemCA` Control**:
  - Aligned with Xray-core's default behavior of using built-in Mozilla RootCAs to protect against maliciously injected root certificates in the OS.
  - Added `useSystemCA` toggle switch across Inbound TLS settings (`tls_settings.html`) and Outbound TLS settings (`outbound.html`).
  - Added serialization and state management in both inbound and outbound TLS stream models (`inbound.js`, `outbound.js`).
- **Lua Script Support for Dynamic Routing & DNS**:
  - Integrated Lua script execution panels for both Routing and DNS in Xray template settings (`xray.html`).
  - Added `routingScript` and `dnsScript` computed bindings for full bidirectional template serialization.
  - Added `Server ID` (`id`) input to the DNS server modal (`dns_modal.html`), allowing DNS servers to be easily referenced from Lua resolution scripts.
- **Noise FinalMask Lua Script Support**:
  - Added Lua `script` field to Noise FinalMask stream settings across inbounds (`stream_finalmask.html`), outbounds (`outbound.html`), and frontend models (`inbound.js`, `outbound.js`).
- **XDNS FinalMask Schema Compatibility & Normalization**:
  - Built automatic backend normalization (`NormalizeStreamSettings` in `xray.go` and `inbound.go`) converting legacy string array domain and resolver configurations to Xray v26.10.10's structured `domains` and `resolvers` schema (`names`, `addrs`, `worker`, etc.), ensuring existing database entries load seamlessly without JSON unmarshaling errors.
- **MASQUE Protocol & Transport Enhancements**:
  - Added WARP configuration options (Private Key, Public Key, Address) to MASQUE transport stream settings in `outbound.js` and `outbound.html`.
  - Added `hotAddUserToInbound` API support taking advantage of `xray api adu` compatibility for Hysteria and MASQUE.

### 🐛 Bug Fixes & Stability
- **Fixed Missing Font Glyphs**: Replaced font icon calls with inline SVGs for device indicators in the modal.
- **Client Modal Shadowsocks Guard**: Fixed client modal crash when adding the first Shadowsocks client to an inbound with 0 clients.
- **Local GCC Compilation on Windows**: Resolved missing `ld.exe` linker issue under scoop GCC toolchain.

### 🌐 Localization
- Added translation strings for `useSystemCA`, `routingScript`, `dnsScript`, and `noiseScript` across all 13 supported languages (`ar_EG`, `en_US`, `es_ES`, `fa_IR`, `id_ID`, `ja_JP`, `pt_BR`, `ru_RU`, `tr_TR`, `uk_UA`, `vi_VN`, `zh_CN`, `zh_TW`).
- Added translations for device info, client separation notice, and 0-client warnings in English (`en_US`), Chinese (`zh_CN`), and Persian (`fa_IR`).
- Synchronized FinalMask stream settings and WARP MASQUE translations across all 13 supported languages.

---

## [v0.9.0] - 2026-10-12

### 🚀 Features & Enhancements
- **Hysteria UDP FinalMask Support**:
  - Added FinalMask transport stream configuration support for Hysteria inbounds (`stream_settings.html`).
  - Dynamically configured the FinalMask interface to display supported UDP masks (`salamander`, `udpHop`, `sudoku`, `noise`, `header-custom`) while hiding TCP-specific masks for Hysteria streams (`stream_finalmask.html`).
- **Hysteria Proxy Masquerade Enhancements**:
  - Added `X-Forwarded` header switch to Hysteria masquerade settings in inbound configuration form (`stream_hysteria.html`).
  - Added `xForwarded` property and serialization support to `HysteriaMasquerade` model (`inbound.js`).
- **Comprehensive Hysteria 2 Subscription Links (`hysteria2://`)**:
  - Implemented complete Hysteria 2 subscription link generation across Go backend (`subService.go`) and Web UI (`inbound.js`).
  - **Salamander Obfuscation**: Automatically parses `salamander` UDP FinalMask into standard `obfs=salamander&obfs-password=<password>` query parameters.
  - **Port Hopping (`mport`)**: Automatically extracts multi-port hopping ranges from `udpHop` UDP FinalMask or `hysteriaSettings.udphop` into the `mport` parameter.
  - **Insecure TLS Support**: Appends `insecure=1` parameter when `allowInsecure` is enabled in TLS settings.
  - **External Proxies**: Added multi-node link generation for Hysteria when `externalProxy` endpoints are defined.
  - **JSON Subscription Outbounds**: Preserved `finalmask` stream settings on Hysteria outbounds in `subJsonService.go` and provided fallback `auth` extraction.

### 🐛 Bug Fixes & Stability
- **Separation of Manually Disabled Clients from Ended (Depleted) Status**:
  - Fixed client status categorization in `getClientCounts` (`inbounds.html`) so manually disabled clients (`!client.enable`) are strictly tracked under "Disabled" (`deactive`) and no longer appear in the "Ended" (`depleted`) popover and badge count.
  - Filtered out `deactive` client emails from `depleted` and `expiring` sets in the inbounds page `total()` computed summary.
  - Extended inbound protocol check in `setInbounds` (`inbounds.html`) to support client counters for `HYSTERIA`, `WIREGUARD`, and `MASQUE` inbounds.
  - Fixed `DelDepletedClients` and `GetDepletedClients` (`inbound.go`) to prevent manually disabled clients with remaining quota and valid expiry dates from being matched as depleted (`reset = 0 AND ((expiry_time > 0 AND expiry_time <= now) OR (total > 0 AND (up + down) >= total))`), preventing accidental deletion when deleting depleted clients.
  - Guarded client status badges and the `depleted` filter status in `clients.html` with `c.enable && isDepletedOrExpired(c)` to maintain consistent status display across all panel pages.
- **Hysteria Client Indexing & Actions**:
  - Fixed client indexing in `findIndexOfClient` (`inbounds.html`) by identifying Hysteria clients via `auth` and `email` instead of non-existent UUID `id`.
  - Added `Auth` credential row display in client information modal (`inbound_info_modal.html`).
- **Node Client Service Hysteria Authentication**:
  - Handled `nc.Auth` mapping with fallback to `nc.Password` or randomly generated credentials when attaching clients to Hysteria inbounds in `node_client.go`.
- **Nil Safety in Subscription Services**:
  - Ensured safe default initialization of `SubService` in `NewSubJsonService` and guarded `genRemark` against nil receiver dereferences.

---

## [v0.8.9] - 2026-10-10

### 🚀 Features & Enhancements
- **Database Maintenance in Panel Settings (`/panel/settings`)**:
  - Added dedicated **Database Maintenance** section displaying real-time database storage metrics, WAL size, SQLite integrity status, and corrupted/orphaned row counts.
  - **Database Status & Integrity Check**: Integrated real-time inspection querying file size, WAL size, and running `PRAGMA integrity_check(1);`.
  - **Optimize Database**: Added one-click database optimization executing `PRAGMA wal_checkpoint(TRUNCATE);`, `PRAGMA optimize;`, and `ANALYZE;` to rebuild query planner statistics and optimize table index access.
  - **Database Vacuum (Space Reclamation)**: Added database VACUUM functionality to defragment database pages and reclaim unused disk space, reporting the exact amount of reclaimed storage.
  - **Purge Corrupted & Orphaned Rows**: Built automated multi-table scanner and cleaner to safely remove:
    - Orphaned traffic records (`client_traffics`) with empty emails or pointing to deleted inbounds.
    - Ghost traffic records belonging to clients no longer present in node clients or inbound settings.
    - Broken and duplicate node client links (`node_client_links`).
    - Corrupted node client records (`node_clients`) with missing emails.
    - Orphaned and invalid client IP bindings (`inbound_client_ips`).
- **Database Maintenance REST API**:
  - Added new REST API endpoints documented in `API.md`:
    - `POST` / `GET` `/panel/setting/dbStatus` - Retrieve database size, WAL size, integrity check, and corrupted row counts.
    - `POST` `/panel/setting/optimizeDatabase` - Run WAL checkpoint, analyze, and optimize pragmas.
    - `POST` `/panel/setting/vacuumDatabase` - Defragment database and reclaim storage.
    - `POST` `/panel/setting/cleanDatabase` - Purge corrupted and orphaned database entries.
- **Multilingual Localization**:
  - Added comprehensive localization across all 13 supported languages (`en_US`, `fa_IR`, `zh_CN`, `zh_TW`, `ru_RU`, `ar_EG`, `es_ES`, `id_ID`, `ja_JP`, `pt_BR`, `tr_TR`, `uk_UA`, `vi_VN`) for all new maintenance controls, prompts, and toasts.

### 🐛 Bug Fixes & Stability
- **Fix Depleted Client Reconnection on Traffic Reset**:
  - Resolved variable shadowing in `resetTrafficUnlocked` where `reEnabled` was masked inside the database retry closure, preventing depleted clients from being dynamically added back to running inbounds in Xray-core via API upon resetting traffic.
  - Depleted clients whose traffic is reset now reconnect immediately without requiring a manual Xray-core restart.
  - Guarded `hotAddUserToInbound` with inbound enable state and dynamically re-adds sibling clients when client sync is active.
  - Routed `ResetClientTrafficByEmail` through `ResetClientTraffic` to ensure external resets (e.g., Telegram bot) properly hot-add clients to Xray-core and flag core restart when needed.
- **Elimination of Database Locks on Multi-Inbound Client Deletion**:
  - Resolved `database is locked` error occurring when deleting clients linked to multiple inbounds on the first attempt.
  - Synchronized `DelInboundClient` and `DelInboundClientByEmail` with `nodeClientOpMutex` to prevent race conditions with background node client operations.
  - Wrapped multi-inbound client deletion and unlink routines in exponential backoff retry loops (`database.ExecWithRetry`).
- **Elimination of Database Locks on Traffic Resets**:
  - Fixed database lock contention when resetting client and inbound traffic (`ResetClientTrafficByEmail`, `ResetAllClientTraffics`, `ResetAllTraffics`) by wrapping transactions in retry loops with progressive backoff.
- **Type Correction in Traffic Addition**:
  - Corrected return variable typing in `autoRenewClients` call within `AddTraffic` to prevent compilation and runtime evaluation mismatch.

### ⚡ Performance & Database Optimization
- **Immediate Transaction Locking (`_txlock=immediate`)**:
  - Configured SQLite connection DSN with `_txlock=immediate` along with WAL mode and busy timeout (`_journal_mode=WAL&_busy_timeout=10000&_synchronous=NORMAL&_txlock=immediate`).
  - Preemptively obtains SQLite write locks on transaction start, completely eliminating lock-upgrade deadlocks caused by concurrent read-then-write transactions during background traffic synchronization.
- **Transaction Retry Engine (`retry.go`)**:
  - Introduced `database.ExecWithRetry` and `database.WithRetry[T]` utility functions with exponential backoff and random jitter to absorb transient SQLite lock contention without failing user-facing requests.

---

## [v0.8.8] - 2026-10-08

### 🚀 Features & Enhancements
- **Bulk Client Inbound Link Management**:
  - Added multi-select batch assignment (`bulkSetLinks`) allowing administrators to select multiple clients and associate or replace inbound links simultaneously (`04d72ea2`).
  - Added batch link management drawer and bulk action menu integration in the Clients view (`/panel/clients`).
- **Encrypted Client Hello (ECH) Generation & Propagation**:
  - Implemented automatic ECH certificate and keypair generation for TLS/Reality inbounds (`11b5d963`).
  - Automatically propagated generated ECH configurations into outbound settings and subscription endpoints.
- **REST API Reference Updates (`API.md`)**:
  - Corrected `POST /panel/api/clients/bulkCreate` payload specifications to accurately document `{ clients: [...], inboundIds: [...] }`.
  - Added documentation for `POST /panel/api/clients/bulkSetLinks`, client traffic reset endpoints, and depleted client deletion endpoints.

### 🐛 Bug Fixes & Stability
- **Inbound Deletion Client & Link Preservation**:
  - Preserved client traffic statistics and existing link bindings when deleting an individual inbound (`10a27e13`). Clients linked to multiple inbounds retain active records and traffic counters without unintended cascading deletions.
- **SQLite Concurrency & Traffic Reset Locks**:
  - Fixed intermittent `database is locked` errors during client traffic reset operations by synchronizing write queries with `nodeClientOpMutex` and atomic database transactions.
  - Separated external gRPC / Xray API calls from the SQLite transaction window to minimize database write lock hold times.
  - Fixed client modal reset button endpoint resolution to prevent malformed API requests when `inboundId` is omitted.
- **Depleted Client Deletion via API**:
  - Resolved issue where API requests (`/panel/api/inbounds/delDepletedClients/:id` and `/panel/api/clients/delDepleted`) failed to delete depleted node clients.
  - Removed restrictive `node_client_id IS NULL` filtering in `DelDepletedClients`, cascading removal to associated inbound settings JSON, node client links, and orphaned node client records.
  - Removed nested `s.DelInbound` calls inside open transactions to prevent database deadlocks.
- **"Obtain Failed: record not found" Toast Elimination**:
  - Handled `gorm.ErrRecordNotFound` gracefully in inbound controller methods (`getInbound` and `getInbounds`), returning clean empty responses and eliminating toast error popups on stale or missing records.
  - Preloaded `ClientStats` in `GetInbound` to ensure full client traffic statistics are immediately available on single inbound queries.
- **Total GB Input & Formatting**:
  - Fixed `[[ client._totalGB + "GB" ]]` displaying `"undefinedGB"` on plain client objects in inbound client tables by formatting with `sizeFormat(client.totalGB)`.
  - Fixed Vue 2 reactivity when opening client edit modals by initializing `_totalGB` inside `Object.assign`.
  - Added `:precision="2"` and `v-model.number` to total GB inputs across client modals, preventing backspace from snapping directly to `0`.
  - Safeguarded `Inbound.ClientBase._totalGB` getter and setter against `NaN` and `null` values with integer byte rounding on save.
- **Clean Theme Session Synchronization**:
  - Fixed hybrid light/dark theme collision occurring on new browser sessions where `localStorage` was uninitialized.
  - Standardized fallback theme to dark mode across both `head.html` and `themeSwitch.html`.
  - Synchronized `.dark` and `.light` classes simultaneously across `document.documentElement`, `document.body`, and `#app` both on initialization and during theme toggle.

### ⚡ Performance & Database Optimization
- **Batch Traffic Aggregation for Depleted Client Queries**:
  - Optimized `NodeClientService.DeleteDepleted` by replacing the O(N) query loop with a single grouped aggregate SQL query, eliminating N+1 database queries.
- **Optimized Link Counter Scans**:
  - Removed unnecessary join on `inbounds` in `GetLinkedInboundsCounts`, directly querying `node_client_links` with indexed group scanning.
- **Bulk Operation Mutex Protection**:
  - Guarded bulk client linking and deletion operations with `nodeClientOpMutex` to prevent concurrent transaction collision (`9c02e220`).

---

## [v0.8.7] - 2026-10-03

### 🚀 Features & Enhancements
- **Client Traffic Reset in Edit Modals**:
  - Added a direct "Reset Traffic" action button and real-time upload/download usage indicators inside the Client Edit Modal (both Node Clients `/panel/clients` and Inbound Clients modal `/panel/inbounds`).
  - Resets usage (`up = 0`, `down = 0`) reactively in both the database and UI without requiring a full page refresh.
  - Automatically re-enables the client across both `NodeClient` and `ClientTraffic` records when reset (provided the client is not expired), preventing background jobs from immediately re-exhausting the client.
  - Robustly matches traffic records by both `node_client_id` and email, ensuring legacy records with NULL IDs are properly reset.
- **Subscription JSON URL in Client Info**:
  - Added Sub JSON URL row (`subJsonURI + subId`) with a one-click copy button to the Client Details modal (`detailModal`) alongside standard subscription links.
- **Outbound Modal Protocol Dropdown Duplicate Fix**:
  - Defined uppercase alias keys (`VMESS`, `TROJAN`, `SHADOWSOCKS`, `WIREGUARD`, `HYSTERIA`, `MASQUE`) as non-enumerable properties on `Protocols` in `outbound.js`, preventing duplicate uppercase items (e.g. `Trojan` and `TROJAN`) from displaying in the Outbound modal protocol dropdown selector.

### 🐛 Bug Fixes & Stability
- **Immediate Core Restart on Traffic Limit Exhaustion**:
  - Restored immediate Xray core process restart (`RestartXray(true)`) upon client quota or expiration limit detection in traffic collection jobs (`XrayTrafficJob`), ensuring active TCP/WebSocket/gRPC connections for exhausted clients are terminated immediately.
- **Inbound Deletion Link Cleanup & Stale Link Removal**:
  - Fixed orphaned links remaining when deleting an inbound: `DelInbound` now automatically cleans up all associated `node_client_links` and removes orphaned `node_clients` with zero remaining links.
  - Joined `inbounds` table in `GetAllWithDetails`, `GetLinks`, and `GetLinkedInboundsCounts` to filter out links pointing to non-existent inbounds, and updated client modal link selection logic.
- **Client Count Deduplication**:
  - Deduplicated total client counts and status popovers in `inbounds.html` (`total.clients`, `total.deactive`, `total.depleted`, `total.expiring`) to prevent clients linked to multiple inbounds from being counted multiple times in top summary metrics.
- **Log Viewer Debug Level Formatting**:
  - Fixed log level trimming and case conversion in `logger.GetLogs` and corrected `levelIndex` lookup in `logModal.formatLogs` (`index.html`) so `DEBUG` logs display with proper formatting in the panel log viewer.
- **CommonClass toHeaders TypeError Fix**:
  - Added missing `toHeaders` and `toV2Headers` static helper methods to `CommonClass` in `outbound.js`, resolving runtime `TypeError: CommonClass.toHeaders is not a function` when parsing stream settings (such as Masque headers).
- **Total Flow GB Stepper Fix**:
  - Fixed `<a-input-number>` stepper for the Total Flow (GB) field in client modals (`form/client.html`, `clients.html`). The up/down arrows and typed input now correctly update the underlying `totalGB` value.
  - Root cause: Vue 2 does not observe prototype getter/setter pairs (`_totalGB`) reactively through `v-model`; replaced with explicit `:value` + `@change` binding and added `:precision="2"` for proper decimal GB support.
  - Fixed client renewal via API keeping old expiration timestamps: `NodeClientController.update` now merges partial updates and handles snake_case JSON keys (`expiry_time`, `total_gb`).
  - Bidirectionally synchronized `expiry_time`, `total_gb`, `enable`, and `reset` between `node_clients`, `client_traffics`, and inbound settings JSON during client updates and renewals.
  - Synchronized group traffic calculations and auto-renew jobs (`autoRenewClients` and `NodeClientService.AutoRenew`) to update `node_clients` alongside `client_traffics`.
- **Dynamic Client Provisioning & Inbound Sync**:
  - Dynamically add and remove clients on active inbounds via Xray API without service interruption.
  - Synchronized `inbounds.settings` JSON with `node_client_links` to prevent resurrection or migration inconsistencies upon restart.
- **Modal Stepper Input Fix**:
  - Fixed numeric stepper `<a-input-number>` controls across all client and inbound modals (`clients.html`, `client_modal.html`, `client_bulk_modal.html`, `form/client.html`, `form/inbound.html`) where clicking the up/down arrows failed to increment or decrement Total GB flow.

### ⚡ Performance & Database Optimization
- **SQLite Concurrency & Lock Prevention**:
  - Enabled SQLite Write-Ahead Logging (`PRAGMA journal_mode = WAL;`), increased `busy_timeout` to 10 seconds (`10000ms`), and set `PRAGMA synchronous = NORMAL;` to eliminate `database is locked` / `database is busy` errors under concurrent operations.
  - Configured Go database connection pool (`SetMaxOpenConns(25)`, `SetMaxIdleConns(5)`, `SetConnMaxLifetime(time.Hour)`) to avoid transaction deadlocks while maximizing read throughput.
- **Logging & Core Performance**:
  - Optimized internal logger with early-return short-circuits on non-debug levels, thread-safe buffering, and precompiled regexes in log writers to minimize CPU and allocation overhead.

### 🎨 UI & Mobile Polish
- **Mobile Long Link Text Wrapping**:
  - Added robust word wrapping (`word-break: break-all; overflow-wrap: anywhere; white-space: normal`) for long subscription, Sub JSON, and configuration URLs in Client Info (`clients.html`) and Inbound Info (`inbound_info_modal.html`) modals to prevent text overflow on mobile screens.
- **Inbounds Page Simplification**:
  - Cleaned up Inbounds management page (`inbounds.html`) by removing the redundant filter switch and radio controls, maintaining a cleaner search bar interface.

---

## [v0.8.6] - 2026-10-01

### 🚀 Features & Enhancements
- **Client Auto-Refresh Controls**:
  - Added configurable auto-refresh interval selector (5s to 60s) and toggle switch to the Clients management page (`/panel/clients`), matching Inbounds refresh behavior and persisting user preferences in `localStorage`.
  - Guarded client polling with `isLoadingClients` to prevent concurrent overlapping fetches during active refreshes.
- **Mobile Responsive Optimizations**:
  - Hid "Disabled" and "Ended" (`depleted`) status tag badges on client name and near the traffic progress bar on mobile viewports (`max-width: 768px`) to keep the compact mobile table clean and prevent row stretching.
  - Added spacing and margins between auto-refresh switches and controls across both clients and inbounds pages.
- **REST API Documentation (`API.md`)**:
  - Added full REST API reference documentation covering authentication, system endpoints, server settings, inbounds, clients, subscriptions, and database backups.

### 🐛 Bug Fixes & Stability
- **Inbound Client & Database Synchronization**:
  - Fixed issue where deleted clients were resurrected on panel restart: `nodeClientService.deleteInTx()`, `RemoveLink()`, and `SetLinks()` now strip deleted/unlinked client credentials from `inbounds.settings` JSON (`clients` and `peers`), preventing `MigrateLegacyClients()` from re-importing them on startup.
  - Purged associated `client_traffics` records upon client deletion to prevent orphaned statistics.
  - Fixed client deletion abort in `DelInboundClient` when no traffic record exists by ignoring `gorm.ErrRecordNotFound`.
  - Added automatic unlinking and linking of `NodeClient` records in `UpdateInbound` when modifying clients through the inbound modal.
  - Fixed client visibility when adding clients via the legacy `/addClient` API: `AddInboundClient` now automatically links and synchronizes clients with `node_clients` and `node_client_links`.
  - Fixed client deletion via API: `DelInboundClient` and `DelInboundClientByEmail` now fully delete or unlink `NodeClient` records to prevent orphaned entries from remaining in the panel.
- **PWA Offline Asset & Logo Caching**:
  - Replaced corrupted base64 fallback icon in `offline.html` with verified, crisp 192x192 TX-UI application icon.
  - Updated Service Worker (`sw.js`) to cache version `v3` and added all application logo icons (`tx-ui-dark.png`, standard/maskable 192x192 and 512x512 icons, favicons, `manifest.json`) to `PRECACHE_ASSETS`.
  - Expanded asset interceptor to handle root `/favicon.ico` and `manifest.json` requests with offline cache fallback.
- **Server Shutdown & Restart Cleanliness**:
  - Suppressed redundant `net.ErrClosed` (`use of closed network connection`) error logs when stopping listeners in web and sub servers during panel restarts.
- **Xray & Subscription Services Stability**:
  - Resolved panic risks and nil-pointer dereferences in subscription service generators (`subService.go`, `subJsonService.go`) and Xray API client handlers.
  - Fixed Reality fingerprint generation in subscription links to prevent invalid empty values.
  - Fixed gRPC authority handling in outbound and subscription links, properly omitting empty authority fields.
  - Fixed Hysteria protocol field formatting and added FinalMask stream crash safeguards.
- **Theme & Switcher Fixes**:
  - Fixed light/dark theme toggle bug where `#app` element theme classes were not properly synchronized upon toggle.
  - Corrected checkbox background, border contrast, checked, and indeterminate/select-all states across dark mode themes (preventing transparent blue or blinding white indeterminate states).

### 🎨 UI & Theme Polish
- Corrected selected table row background color and hover states in dark mode themes.
- Improved spacing, modal widths, and responsive layouts across Client Modal, Bulk Add Modal, and Inbound Info Modal.

### 🌐 Internationalization (i18n)
- Synced all 13 supported locale translation files (`ar_EG`, `en_US`, `es_ES`, `fa_IR`, `id_ID`, `ja_JP`, `pt_BR`, `ru_RU`, `tr_TR`, `uk_UA`, `vi_VN`, `zh_CN`, `zh_TW`), resolving missing keys such as `pages.xray.outbound.port`.

### 📦 Refactoring & CI
- Removed legacy `node_clients.html` template and obsolete backward-compatibility routes/aliases in favor of the unified `/panel/clients` architecture.
- Updated Docker CI workflow (`docker-image.yml`) with automated tagging and release pipelines.
- Bumped panel version to `0.8.6`.

---

## [v0.8.5] - 2026-10-01

### 🚀 Features & Enhancements
- **Centralized Client Management (`/panel/clients`)**:
  - Introduced a dedicated Client Management page (`/panel/clients`) consolidating multi-node client administration, search, and traffic analytics into a single responsive interface.
  - Multi-inbound client provisioning: seamlessly link a single client across multiple inbounds and protocols with synchronized usage tracking and automatic deactivation.
  - Automatic legacy migration: built-in automatic migration routine that converts legacy inbound-embedded clients into unified node clients upon accessing the clients page.
  - Client Details modal: rich modal view displaying real-time traffic statistics (up, down, total limit, remaining), expiration countdown, credentials, QR share links, and responsive auto-scaling.
  - Integrated client sorting: added ascending and descending sorting controls directly on the clients page to sort by traffic, expiry, or email/remark.
- **Xray-core v26.9.30 Feature Alignment**:
  - Upgraded core dependency to `xray-core` v26.9.30 (commit `b26a91d`) alongside updated `gRPC` and `wireguard` modules.
  - **MASQUE (RFC 9484 CONNECT-IP)**: Added comprehensive inbound, outbound, and stream transport support (`stream_masque.html`) with automatic password (`pass`) credential normalization.
  - **XDRIVE Transport**: Added support for file-based and cloud-storage-based transport stream settings (`stream_xdrive.html`).
  - **TUN Inbound Enhancements**: Added Windows Filtering Platform leak protection (`autoSystemWfpBlockLeak`) and Linux gateway DNS routing (`autoSystemDnsToGateway`).
  - **Finalmask xDNS**: Added `extraPoll` configuration parameter in stream settings for enhanced polling resilience.
  - **WireGuard Outbound Modernization**: Normalized legacy outbounds and removed obsolete `domainStrategy` from WireGuard outbound configuration.

### 🐛 Bug Fixes & Stability
- **Xray Modal Form Validation**:
  - Resolved `this.check` `ReferenceError` exception in Xray Balancer and Outbound configuration modals.
  - Added safety guard in burst observatory selector against non-array values.
- **Client IP Limit Display**:
  - Fixed fallback logic to properly display "Unlimited" across all languages when client IP limit is unset or zero.
- **Mobile Viewport Optimization**:
  - Optimized mobile layout on clients and inbounds pages with a single-row action bar, streamlined search filters, and refined table column spacing.
- **Development & Asset Paths**:
  - Corrected static filesystem asset paths to `internal/web/` for local hot-reload and debugging mode.
- **UI & Dark Mode Polish**:
  - Removed lingering hardcoded button shadows across login and dynamic theme switcher components.
  - Fixed dark mode dropdown menu titles and search icon styling.
- **PWA & Offline Reliability**:
  - Embedded base64 fallback application icon within `offline.html` and refined relative asset caching rules in `sw.js`.
- **CI / Docker**:
  - Switched container registry authentication in Docker workflow to standard `GITHUB_TOKEN`.

### 🌐 Internationalization (i18n)
- Added full translation coverage across 13 supported locales (`ar_EG`, `en_US`, `es_ES`, `fa_IR`, `id_ID`, `ja_JP`, `pt_BR`, `ru_RU`, `tr_TR`, `uk_UA`, `vi_VN`, `zh_CN`, `zh_TW`) for centralized client management, MASQUE protocol, XDRIVE transport, and TUN leak protection.

### 📦 Dependencies & Maintenance
- Updated `xray-core` (v26.9.30), `grpc`, and `wireguard` dependencies in `go.mod` and `go.sum`.
- Updated release build workflows and bumped panel version to `0.8.5`.

---

## [v0.8.4] - 2026-09-15

### 🚀 Features & Enhancements
- **Progressive Web App (PWA) Support**:
  - Full PWA integration allowing native standalone app installation across mobile (Android, iOS) and desktop (Chrome, Edge, macOS, Windows).
  - Web App Manifest (`manifest.json`) supporting standalone display mode, dynamic theme color (`#2563eb`), dark background (`#0a1222`), and orientation flexibility.
  - Smart Service Worker (`sw.js`) with cache management: strictly network-only for authentication and API endpoints (`/api/*`, `/login`, `/logout`), stale-while-revalidate for static assets, and network-first navigation with custom dark-themed offline fallback (`offline.html`).
  - Generated comprehensive PWA app icon suite derived from `media/tx-ui-dark.png`: standard 192x192 & 512x512 icons, Android maskable icons with safe zone margins, Apple touch icon (180x180), and multi-resolution favicon.
- **Built-in Panel Updater & Version Selector**:
  - Enhanced `UpdatePanel` API and settings modal to fetch, compare, and display all available newer panel releases directly from GitHub.
  - Interactive release version selector modal allowing one-click upgrades to specific panel releases.
  - Optimized release checking routine to prevent background CPU leakage on panel start or restart.
- **Inbound Clients Sorting**:
  - Added ascending and descending sort options for inbounds client list, enabling flexible ordering by traffic, expiry, or email.

### 🐛 Bug Fixes & Stability
- **Node Client Traffic Accounting & Volume Unification**:
  - Unified traffic quota calculation across all linked inbounds: total volume now strictly adheres to the configured client limit instead of summing up separate quotas per inbound.
  - Synchronized upstream and downstream usage across all linked inbounds for Node Clients, ensuring accurate quota enforcement and simultaneous deactivation when the total volume limit is exhausted.
- **Node Client QR Links Modal UI**:
  - Fixed modal card margins, centered layout alignment, and resolved previous right-side alignment caused by `.qr-modal { align-items: flex-end }`.
  - Added responsive modal sizing (`panel-modal-auto panel-modal-qr`) preventing unwanted 100vw stretch on mobile.
  - Styled full-width matching Copy buttons with rounded corners and centered icons.
- **Geo Assets Version Persistence**:
  - Resolved issue where geodata version displayed as "Unknown" following panel updates or reinstalls.
  - Added automatic detection and version preservation across reinstallations.
- **Docker Infrastructure & Buildx**:
  - Fixed Docker container build error by updating base image to `debian:bookworm-slim`.
  - Improved entrypoint script POSIX compatibility for containerized deployments.
- **Xray Telemetry & Metrics UI**:
  - Fixed missing telemetry icon assets and improved traffic metric counters parsing and formatting.

### 🌐 Internationalization (i18n)
- Added `pages.index.latestVersion` translation key across all supported locales (`ar_EG`, `en_US`, `es_ES`, `fa_IR`, `id_ID`, `ja_JP`, `pt_BR`, `ru_RU`, `tr_TR`, `uk_UA`, `vi_VN`, `zh_CN`, `zh_TW`).

### 📦 Dependencies & Maintenance
- Updated project Go dependencies to latest versions in `go.mod` and `go.sum`.
- Updated release action versions and project documentation wallet addresses.

---

## [v0.8.3] - 2026-09-14

### 🚀 Features & Enhancements
- **WireGuard Inbounds**:
  - Standard `wireguard://` URI link generation for subscription feeds, ensuring remark preservation and seamless import in modern clients (Sing-box, v2rayNG, MahsaNG, NekoBox).
  - Added one-click WireGuard Share URL in the inbound details modal.
- **Geo Assets Release Picker**:
  - Interactive version selector modal previewing and selecting from the latest 10 releases of `Loyalsoldier/v2ray-rules-dat` (`geoip.dat` & `geosite.dat`).
- **Xray Metrics & Telemetry**:
  - Added **Clean Inspector** tab with categorized sections (Runtime, Memory, Traffic Counters).
  - Added **Raw Inspector & Watch** mode with live polling and formatted JSON inspection.
  - Modernized search inputs to match panel dark theme aesthetic.
- **UI & UX Polish**:
  - Added numeric inbound ID column to mobile table view and info popover.
  - Enforced non-wrapping horizontal-scroll view (`white-space: pre`) in System Logs and Xray Logs modals.

### 🌐 Internationalization (i18n)
- Added native translations across all 13 supported locales (`ar_EG`, `en_US`, `es_ES`, `fa_IR`, `id_ID`, `ja_JP`, `pt_BR`, `ru_RU`, `tr_TR`, `uk_UA`, `vi_VN`, `zh_CN`, `zh_TW`) for Running state, Xray Logs, Geo asset release selection, DNS, Tunnel, and Fake DNS.
- Added automated `TestI18nTranslations` unit test ensuring complete translation coverage.

### 🐛 Bug Fixes
- **Duplicate Protocol**: Fixed duplicate `wireguard` entry in Add/Edit Inbound protocol dropdown.
- **Metrics Crash**: Resolved client-side crash when Xray traffic stats are empty or uninitialized.
- **Goroutines Zero Value**: Fixed goroutines count always reporting zero by parsing `pprof` goroutine header.

---

## [v0.8.2] - 2026-09-10

### 🚀 Features & Xray-core Integration
- **Xray-core v26.9.30 Upgrade**: Updated `xray-core` dependency to latest `v26.9.30` release tag across `go.mod`, `DockerInit.sh`, and GitHub Actions release workflow (`release.yml`).
- **Xray-core v26.3.27 - v26.9.30 Feature Alignment**:
  - **Finalmask Obfuscation Engine**: Full panel support for Finalmask TCP & UDP masks including `udpHop` (`ports`, `interval`), `Sudoku` (`ascii`, `paddingMin/Max`), `fragment` (`length`, `interval`), `noise`, `header-custom`, and `salamander` in both inbound and outbound form models.
  - **mKCP TTI Extension**: Expanded mKCP Transmission Time Interval (TTI) max range from 100 ms up to 5000 ms for XDNS and high-latency connections.
  - **REALITY Security Hints**: Added real-time security warning alert on REALITY configuration forms for non-443 target ports or Apple/iCloud SNI domains.
- **VLESS Post-Quantum Encryption (VLESS ENC)**: Refined `GetNewVlessEnc()` in `server.go` to support `ML-KEM-768` (Post-Quantum) and `X25519` keypair generation, added selection UI in `vless.html`, and updated subscription URL generation in `inbound.js`.
- **Routing Rules Enhancement**: Added `localIP` and `localPort` inputs to `xray_rule_modal.html` alongside `vlessRoute` and `sourceIP`.
- **Docker Infrastructure Modernization**: Upgraded Docker base image to Debian Bookworm (`debian:bookworm-slim`), migrating package management from `apk` to `apt-get` for improved stability and glibc binary compatibility.

### 🌐 Internationalization (i18n)
- **100% Translation Coverage**: Audited 572 template i18n keys and added missing translation strings across all 13 supported locales (`ar_EG`, `en_US`, `es_ES`, `fa_IR`, `id_ID`, `ja_JP`, `pt_BR`, `ru_RU`, `tr_TR`, `uk_UA`, `vi_VN`, `zh_CN`, `zh_TW`).

### 🐛 Bug Fixes & Improvements
- **VLESS Link Generation Fix**: Resolved `ReferenceError: settings is not defined` bug in `genVLESSLink()` in `inbound.js`.
- **Xray Release Fetching**: Fixed `GetXrayVersions()` in `server.go` by sending `User-Agent: tx-ui/1.0` header and using full stream reader to prevent truncated JSON response syntax errors from GitHub API.

---

## [v0.8.1] - 2026-09-04

### 🚀 Features
- **Internationalization (i18n)**: Added full i18n translation support across 15 languages for GitHub Sub HTML Template Manager (`1abed0bf`) and Live Xray Metrics Telemetry Dashboard (`0901227f`).

### 🐛 Bug Fixes
- **Goroutine & Telemetry Metrics Parsing**: Fixed zero goroutines thread count and memory stats parsing in `extractMetricsSummary()`; added HTTP status check and fallback from `/debug/vars` to `/metrics`. (`d4814fcc`)
- **V-002 Security Vulnerability**: Resolved V-002 security vulnerability issue. (`8e5fcb87`)
- **Windows CGO Build Pipeline**: Set `CGO_ENABLED=0` for Windows release binaries in GitHub CI workflow to resolve `windows-386` compilation failures. (`1832b4b2`)

### 🎨 Styling & Theme Enhancements
- **Dynamic Theme Accent Synchronization**: Synchronized system progress bars, usage meters, and back-to-top floating buttons with the active panel theme color. (`3afdaaa0`)

### 📦 Dependencies & Maintenance
- **Dependency Upgrades**: Upgraded Go module dependencies in `go.mod` (`gopsutil/v4`, `fasthttp`, `gorm`, `grpc`, `golang.org/x/crypto`, etc.) while preserving pinned `gvisor` version. (`41a4a260`)
- **Workspace Cleaning**: Ignored local `sub/` directory in `.gitignore` and removed obsolete asset references. (`58249aa2`, `f1424aff`)

---

## [v0.8.0] - 2026-09-04

### 🚀 Features
- **Multi-User WireGuard Support**: Added complete multi-user WireGuard protocol integration with client management, auto-fill address capabilities, subscription links, and individual client traffic stats. (`a7d72c2f`)
- **Subscription HTML Template Manager**: Integrated GitHub Sub HTML template manager with live sync from `TX-ThemeHub`, automatic service restart, and live theme switcher. (`5a462617`)
- **Xray Metrics & Telemetry Dashboard**: Added Xray metrics background collection service, live telemetry modal dashboard, and panel CSS responsive styling. (`d6552eba`)
- **Dynamic Panel Theme Color**: Introduced panel theme color selection with custom tag, tab, and ink-bar theme styling across 15 translations. (`cc4e1540`)
- **Self-Signed Cert Generator & Telegram Topics**: Added built-in self-signed SSL/TLS certificate generator, Telegram topic ID support, and notify-only mode. (`f79cf3e0`)
- **Expanded OS & Architecture Support**: Added support for FreeBSD and OpenBSD operating systems, plus MIPS, RISC-V, PPC, and LoongArch CPU architectures. (`5b1c3e56`)

### 🐛 Bug Fixes
- **Windows Compatibility**: Replaced POSIX `SIGHUP` signal handling with portable Go channel restart logic to enable seamless panel restarts on Windows OS. (`fe513e8b`)
- **WireGuard Interface Normalization**: Normalized WireGuard server interface address as a slice to prevent Xray-core crashes when adding clients. (`f268d868`)
- **Database & Client Sync**: Set `clients` key as single source of truth in DB settings with peer fallback mechanisms during client synchronization. (`d3e68381`)
- **Xray Engine & Parsing**: Added missing ciphers, network sniffing options, and safe stream parsing for Xray-core compatibility. (`97a53a1f`)
- **Sidebar & Navigation Fixes**: Eliminated layout shifts and flickering on page navigation; preserved sider collapsed state across sessions. (`62a40a3d`, `20246bdf`)
- **Login Theme & Mobile Graphics**: Persisted login theme color across panel navigation and fixed mobile login wave graphics. (`5fce706c`)
- **UI Glitches & QR Peer Fallback**: Fixed protocol case alias handling, QR code peer fallback, ant-collapse border-radius, and modal tab ink-bar styling. (`52685ebb`, `f35ee575`)

### 🎨 Styling & UX
- **Page Entrance Animations**: Upgraded page load entrance animation with smooth fade-up & scale using `cubic-bezier` easing curves. (`68be2042`)

### 👷 CI & Build Pipelines
- **Cross-Platform Release Workflow**: Updated `.github/workflows/release.yml` to build binaries for Windows (`amd64`, `386`, `arm64`) and macOS (`amd64`, `arm64`) alongside Linux releases. (`ab3c32a6`)

### 📚 Documentation
- **Multi-Language README Updates**: Updated documentation across all language files (`README.md`, `README.fa_IR.md`, `README.zh_CN.md`, `README.ru_RU.md`, `README.es_ES.md`, `README.ar_EG.md`) reflecting expanded platform and architecture support. (`d17ad6f2`)

---
