const Protocols = {
    Freedom: "freedom",
    Blackhole: "blackhole",
    DNS: "dns",
    VMess: "vmess",
    VLESS: "vless",
    Trojan: "trojan",
    Shadowsocks: "shadowsocks",
    Socks: "socks",
    HTTP: "http",
    Wireguard: "wireguard",
    Hysteria: "hysteria",
    Masque: "masque",
    Loopback: "loopback",
};

// Define alias properties non-enumerable so dropdowns do not display duplicate protocol entries
[
    ["VMESS", "vmess"],
    ["TROJAN", "trojan"],
    ["SHADOWSOCKS", "shadowsocks"],
    ["WIREGUARD", "wireguard"],
    ["HYSTERIA", "hysteria"],
    ["MASQUE", "masque"]
].forEach(([key, val]) => {
    Object.defineProperty(Protocols, key, {
        value: val,
        enumerable: false,
        writable: true,
        configurable: true
    });
});

const SSMethods = {
    AES_256_GCM: 'aes-256-gcm',
    AES_128_GCM: 'aes-128-gcm',
    CHACHA20_IETF_POLY1305: 'chacha20-ietf-poly1305',
    XCHACHA20_IETF_POLY1305: 'xchacha20-ietf-poly1305',
    BLAKE3_AES_128_GCM: '2022-blake3-aes-128-gcm',
    BLAKE3_AES_256_GCM: '2022-blake3-aes-256-gcm',
    BLAKE3_CHACHA20_POLY1305: '2022-blake3-chacha20-poly1305',
};

const TLS_CIPHER_OPTION = {
    ECDHE_ECDSA_AES_128_GCM: "TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256",
    ECDHE_ECDSA_AES_256_GCM: "TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384",
    ECDHE_RSA_AES_128_GCM: "TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256",
    ECDHE_RSA_AES_256_GCM: "TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384",
    ECDHE_ECDSA_CHACHA20_POLY1305: "TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256",
    ECDHE_RSA_CHACHA20_POLY1305: "TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256",
    ECDHE_ECDSA_AES_128_CBC: "TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA",
    ECDHE_ECDSA_AES_256_CBC: "TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA",
    ECDHE_RSA_AES_128_CBC: "TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA",
    ECDHE_RSA_AES_256_CBC: "TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA",
    ECDHE_ECDSA_AES_128_CBC_SHA256: "TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA256",
    ECDHE_RSA_AES_128_CBC_SHA256: "TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256",
    RSA_AES_128_GCM: "TLS_RSA_WITH_AES_128_GCM_SHA256",
    RSA_AES_256_GCM: "TLS_RSA_WITH_AES_256_GCM_SHA384",
    RSA_AES_128_CBC: "TLS_RSA_WITH_AES_128_CBC_SHA",
    RSA_AES_256_CBC: "TLS_RSA_WITH_AES_256_CBC_SHA",
    RSA_AES_128_CBC_SHA256: "TLS_RSA_WITH_AES_128_CBC_SHA256",
    ECDHE_RSA_3DES_EDE_CBC: "TLS_ECDHE_RSA_WITH_3DES_EDE_CBC_SHA",
    RSA_3DES_EDE_CBC: "TLS_RSA_WITH_3DES_EDE_CBC_SHA",
};

const TLS_FLOW_CONTROL = {
    VISION: "xtls-rprx-vision",
    VISION_UDP443: "xtls-rprx-vision-udp443",
};

const UTLS_FINGERPRINT = {
    UTLS_CHROME: "chrome",
    UTLS_FIREFOX: "firefox",
    UTLS_SAFARI: "safari",
    UTLS_IOS: "ios",
    UTLS_android: "android",
    UTLS_EDGE: "edge",
    UTLS_360: "360",
    UTLS_QQ: "qq",
    UTLS_RANDOM: "random",
    UTLS_RANDOMIZED: "randomized",
    UTLS_RANDOMIZEDNOALPN: "randomizednoalpn",
    UTLS_RONDOMIZEDNOALPN: "randomizednoalpn",
    UTLS_UNSAFE: "unsafe",
    UTLS_HELLOCHROME_155: "hellochrome_155",
    UTLS_HELLOCHROME_133: "hellochrome_133",
    UTLS_HELLOCHROME_131: "hellochrome_131",
    UTLS_HELLOCHROME_120: "hellochrome_120",
    UTLS_HELLOFIREFOX_148: "hellofirefox_148",
    UTLS_HELLOFIREFOX_120: "hellofirefox_120",
    UTLS_HELLOSAFARI_26_3: "hellosafari_26_3",
    UTLS_HELLOIOS_14: "helloios_14",
    UTLS_HELLOEDGE_106: "helloedge_106",
    UTLS_HELLO360_11_0: "hello360_11_0",
    UTLS_HELLOQQ_11_1: "helloqq_11_1",
};

const ALPN_OPTION = {
    H3: "h3",
    H2: "h2",
    HTTP1: "http/1.1",
    FROM_MITM: "fromMitm",
};

const SNIFFING_OPTION = {
    HTTP: "http",
    TLS: "tls",
    QUIC: "quic",
    FAKEDNS: "fakedns",
    FAKEDNS_OTHER: "fakedns+other",
    FAKEDNS_OTHERS: "fakedns+others",
    RDNS: "rdns"
};

const OutboundDomainStrategies = [
    "AsIs",
    "UseIP",
    "UseIPv4",
    "UseIPv6",
    "UseIPv6v4",
    "UseIPv4v6",
    "ForceIP",
    "ForceIPv6v4",
    "ForceIPv6",
    "ForceIPv4v6",
    "ForceIPv4"
];

const WireguardDomainStrategy = [
    "ForceIP",
    "ForceIPv4",
    "ForceIPv4v6",
    "ForceIPv6",
    "ForceIPv6v4"
];

const USERS_SECURITY = {
    AES_128_GCM: "aes-128-gcm",
    CHACHA20_POLY1305: "chacha20-poly1305",
    AUTO: "auto",
};

const MODE_OPTION = {
    AUTO: "auto",
    PACKET_UP: "packet-up",
    STREAM_UP: "stream-up",
    STREAM_ONE: "stream-one",
};

const ADDRESS_PORT_STRATEGY = {
    NONE: "none",
    SRV_PORT_ONLY: "srvportonly",
    SRV_ADDRESS_ONLY: "srvaddressonly",
    SRV_PORT_AND_ADDRESS: "srvportandaddress",
    TXT_PORT_ONLY: "txtportonly",
    TXT_ADDRESS_ONLY: "txtaddressonly",
    TXT_PORT_AND_ADDRESS: "txtportandaddress",
};

Object.freeze(Protocols);
Object.freeze(SSMethods);
Object.freeze(TLS_CIPHER_OPTION);
Object.freeze(TLS_FLOW_CONTROL);
Object.freeze(UTLS_FINGERPRINT);
Object.freeze(ALPN_OPTION);
Object.freeze(OutboundDomainStrategies);
Object.freeze(WireguardDomainStrategy);
Object.freeze(USERS_SECURITY);
Object.freeze(MODE_OPTION);
Object.freeze(ADDRESS_PORT_STRATEGY);
Object.freeze(SNIFFING_OPTION);


class CommonClass {

    static toJsonArray(arr) {
        return arr.map(obj => obj.toJson());
    }

    static fromJson() {
        return new CommonClass();
    }

    static toHeaders(v2Headers) {
        let newHeaders = [];
        if (v2Headers) {
            Object.keys(v2Headers).forEach(key => {
                let values = v2Headers[key];
                if (typeof (values) === 'string') {
                    newHeaders.push({name: key, value: values});
                } else {
                    for (let i = 0; i < values.length; ++i) {
                        newHeaders.push({name: key, value: values[i]});
                    }
                }
            });
        }
        return newHeaders;
    }

    static toV2Headers(headers, arr = true) {
        let v2Headers = {};
        if (headers) {
            for (let i = 0; i < headers.length; ++i) {
                let name = headers[i].name;
                let value = headers[i].value;
                if (ObjectUtil.isEmpty(name) || ObjectUtil.isEmpty(value)) {
                    continue;
                }
                if (!(name in v2Headers)) {
                    v2Headers[name] = arr ? [value] : value;
                } else {
                    if (arr) {
                        v2Headers[name].push(value);
                    } else {
                        v2Headers[name] = value;
                    }
                }
            }
        }
        return v2Headers;
    }

    toJson() {
        return this;
    }

    toString(format = true) {
        return format ? JSON.stringify(this.toJson(), null, 2) : JSON.stringify(this.toJson());
    }
}

class ReverseSniffing extends CommonClass {
    constructor(
        enabled = false,
        destOverride = ['http', 'tls', 'quic', 'fakedns'],
        metadataOnly = false,
        routeOnly = false,
        ipsExcluded = [],
        domainsExcluded = [],
    ) {
        super();
        this.enabled = enabled;
        this.destOverride = Array.isArray(destOverride) && destOverride.length > 0 ? destOverride : ['http', 'tls', 'quic', 'fakedns'];
        this.metadataOnly = metadataOnly;
        this.routeOnly = routeOnly;
        this.ipsExcluded = Array.isArray(ipsExcluded) ? ipsExcluded : [];
        this.domainsExcluded = Array.isArray(domainsExcluded) ? domainsExcluded : [];
    }

    static fromJson(json = {}) {
        if (!json || Object.keys(json).length === 0) {
            return new ReverseSniffing();
        }
        return new ReverseSniffing(
            !!json.enabled,
            json.destOverride,
            json.metadataOnly,
            json.routeOnly,
            json.ipsExcluded || [],
            json.domainsExcluded || [],
        );
    }

    toJson() {
        return {
            enabled: this.enabled,
            destOverride: this.destOverride,
            metadataOnly: this.metadataOnly,
            routeOnly: this.routeOnly,
            ipsExcluded: this.ipsExcluded.length > 0 ? this.ipsExcluded : undefined,
            domainsExcluded: this.domainsExcluded.length > 0 ? this.domainsExcluded : undefined,
        };
    }
}

class TcpStreamSettings extends CommonClass {
    constructor(type = 'none', host, path) {
        super();
        this.type = type;
        this.host = host;
        this.path = path;
    }

    static fromJson(json = {}) {
        let header = json.header;
        if (!header) return new TcpStreamSettings();
        if (header.type == 'http' && header.request) {
            return new TcpStreamSettings(
                header.type,
                header.request.headers.Host.join(','),
                header.request.path.join(','),
            );
        }
        return new TcpStreamSettings(header.type, '', '');
    }

    toJson() {
        return {
            header: {
                type: this.type,
                request: this.type === 'http' ? {
                    headers: {
                        Host: ObjectUtil.isEmpty(this.host) ? [] : this.host.split(',')
                    },
                    path: ObjectUtil.isEmpty(this.path) ? ["/"] : this.path.split(',')
                } : undefined,
            }
        };
    }
}

class KcpStreamSettings extends CommonClass {
    constructor(
        mtu = 1420,
        tti = 20,
        uplinkCapacity = 5,
        downlinkCapacity = 20,
        congestion = false,
        readBufferSize = 1,
        writeBufferSize = 1,
    ) {
        super();
        this.mtu = mtu;
        this.tti = tti;
        this.upCap = uplinkCapacity;
        this.downCap = downlinkCapacity;
        this.congestion = congestion;
        this.readBuffer = readBufferSize;
        this.writeBuffer = writeBufferSize;
    }

    static fromJson(json = {}) {
        return new KcpStreamSettings(
            json.mtu,
            json.tti,
            json.uplinkCapacity,
            json.downlinkCapacity,
            json.congestion,
            json.readBufferSize,
            json.writeBufferSize,
            ObjectUtil.isEmpty(json.header) ? 'none' : json.header.type,
            json.seed,
        );
    }

    toJson() {
        return {
            mtu: this.mtu,
            tti: this.tti,
            uplinkCapacity: this.upCap,
            downlinkCapacity: this.downCap,
            congestion: this.congestion,
            readBufferSize: this.readBuffer,
            writeBufferSize: this.writeBuffer,
        };
    }
}

class WsStreamSettings extends CommonClass {
    constructor(
        path = '/',
        host = '',
        heartbeatPeriod = 0,
        headers = [],
    ) {
        super();
        this.path = path;
        this.host = host;
        this.heartbeatPeriod = heartbeatPeriod;
        this.headers = headers;
    }

    static fromJson(json = {}) {
        return new WsStreamSettings(
            json.path,
            json.host,
            json.heartbeatPeriod,
            CommonClass.toHeaders(json.headers),
        );
    }

    addHeader(name = '', value = '') { this.headers.push({ name, value }); }
    removeHeader(index) { this.headers.splice(index, 1); }

    toJson() {
        return {
            path: this.path,
            host: this.host,
            heartbeatPeriod: this.heartbeatPeriod,
            headers: CommonClass.toV2Headers(this.headers, false),
        };
    }
}

class GrpcStreamSettings extends CommonClass {
    constructor(
        serviceName = "",
        authority = "",
        multiMode = false,
        userAgent = '',
        idleTimeout = 0,
        healthCheckTimeout = 0,
        permitWithoutStream = false,
        initialWindowsSize = 0,
    ) {
        super();
        this.serviceName = serviceName;
        this.authority = authority;
        this.multiMode = multiMode;
        this.userAgent = userAgent;
        this.idleTimeout = idleTimeout;
        this.healthCheckTimeout = healthCheckTimeout;
        this.permitWithoutStream = permitWithoutStream;
        this.initialWindowsSize = initialWindowsSize;
    }

    static fromJson(json = {}) {
        return new GrpcStreamSettings(json.serviceName, json.authority, json.multiMode,
            json.user_agent, json.idle_timeout, json.health_check_timeout,
            json.permit_without_stream, json.initial_windows_size);
    }

    toJson() {
        const obj = {
            serviceName: this.serviceName,
            multiMode: this.multiMode,
            user_agent: this.userAgent || undefined,
            idle_timeout: this.idleTimeout || undefined,
            health_check_timeout: this.healthCheckTimeout || undefined,
            permit_without_stream: this.permitWithoutStream || undefined,
            initial_windows_size: this.initialWindowsSize || undefined,
        };
        if (this.authority && this.authority.length > 0) {
            obj.authority = this.authority;
        }
        return obj;
    }
}

class HttpUpgradeStreamSettings extends CommonClass {
    constructor(path = '/', host = '', headers = []) {
        super();
        this.path = path;
        this.host = host;
        this.headers = headers;
    }

    static fromJson(json = {}) {
        return new HttpUpgradeStreamSettings(
            json.path,
            json.host,
            CommonClass.toHeaders(json.headers),
        );
    }

    addHeader(name = '', value = '') { this.headers.push({ name, value }); }
    removeHeader(index) { this.headers.splice(index, 1); }

    toJson() {
        return {
            path: this.path,
            host: this.host,
            headers: CommonClass.toV2Headers(this.headers, false),
        };
    }
}

class xHTTPStreamSettings extends CommonClass {
    constructor(
        path = '/',
        host = '',
        mode = '',
        noGRPCHeader = false,
        scMinPostsIntervalMs = "30",
        xmux = {
            maxConcurrency: 0,
            maxConnections: 3,
            cMaxReuseTimes: 0,
            hMaxRequestTimes: "600-900",
            hMaxReusableSecs: "1800-3000",
            hKeepAlivePeriod: 0,
        },
        downloadSettings = undefined,
        sessionIDPlacement = '',
        sessionIDKey = '',
        sessionIDTable = '',
        sessionIDLength = '',
        xPaddingPlacement = '',
    ) {
        super();
        this.path = path;
        this.host = host;
        this.mode = mode;
        this.noGRPCHeader = noGRPCHeader;
        this.scMinPostsIntervalMs = scMinPostsIntervalMs;
        this.xmux = xmux;
        this.downloadSettings = downloadSettings;
        this.sessionIDPlacement = sessionIDPlacement;
        this.sessionIDKey = sessionIDKey;
        this.sessionIDTable = sessionIDTable;
        this.sessionIDLength = sessionIDLength === undefined || sessionIDLength === null ? '' : String(sessionIDLength);
        this.xPaddingPlacement = xPaddingPlacement;
    }

    static normalizeSessionIDLength(value) {
        const text = String(value ?? '').trim();
        if (text === '') return undefined;
        return /^\d+$/.test(text) ? Number(text) : text;
    }

    static fromJson(json = {}) {
        return new xHTTPStreamSettings(
            json.path,
            json.host,
            json.mode,
            json.noGRPCHeader,
            json.scMinPostsIntervalMs,
            json.xmux,
            json.downloadSettings,
            json.sessionIDPlacement,
            json.sessionIDKey,
            json.sessionIDTable,
            json.sessionIDLength,
            json.xPaddingPlacement,
        );
    }

    toJson() {
        return {
            path: this.path,
            host: this.host,
            mode: this.mode,
            noGRPCHeader: this.noGRPCHeader,
            scMinPostsIntervalMs: this.scMinPostsIntervalMs,
            xmux: {
                maxConcurrency: this.xmux.maxConcurrency,
                maxConnections: this.xmux.maxConnections,
                cMaxReuseTimes: this.xmux.cMaxReuseTimes,
                hMaxRequestTimes: this.xmux.hMaxRequestTimes,
                hMaxReusableSecs: this.xmux.hMaxReusableSecs,
                hKeepAlivePeriod: this.xmux.hKeepAlivePeriod,
            },
            downloadSettings: this.downloadSettings ? this.downloadSettings : undefined,
            sessionIDPlacement: this.sessionIDPlacement || undefined,
            sessionIDKey: this.sessionIDKey || undefined,
            sessionIDTable: this.sessionIDTable || undefined,
            sessionIDLength: xHTTPStreamSettings.normalizeSessionIDLength(this.sessionIDLength),
            xPaddingPlacement: this.xPaddingPlacement || undefined,
        };
    }
}

class TlsStreamSettings extends CommonClass {
    constructor(
        serverName = '',
        alpn = [],
        fingerprint = '',
        echConfigList = '',
        verifyPeerCertByName = '',
        pinnedPeerCertSha256 = '',
        useSystemCA = false,
    ) {
        super();
        this.serverName = serverName;
        this.alpn = alpn;
        this.fingerprint = fingerprint;
        this.echConfigList = echConfigList;
        this.verifyPeerCertByName = verifyPeerCertByName;
        this.pinnedPeerCertSha256 = pinnedPeerCertSha256;
        this.useSystemCA = useSystemCA;
    }

    static fromJson(json = {}) {
        let verifyPeerCertByName = json.verifyPeerCertByName || '';
        if (!verifyPeerCertByName && Array.isArray(json.verifyPeerCertInNames)) {
            verifyPeerCertByName = json.verifyPeerCertInNames.join(',');
        }
        return new TlsStreamSettings(
            json.serverName,
            json.alpn,
            json.fingerprint,
            json.echConfigList,
            verifyPeerCertByName,
            json.pinnedPeerCertSha256,
            json.useSystemCA ?? false,
        );
    }

    static fromLinkParams(params, defaultAlpn = [], ...extraPinKeys) {
        const alpnParam = params.get('alpn');
        const alpn = alpnParam
            ? alpnParam.split(',').map(v => v.trim()).filter(Boolean)
            : [...defaultAlpn];
        let pinnedPeerCertSha256 = (params.get('pcs') ?? '').trim();
        for (const key of extraPinKeys) {
            if (pinnedPeerCertSha256) break;
            pinnedPeerCertSha256 = (params.get(key) ?? '').trim();
        }
        return new TlsStreamSettings(
            (params.get('sni') ?? '').trim(),
            alpn,
            (params.get('fp') ?? '').trim(),
            (params.get('ech') ?? '').trim(),
            (params.get('vcn') ?? '').trim(),
            pinnedPeerCertSha256,
        );
    }

    toJson() {
        return {
            serverName: this.serverName,
            alpn: this.alpn,
            fingerprint: this.fingerprint,
            echConfigList: this.echConfigList,
            verifyPeerCertByName: this.verifyPeerCertByName,
            pinnedPeerCertSha256: this.pinnedPeerCertSha256,
            useSystemCA: this.useSystemCA ? true : undefined,
        };
    }
}

class RealityStreamSettings extends CommonClass {
    constructor(
        publicKey = '',
        fingerprint = '',
        serverName = '',
        shortId = '',
        spiderX = '',
        mldsa65Verify = ''
    ) {
        super();
        this.publicKey = publicKey;
        this.fingerprint = fingerprint;
        this.serverName = serverName;
        this.shortId = shortId
        this.spiderX = spiderX;
        this.mldsa65Verify = mldsa65Verify;
    }

    static fromJson(json = {}) {
        return new RealityStreamSettings(
            json.publicKey,
            json.fingerprint,
            json.serverName,
            json.shortId,
            json.spiderX,
            json.mldsa65Verify
        );
    }

    toJson() {
        return {
            publicKey: this.publicKey,
            fingerprint: this.fingerprint,
            serverName: this.serverName,
            shortId: this.shortId,
            spiderX: this.spiderX,
            mldsa65Verify: this.mldsa65Verify
        };
    }
};

class HysteriaStreamSettings extends CommonClass {
    constructor(
        version = 2,
        auth = '',
        congestion = '',
        up = '0',
        down = '0',
        udphopPort = '',
        udphopIntervalMin = 30,
        udphopIntervalMax = 30,
        initStreamReceiveWindow = 8388608,
        maxStreamReceiveWindow = 8388608,
        initConnectionReceiveWindow = 20971520,
        maxConnectionReceiveWindow = 20971520,
        maxIdleTimeout = 30,
        keepAlivePeriod = 0,
        disablePathMTUDiscovery = false
    ) {
        super();
        this.version = version;
        this.auth = auth;
        this.congestion = congestion;
        this.up = up;
        this.down = down;
        this.udphopPort = udphopPort;
        this.udphopIntervalMin = udphopIntervalMin;
        this.udphopIntervalMax = udphopIntervalMax;
        this.initStreamReceiveWindow = initStreamReceiveWindow;
        this.maxStreamReceiveWindow = maxStreamReceiveWindow;
        this.initConnectionReceiveWindow = initConnectionReceiveWindow;
        this.maxConnectionReceiveWindow = maxConnectionReceiveWindow;
        this.maxIdleTimeout = maxIdleTimeout;
        this.keepAlivePeriod = keepAlivePeriod;
        this.disablePathMTUDiscovery = disablePathMTUDiscovery;
    }

    static fromJson(json = {}) {
        let udphopPort = '';
        let udphopIntervalMin = 30;
        let udphopIntervalMax = 30;
        if (json.udphop) {
            udphopPort = json.udphop.port || '';
            // Backward compatibility: if old 'interval' exists, use it for both min/max
            if (json.udphop.interval !== undefined) {
                udphopIntervalMin = json.udphop.interval;
                udphopIntervalMax = json.udphop.interval;
            } else {
                udphopIntervalMin = json.udphop.intervalMin || 30;
                udphopIntervalMax = json.udphop.intervalMax || 30;
            }
        }
        return new HysteriaStreamSettings(
            json.version,
            json.auth,
            json.congestion,
            json.up,
            json.down,
            udphopPort,
            udphopIntervalMin,
            udphopIntervalMax,
            json.initStreamReceiveWindow,
            json.maxStreamReceiveWindow,
            json.initConnectionReceiveWindow,
            json.maxConnectionReceiveWindow,
            json.maxIdleTimeout,
            json.keepAlivePeriod,
            json.disablePathMTUDiscovery
        );
    }

    toJson() {
        const result = {
            version: this.version,
            auth: this.auth,
            congestion: this.congestion,
            up: this.up,
            down: this.down,
            initStreamReceiveWindow: this.initStreamReceiveWindow,
            maxStreamReceiveWindow: this.maxStreamReceiveWindow,
            initConnectionReceiveWindow: this.initConnectionReceiveWindow,
            maxConnectionReceiveWindow: this.maxConnectionReceiveWindow,
            maxIdleTimeout: this.maxIdleTimeout,
            keepAlivePeriod: this.keepAlivePeriod,
            disablePathMTUDiscovery: this.disablePathMTUDiscovery
        };
        if (this.udphopPort) {
            result.udphop = {
                port: this.udphopPort,
                intervalMin: this.udphopIntervalMin,
                intervalMax: this.udphopIntervalMax
            };
        }
        return result;
    }
};

class MasqueWarpSettings extends CommonClass {
    constructor(privateKey = '', publicKey = '', address = []) {
        super();
        this.privateKey = privateKey;
        this.publicKey = publicKey;
        this.address = Array.isArray(address) ? address : (address ? [address] : []);
    }

    static fromJson(json = {}) {
        return new MasqueWarpSettings(
            json.privateKey ?? '',
            json.publicKey ?? '',
            json.address ?? [],
        );
    }

    toJson() {
        return {
            privateKey: this.privateKey || undefined,
            publicKey: this.publicKey || undefined,
            address: this.address && this.address.length > 0 ? this.address : undefined,
        };
    }
}

class MasqueStreamSettings extends CommonClass {
    constructor(
        host = '',
        path = '/.well-known/masque/ip/*/*/',
        user = '',
        pass = '',
        headers = [],
        warp = null,
    ) {
        super();
        this.host = host;
        this.path = path;
        this.user = user;
        this.pass = pass;
        this.headers = headers;
        this.warp = warp ? MasqueWarpSettings.fromJson(warp) : new MasqueWarpSettings();
    }

    static fromJson(json = {}) {
        return new MasqueStreamSettings(
            json.host ?? '',
            json.path ?? '/.well-known/masque/ip/*/*/',
            json.user ?? '',
            json.pass ?? '',
            CommonClass.toHeaders(json.headers),
            json.warp,
        );
    }

    addHeader(name, value) {
        this.headers.push({name: name, value: value});
    }

    removeHeader(index) {
        this.headers.splice(index, 1);
    }

    toJson() {
        const hasWarp = this.warp && (this.warp.privateKey || this.warp.publicKey || (this.warp.address && this.warp.address.length > 0));
        return {
            host: this.host ? this.host : undefined,
            path: this.path ? this.path : undefined,
            user: this.user ? this.user : undefined,
            pass: this.pass ? this.pass : undefined,
            headers: CommonClass.toV2Headers(this.headers, false),
            warp: hasWarp ? this.warp.toJson() : undefined,
        };
    }
}

class XDriveStreamSettings extends CommonClass {
    constructor(
        endpoint = '',
        service = 'local',
        secrets = '',
        segmentBytes = 1048576,
        flushIntervalMs = 500,
        pollIntervalMs = 500,
        maxPollIntervalMs = 5000,
        sessionTtlSeconds = 60,
        concurrency = 4,
        eagerWindowMs = 0,
        holeTimeoutMs = 0,
        template = '',
        s3Region = '',
        s3Prefix = '',
        dbPrefix = '',
        dbAutoCreateTable = true,
        dbDeleteBatchSize = 8,
        dbPrefetchCount = 8,
        dbPrefetchBytes = 4194304,
        dbDisablePrefetch = false,
        dbMaxOpenConns = 8,
        dbMaxIdleConns = 4,
        frontAddress = '',
        frontPort = 0,
        xmux = undefined,
    ) {
        super();
        this.endpoint = endpoint;
        this.service = service;
        this.secrets = secrets;
        this.segmentBytes = segmentBytes;
        this.flushIntervalMs = flushIntervalMs;
        this.pollIntervalMs = pollIntervalMs;
        this.maxPollIntervalMs = maxPollIntervalMs;
        this.sessionTtlSeconds = sessionTtlSeconds;
        this.concurrency = concurrency;
        this.eagerWindowMs = eagerWindowMs;
        this.holeTimeoutMs = holeTimeoutMs;
        this.template = template;
        this.s3Region = s3Region;
        this.s3Prefix = s3Prefix;
        this.dbPrefix = dbPrefix;
        this.dbAutoCreateTable = dbAutoCreateTable;
        this.dbDeleteBatchSize = dbDeleteBatchSize;
        this.dbPrefetchCount = dbPrefetchCount;
        this.dbPrefetchBytes = dbPrefetchBytes;
        this.dbDisablePrefetch = dbDisablePrefetch;
        this.dbMaxOpenConns = dbMaxOpenConns;
        this.dbMaxIdleConns = dbMaxIdleConns;
        this.frontAddress = frontAddress;
        this.frontPort = frontPort;
        this.xmux = xmux;
    }

    static _normalizeLegacyS3(json = {}) {
        let service = json.service ?? 'local';
        if (service === 'Google Drive') service = 'google-drive';
        let endpoint = json.endpoint ?? json.remoteFolder ?? '';
        let s3Prefix = json.s3?.prefix ?? '';
        if (service === 's3') {
            if (!json.endpoint && json.s3?.endpoint) {
                try {
                    const u = new URL(json.s3.endpoint.trim());
                    const bucket = (json.s3.bucket || '').trim().replace(/^\/+|\/+$/g, '');
                    const pathStyle = json.s3.pathStyle ?? true;
                    if (bucket) {
                        if (pathStyle) {
                            u.pathname = u.pathname.replace(/\/+$/, '') + '/' + bucket;
                        } else if (!u.hostname.toLowerCase().startsWith(bucket.toLowerCase() + '.')) {
                            u.host = bucket + '.' + u.host;
                        }
                    }
                    endpoint = u.toString().replace(/\/+$/, '');
                } catch (_) {
                    endpoint = json.s3.endpoint.trim();
                }
            }
            if (!s3Prefix && json.remoteFolder) {
                s3Prefix = json.remoteFolder.trim().replace(/^\/+|\/+$/g, '');
                if (endpoint === json.remoteFolder) endpoint = '';
            }
        }
        return { service, endpoint, s3Prefix };
    }

    static fromJson(json = {}) {
        let secrets = '';
        if (Array.isArray(json.secrets)) {
            secrets = json.secrets.join('\n');
        } else if (typeof json.secrets === 'string') {
            secrets = json.secrets;
        }
        let template = '';
        if (json.template) {
            template = typeof json.template === 'string' ? json.template : JSON.stringify(json.template, null, 2);
        }
        const { service, endpoint, s3Prefix } = XDriveStreamSettings._normalizeLegacyS3(json);
        const db = json.db || {};
        return new XDriveStreamSettings(
            endpoint,
            service,
            secrets,
            json.segmentBytes ?? 1048576,
            json.flushIntervalMs ?? 500,
            json.pollIntervalMs ?? 500,
            json.maxPollIntervalMs ?? 5000,
            json.sessionTtlSeconds ?? 60,
            json.concurrency ?? 4,
            json.eagerWindowMs ?? 0,
            json.holeTimeoutMs ?? 0,
            template,
            json.s3?.region ?? '',
            s3Prefix,
            db.prefix ?? '',
            db.autoCreateTable ?? true,
            db.deleteBatchSize ?? 8,
            db.prefetchCount ?? 8,
            db.prefetchBytes ?? 4194304,
            db.disablePrefetch ?? false,
            db.maxOpenConns ?? 8,
            db.maxIdleConns ?? 4,
            json.frontAddress ?? '',
            json.frontPort ?? 0,
            json.xmux,
        );
    }

    get isDbRedis() {
        return /^redis:\/\//i.test((this.endpoint || '').trim());
    }

    toJson() {
        let secrets = undefined;
        if (this.secrets) {
            const arr = this.secrets.split('\n').map(s => s.trim()).filter(s => s.length > 0);
            if (arr.length > 0) {
                secrets = arr;
            }
        }
        let template = undefined;
        if (this.service === 'template' && this.template) {
            try {
                template = JSON.parse(this.template);
            } catch (e) {
                template = this.template;
            }
        }
        let s3 = undefined;
        if (this.service === 's3') {
            s3 = {
                region: this.s3Region || undefined,
                prefix: this.s3Prefix || undefined,
            };
            if (!s3.region && !s3.prefix) s3 = undefined;
        }
        let db = undefined;
        if (this.service === 'db') {
            if (this.isDbRedis) {
                if (this.dbPrefix) db = { prefix: this.dbPrefix };
            } else {
                db = {};
                if (this.dbAutoCreateTable === false) db.autoCreateTable = false;
                if (this.dbDeleteBatchSize && parseInt(this.dbDeleteBatchSize) !== 8) db.deleteBatchSize = parseInt(this.dbDeleteBatchSize);
                if (this.dbDisablePrefetch) {
                    db.disablePrefetch = true;
                } else {
                    if (this.dbPrefetchCount && parseInt(this.dbPrefetchCount) !== 8) db.prefetchCount = parseInt(this.dbPrefetchCount);
                    if (this.dbPrefetchBytes && parseInt(this.dbPrefetchBytes) !== 4194304) db.prefetchBytes = parseInt(this.dbPrefetchBytes);
                }
                if (this.dbMaxOpenConns && parseInt(this.dbMaxOpenConns) !== 8) db.maxOpenConns = parseInt(this.dbMaxOpenConns);
                if (this.dbMaxIdleConns && parseInt(this.dbMaxIdleConns) !== 4) db.maxIdleConns = parseInt(this.dbMaxIdleConns);
                if (Object.keys(db).length === 0) db = undefined;
            }
        }
        return {
            endpoint: this.endpoint || undefined,
            service: this.service,
            secrets: secrets,
            segmentBytes: this.segmentBytes ? parseInt(this.segmentBytes) : undefined,
            flushIntervalMs: this.flushIntervalMs ? parseInt(this.flushIntervalMs) : undefined,
            pollIntervalMs: this.pollIntervalMs ? parseInt(this.pollIntervalMs) : undefined,
            maxPollIntervalMs: this.maxPollIntervalMs ? parseInt(this.maxPollIntervalMs) : undefined,
            sessionTtlSeconds: this.sessionTtlSeconds ? parseInt(this.sessionTtlSeconds) : undefined,
            concurrency: this.concurrency ? parseInt(this.concurrency) : undefined,
            eagerWindowMs: this.eagerWindowMs ? parseInt(this.eagerWindowMs) : undefined,
            holeTimeoutMs: this.holeTimeoutMs ? parseInt(this.holeTimeoutMs) : undefined,
            template: template,
            s3: s3,
            db: db,
            xmux: this.xmux || undefined,
        };
    }

    readStreamKeys(json = {}) {
        this.frontAddress = json.address || '';
        this.frontPort = json.port || 0;
        return this;
    }

    get enableXmux() { return this.xmux !== undefined; }
    set enableXmux(value) { this.xmux = value ? (this.xmux || {}) : undefined; }
}

class UdpMask extends CommonClass {
    constructor(type = 'salamander', settings = '') {
        super();
        this.type = type;
        this.settings = this._getDefaultSettings(type, settings);
    }

    static fromJson(json = {}) {
        return new UdpMask(
            json.type || 'salamander',
            json.settings || {}
        );
    }

    _getDefaultSettings(type, settings = {}) {
        switch (type) {
            case 'salamander':
            case 'mkcp-aes128gcm':
                return {password: settings.password || ''};
            case 'header-dns':
                return {domain: settings.domain || ''};
            case 'xdns':
                return {
                    resolvers: Array.isArray(settings.resolvers) ? settings.resolvers : [],
                    domains: Array.isArray(settings.domains) ? settings.domains.map(d => {
                        if (typeof d === 'string') return { names: [d], types: [], edns0: 1232, alphabet: '' };
                        return {
                            names: Array.isArray(d?.names) ? d.names : (d?.name ? [d.name] : []),
                            types: Array.isArray(d?.types) ? d.types : [],
                            edns0: d?.edns0 ?? 1232,
                            alphabet: d?.alphabet || '',
                        };
                    }) : [],
                    extraPoll: settings.extraPoll ?? 0
                };
            case 'header-custom':
                return { randRange: settings.randRange || '', client: Array.isArray(settings.client) ? settings.client : [], server: Array.isArray(settings.server) ? settings.server : [] };
            case 'noise':
                return { randRange: settings.randRange || '', reset: settings.reset || 0, noise: Array.isArray(settings.noise) ? settings.noise : [], script: settings.script || '' };
            case 'tsudoku':
                return {
                    password: settings.password || RandomUtil.randomUUID(),
                    paddingRate: settings.paddingRate ?? 0,
                    lowEntropy: !!settings.lowEntropy,
                };
            case 'xicmp':
                return {ip: settings.ip || '', id: settings.id ?? 0};
            case 'udpHop':
                return { ports: settings.ports || '', interval: settings.interval || '' };
            case 'turn':
                return {
                    servers: Array.isArray(settings.servers) && settings.servers.length > 0 ? settings.servers.map(s => ({
                        server: s?.server || '',
                        username: s?.username || '',
                        password: s?.password || '',
                    })) : [{ server: '', username: '', password: '' }],
                    timeout: settings.timeout ?? 0,
                    lifetime: settings.lifetime ?? 0,
                    idle: settings.idle ?? 0,
                    noChannelBind: !!settings.noChannelBind,
                };
            case 'realm':
                return {
                    url: settings.url || '',
                    stunServers: Array.isArray(settings.stunServers) ? settings.stunServers : [],
                    ipMode: settings.ipMode || '',
                    portMapping: settings.portMapping || { enabled: false, timeout: 10, lifetime: 600 },
                    tlsConfig: settings.tlsConfig || '',
                };
            case 'mkcp-legacy':
                return {
                    header: settings.header || '',
                    value: settings.value || '',
                };
            case 'filter':
                return {
                    allowedSourceIPs: Array.isArray(settings.allowedSourceIPs) ? settings.allowedSourceIPs : (settings.allowedSourceIPs ? [settings.allowedSourceIPs] : []),
                    blockedSourceIPs: Array.isArray(settings.blockedSourceIPs) ? settings.blockedSourceIPs : (settings.blockedSourceIPs ? [settings.blockedSourceIPs] : []),
                };
            case 'mkcp-original':
            case 'header-dtls':
            case 'header-srtp':
            case 'header-utp':
            case 'header-wechat':
            case 'header-wireguard':
                return {}; // No settings needed
            default:
                return settings;
        }
    }

    toJson() {
        let settings = this.settings;
        if (this.type === 'tsudoku') {
            const rate = Number(settings?.paddingRate);
            const tsudoku = { password: (settings?.password || '').trim() };
            if (!Number.isNaN(rate) && rate > 0) tsudoku.paddingRate = Math.min(1, rate);
            if (settings?.lowEntropy) tsudoku.lowEntropy = true;
            settings = tsudoku;
        } else if (this.type === 'xdns' && Array.isArray(settings?.domains)) {
            settings = {
                ...settings,
                domains: settings.domains.map(d => ({
                    ...d,
                    alphabet: d?.alphabet ? d.alphabet : undefined,
                })),
            };
        } else if (this.type === 'turn') {
            const turn = {
                servers: Array.isArray(settings.servers) ? settings.servers.map(s => ({
                    server: s?.server || '',
                    username: s?.username || '',
                    password: s?.password || '',
                })) : [],
            };
            if (settings.timeout > 0) turn.timeout = settings.timeout;
            if (settings.lifetime > 0) turn.lifetime = settings.lifetime;
            if (settings.idle > 0) turn.idle = settings.idle;
            if (settings.noChannelBind) turn.noChannelBind = true;
            settings = turn;
        }
        return {
            type: this.type,
            settings: (settings && Object.keys(settings).length > 0) ? settings : undefined
        }
    }

    get order() {
        const type = (this.type || '').toLowerCase();
        if (type === 'udphop' || type === 'xicmp' || type === 'turn') return 3;
        if (type === 'xdns') return 2;
        if (type === 'realm') return 1;
        return 0;
    }
}
UdpMask.XdnsTypes = { A: 1, CNAME: 5, TXT: 16, AAAA: 28 };

UdpMask.listToJson = (value) => {
    const list = Array.isArray(value) ? value : String(value ?? '').split(',');
    const items = list.map(v => String(v).trim()).filter(Boolean);
    return items.length ? items : undefined;
};

class TcpMask extends CommonClass {
    constructor(type = 'xmc', settings = {}) {
        super();
        this.type = type;
        this.settings = this._getDefaultSettings(type, settings);
    }

    static fromJson(json = {}) {
        return new TcpMask(json.type || 'xmc', json.settings || {});
    }

    static async fetchXmcProfile(profile) {
        if (!profile || !profile.username) return;
        const msg = await HttpUtil.post('/panel/api/server/getMinecraftProfile', { username: profile.username });
        if (msg.success && msg.obj) {
            Object.assign(profile, msg.obj);
        }
    }

    _getDefaultSettings(type, settings = {}) {
        if (type === 'xmc') {
            return {
                hostname: settings.hostname || '',
                password: settings.password || '',
                profiles: Array.isArray(settings.profiles) ? settings.profiles.map(profile => ({
                    username: profile.username || '',
                    uuid: profile.uuid || '',
                    texturesValue: profile.texturesValue || '',
                    texturesSignature: profile.texturesSignature || '',
                })) : [],
                protocolVersion: settings.protocolVersion || 0,
                noPadding: !!settings.noPadding || (Array.isArray(settings.paddings) && settings.paddings.length === 0),
                paddings: Array.isArray(settings.paddings) ? settings.paddings.map(t => ({
                    length: t?.length || '',
                    direction: t?.direction || 'c2s',
                    delay: t?.delay || '',
                })) : [],
                dataChannel: settings.dataChannel || '',
                paddingChannel: settings.paddingChannel || '',
                yggdrasil: {
                    enabled: !!settings.yggdrasil,
                    api: settings.yggdrasil?.api || '',
                    username: settings.yggdrasil?.username || '',
                    password: settings.yggdrasil?.password || '',
                    player: settings.yggdrasil?.player || '',
                    allow: Array.isArray(settings.yggdrasil?.allow) ? settings.yggdrasil.allow.map(a => ({
                        uuid: a?.uuid || '',
                        name: a?.name || '',
                    })) : [],
                },
            };
        } else if (type === 'proxy-protocol') {
            return {
                version: settings.version || 2,
            };
        } else if (type === 'fragment') {
            return {
                packets: settings.packets || 'tlshello',
                length: settings.length || '',
                delay: settings.delay || '',
                maxSplit: settings.maxSplit || '',
                interval: settings.interval || ''
            };
        } else if (type === 'tsudoku') {
            return {
                password: settings.password || RandomUtil.randomUUID(),
                paddingRate: settings.paddingRate ?? 0,
                lowEntropy: !!settings.lowEntropy,
            };
        } else if (type === 'header-custom') {
            return {
                randRange: settings.randRange || '',
                clients: Array.isArray(settings.clients) ? settings.clients : (Array.isArray(settings.client) ? [settings.client] : []),
                servers: Array.isArray(settings.servers) ? settings.servers : (Array.isArray(settings.server) ? [settings.server] : []),
                errors: Array.isArray(settings.errors) ? settings.errors : []
            };
        } else if (type === 'filter') {
            return {
                allowedSourceIPs: Array.isArray(settings.allowedSourceIPs) ? settings.allowedSourceIPs : (settings.allowedSourceIPs ? [settings.allowedSourceIPs] : []),
                blockedSourceIPs: Array.isArray(settings.blockedSourceIPs) ? settings.blockedSourceIPs : (settings.blockedSourceIPs ? [settings.blockedSourceIPs] : []),
            };
        }
        return settings;
    }

    addProfile() {
        if (!this.settings) {
            this.settings = {};
        }
        if (!Array.isArray(this.settings.profiles)) {
            this.settings.profiles = [];
        }
        this.settings.profiles.push({
            username: '',
            uuid: RandomUtil.randomUUID(),
            texturesValue: '',
            texturesSignature: '',
        });
    }

    delProfile(index) {
        if (Array.isArray(this.settings?.profiles)) {
            this.settings.profiles.splice(index, 1);
        }
    }

    addPadding() {
        if (!this.settings) this.settings = {};
        if (!Array.isArray(this.settings.paddings)) this.settings.paddings = [];
        this.settings.paddings.push({ length: '', direction: 'c2s', delay: '' });
    }

    delPadding(index) {
        if (Array.isArray(this.settings?.paddings)) {
            this.settings.paddings.splice(index, 1);
        }
    }

    addYggdrasilAllow() {
        if (!this.settings) this.settings = {};
        if (!this.settings.yggdrasil) this.settings.yggdrasil = { enabled: true, api: '', username: '', password: '', player: '', allow: [] };
        if (!Array.isArray(this.settings.yggdrasil.allow)) this.settings.yggdrasil.allow = [];
        this.settings.yggdrasil.allow.push({ uuid: '', name: '' });
    }

    delYggdrasilAllow(index) {
        if (Array.isArray(this.settings?.yggdrasil?.allow)) {
            this.settings.yggdrasil.allow.splice(index, 1);
        }
    }

    toJson() {
        let settings = this.settings;
        if (this.type === 'tsudoku') {
            const rate = Number(settings?.paddingRate);
            const tsudoku = { password: (settings?.password || '').trim() };
            if (!Number.isNaN(rate) && rate > 0) tsudoku.paddingRate = Math.min(1, rate);
            if (settings?.lowEntropy) tsudoku.lowEntropy = true;
            settings = tsudoku;
        } else if (this.type === 'proxy-protocol') {
            settings = { version: Number(settings?.version) || 2 };
        } else if (this.type === 'xmc' && settings) {
            const out = {
                hostname: settings.hostname || undefined,
                password: (!settings.yggdrasil?.enabled && settings.password) ? settings.password : undefined,
                profiles: Array.isArray(settings.profiles) && settings.profiles.length > 0 ? settings.profiles : undefined,
                protocolVersion: Number(settings.protocolVersion) > 0 ? Number(settings.protocolVersion) : undefined,
                noPadding: settings.noPadding ? true : undefined,
                paddings: (!settings.noPadding && Array.isArray(settings.paddings) && settings.paddings.length > 0)
                    ? settings.paddings.map(t => ({
                        length: t.length || '',
                        direction: t.direction || 'c2s',
                        delay: t.delay || undefined,
                    })) : undefined,
                dataChannel: settings.dataChannel || undefined,
                paddingChannel: settings.paddingChannel || undefined,
            };
            if (settings.yggdrasil?.enabled) {
                const allow = Array.isArray(settings.yggdrasil.allow)
                    ? settings.yggdrasil.allow.filter(a => a && a.uuid).map(a => ({
                        uuid: a.uuid,
                        name: a.name || undefined,
                    })) : [];
                out.yggdrasil = {
                    api: settings.yggdrasil.api || '',
                    username: settings.yggdrasil.username || undefined,
                    password: settings.yggdrasil.password || undefined,
                    player: settings.yggdrasil.player || undefined,
                    allow: allow.length > 0 ? allow : undefined,
                };
            }
            settings = Object.fromEntries(Object.entries(out).filter(([, v]) => v !== undefined));
        }
        return {type: this.type, settings};
    }
}

class QuicParams extends CommonClass {
    constructor({
        congestion = '',
        bbrProfile = '',
        debug = false,
        brutalUp = 0,
        brutalDown = 0,
        udpHopPorts = '',
        udpHopInterval = '',
        initStreamReceiveWindow = 8388608,
        maxStreamReceiveWindow = 8388608,
        initConnectionReceiveWindow = 20971520,
        maxConnectionReceiveWindow = 20971520,
        maxIdleTimeout = 30,
        keepAlivePeriod = 0,
        disablePathMTUDiscovery = false,
        brutalDisableLossCompensation = false,
        disableChromeParrot = false,
        disableGSO = false,
        disableStatelessReset = false,
        maxIncomingStreams = 1024,
    } = {}) {
        super();
        this.congestion = congestion;
        this.bbrProfile = bbrProfile;
        this.debug = debug;
        this.brutalUp = brutalUp;
        this.brutalDown = brutalDown;
        this.udpHopPorts = udpHopPorts;
        this.udpHopInterval = udpHopInterval;
        this.initStreamReceiveWindow = initStreamReceiveWindow;
        this.maxStreamReceiveWindow = maxStreamReceiveWindow;
        this.initConnectionReceiveWindow = initConnectionReceiveWindow;
        this.maxConnectionReceiveWindow = maxConnectionReceiveWindow;
        this.maxIdleTimeout = maxIdleTimeout;
        this.keepAlivePeriod = keepAlivePeriod;
        this.disablePathMTUDiscovery = disablePathMTUDiscovery;
        this.brutalDisableLossCompensation = brutalDisableLossCompensation;
        this.disableChromeParrot = disableChromeParrot;
        this.disableGSO = disableGSO;
        this.disableStatelessReset = disableStatelessReset;
        this.maxIncomingStreams = maxIncomingStreams;
    }

    static hasAnyMeaningfulValue(json) {
        if (!json || typeof json !== 'object') return false;
        const keys = ['congestion', 'bbrProfile', 'debug', 'brutalUp', 'brutalDown', 'udpHop',
            'initStreamReceiveWindow', 'maxStreamReceiveWindow',
            'initConnectionReceiveWindow', 'maxConnectionReceiveWindow',
            'maxIdleTimeout', 'keepAlivePeriod', 'disablePathMTUDiscovery',
            'maxIncomingStreams', 'brutalDisableLossCompensation', 'disableChromeParrot', 'disableGSO', 'disableStatelessReset'];
        return keys.some(k => json[k] !== undefined && json[k] !== '' && json[k] !== 0 && json[k] !== false);
    }

    static getMbpsStr(v) {
        if (typeof v === 'string') return v;
        if (typeof v === 'number' && v >= 0) return v + ' mbps';
        return '';
    }

    static getMbpsInt(v, bareUnit = 'bps') {
        if (typeof v === 'number') return v;
        if (typeof v !== 'string' || v.trim() === '') return 0;
        const match = v.trim().toLowerCase().match(/^([\d.]+)\s*([a-z]*)$/);
        if (!match) return 0;
        const powers = { b: -2, bps: -2, k: -1, kb: -1, kbps: -1, m: 0, mb: 0, mbps: 0, g: 1, gb: 1, gbps: 1, t: 2, tb: 2, tbps: 2 };
        const power = powers[match[2] || bareUnit];
        if (power === undefined) return 0;
        return Number((parseFloat(match[1]) * Math.pow(1000, power)).toPrecision(6));
    }

    static fromJson(json = {}) {
        const udpHop = json.udpHop || {};
        return new QuicParams({
            congestion: json.congestion || '',
            bbrProfile: json.bbrProfile || '',
            debug: !!json.debug,
            brutalUp: this.getMbpsInt(json.brutalUp),
            brutalDown: this.getMbpsInt(json.brutalDown),
            udpHopPorts: udpHop.ports || '',
            udpHopInterval: udpHop.interval !== undefined ? String(udpHop.interval) : '',
            initStreamReceiveWindow: json.initStreamReceiveWindow || 0,
            maxStreamReceiveWindow: json.maxStreamReceiveWindow || 0,
            initConnectionReceiveWindow: json.initConnectionReceiveWindow || 0,
            maxConnectionReceiveWindow: json.maxConnectionReceiveWindow || 0,
            maxIdleTimeout: json.maxIdleTimeout || 0,
            keepAlivePeriod: json.keepAlivePeriod || 0,
            disablePathMTUDiscovery: !!json.disablePathMTUDiscovery,
            brutalDisableLossCompensation: !!json.brutalDisableLossCompensation,
            disableChromeParrot: !!json.disableChromeParrot,
            disableGSO: !!json.disableGSO,
            disableStatelessReset: !!json.disableStatelessReset,
            maxIncomingStreams: json.maxIncomingStreams || 0,
        });
    }

    static fromLinkParams(params) {
        return new QuicParams({
            congestion: params.get('congestion') ?? '',
            bbrProfile: params.get('bbrProfile') ?? '',
            brutalUp: QuicParams.getMbpsInt(params.get('upmbps') ?? params.get('up'), 'mbps'),
            brutalDown: QuicParams.getMbpsInt(params.get('downmbps') ?? params.get('down'), 'mbps'),
            udpHopPorts: params.get('mport') ?? params.get('ports') ?? '',
        });
    }

    toJson() {
        const result = {};
        if (this.congestion) result.congestion = this.congestion;
        if (this.bbrProfile) result.bbrProfile = this.bbrProfile;
        if (this.debug) result.debug = this.debug;
        if (this.brutalUp) result.brutalUp = QuicParams.getMbpsStr(this.brutalUp);
        if (this.brutalDown) result.brutalDown = QuicParams.getMbpsStr(this.brutalDown);
        if (this.udpHopPorts) {
            result.udpHop = { ports: this.udpHopPorts };
            if (this.udpHopInterval !== '') result.udpHop.interval = this.udpHopInterval;
        }
        if (this.initStreamReceiveWindow) result.initStreamReceiveWindow = this.initStreamReceiveWindow;
        if (this.maxStreamReceiveWindow) result.maxStreamReceiveWindow = this.maxStreamReceiveWindow;
        if (this.initConnectionReceiveWindow) result.initConnectionReceiveWindow = this.initConnectionReceiveWindow;
        if (this.maxConnectionReceiveWindow) result.maxConnectionReceiveWindow = this.maxConnectionReceiveWindow;
        if (this.maxIdleTimeout) result.maxIdleTimeout = this.maxIdleTimeout;
        if (this.keepAlivePeriod) result.keepAlivePeriod = this.keepAlivePeriod;
        if (this.disablePathMTUDiscovery) result.disablePathMTUDiscovery = this.disablePathMTUDiscovery;
        if (this.brutalDisableLossCompensation) result.brutalDisableLossCompensation = true;
        if (this.disableChromeParrot) result.disableChromeParrot = true;
        if (this.disableGSO) result.disableGSO = true;
        if (this.disableStatelessReset) result.disableStatelessReset = true;
        if (this.maxIncomingStreams) result.maxIncomingStreams = this.maxIncomingStreams;
        return Object.keys(result).length > 0 ? result : undefined;
    }
}

class FinalMaskStreamSettings extends CommonClass {
    constructor(udp = [], tcp = [], quicParams = undefined) {
        super();
        this.udp = Array.isArray(udp) ? udp.map(u => new UdpMask(u.type, u.settings)) : [];
        this.tcp = Array.isArray(tcp) ? tcp.map(mask => TcpMask.fromJson(mask)) : [];
        this.quicParams = quicParams;
    }

    static fromJson(json = {}) {
        const quicParams = QuicParams.hasAnyMeaningfulValue(json.quicParams)
            ? QuicParams.fromJson(json.quicParams) : undefined;
        return new FinalMaskStreamSettings(
            json.udp || [],
            json.tcp || [],
            quicParams,
        );
    }

    static fromShareParam(fm) {
        if (!fm) return undefined;
        try {
            const json = JSON.parse(fm);
            return json && typeof json === 'object' ? FinalMaskStreamSettings.fromJson(json) : undefined;
        } catch (e) {
            return undefined;
        }
    }

    static fromLinkParams(params) {
        const udpMasks = [];
        if (params.get('obfs') === 'salamander' && params.get('obfs-password')) {
            udpMasks.push(new UdpMask('salamander', { password: params.get('obfs-password') }));
        }
        const qp = QuicParams.fromLinkParams(params);
        return new FinalMaskStreamSettings(udpMasks, [], qp.toJson() ? qp : undefined);
    }

    toJson(includeTcp = true) {
        const result = {};
        if (includeTcp && this.tcp && this.tcp.length > 0) {
            result.tcp = this.tcp.map(mask => mask.toJson());
        }
        if (this.udp && this.udp.length > 0) {
            result.udp = [...this.udp].sort((a, b) => a.order - b.order).map(udp => udp.toJson());
        }
        if (this.quicParams) {
            const qp = this.quicParams.toJson();
            if (qp) result.quicParams = qp;
        }
        return Object.keys(result).length > 0 ? result : undefined;
    }

    get quicParamsEnable() {
        return this.quicParams != undefined;
    }

    set quicParamsEnable(value) {
        this.quicParams = value ? new QuicParams() : undefined;
    }
}

class SockoptStreamSettings extends CommonClass {
    constructor(
        dialerProxy = "",
        tcpFastOpen = false,
        tcpNoDelay=false,
        tcpKeepAliveInterval = 0,
        tcpMptcp = false,
        penetrate = false,
        addressPortStrategy = ADDRESS_PORT_STRATEGY.NONE,
        happyEyeballs = new SockoptStreamSettings.HappyEyeballs(),
        domainStrategy = '',
    ) {
        super();
        this.dialerProxy = dialerProxy;
        this.tcpFastOpen = tcpFastOpen;
        this.tcpNoDelay = tcpNoDelay;
        this.tcpKeepAliveInterval = tcpKeepAliveInterval;
        this.tcpMptcp = tcpMptcp;
        this.penetrate = penetrate;
        this.addressPortStrategy = addressPortStrategy;
        this.happyEyeballs = happyEyeballs;
        this.domainStrategy = domainStrategy;

    }

    static fromJson(json = {}) {
        if (Object.keys(json).length === 0) return undefined;
        return new SockoptStreamSettings(
            json.dialerProxy,
            json.tcpFastOpen,
            json.tcpNoDelay,
            json.tcpKeepAliveInterval,
            json.tcpMptcp,
            json.penetrate,
            json.addressPortStrategy,
            SockoptStreamSettings.HappyEyeballs.fromJson(json.happyEyeballs),
            json.domainStrategy || '',
        );
    }

    toJson() {
        return {
            dialerProxy: this.dialerProxy,
            tcpFastOpen: this.tcpFastOpen,
            tcpNoDelay: this.tcpNoDelay,
            tcpKeepAliveInterval: this.tcpKeepAliveInterval,
            tcpMptcp: this.tcpMptcp,
            penetrate: this.penetrate,
            addressPortStrategy: this.addressPortStrategy,
            domainStrategy: this.domainStrategy || undefined,
            happyEyeballs: this.happyEyeballs && this.happyEyeballs.enabled ? this.happyEyeballs.toJson() : undefined,
        };
    }
}

SockoptStreamSettings.HappyEyeballs = class extends CommonClass {
    constructor(
        enabled = false,
        prioritizeIPv6 = false,
        interleave = 1,
        tryDelayMs = 250,
        maxConcurrentTry = 4,
    ) {
        super();
        this.enabled = enabled;
        this.prioritizeIPv6 = prioritizeIPv6;
        this.interleave = interleave;
        this.tryDelayMs = tryDelayMs;
        this.maxConcurrentTry = maxConcurrentTry;
    }

    static fromJson(json = {}) {
        if (!json || Object.keys(json).length === 0) return new SockoptStreamSettings.HappyEyeballs();
        return new SockoptStreamSettings.HappyEyeballs(
            true,
            json.prioritizeIPv6,
            json.interleave,
            json.tryDelayMs,
            json.maxConcurrentTry,
        );
    }

    toJson() {
        return {
            prioritizeIPv6: this.prioritizeIPv6,
            interleave: this.interleave,
            tryDelayMs: this.tryDelayMs,
            maxConcurrentTry: this.maxConcurrentTry,
        };
    }
};

class StreamSettings extends CommonClass {
    constructor(
        network = 'tcp',
        security = 'none',
        tlsSettings = new TlsStreamSettings(),
        realitySettings = new RealityStreamSettings(),
        tcpSettings = new TcpStreamSettings(),
        kcpSettings = new KcpStreamSettings(),
        wsSettings = new WsStreamSettings(),
        grpcSettings = new GrpcStreamSettings(),
        httpupgradeSettings = new HttpUpgradeStreamSettings(),
        xhttpSettings = new xHTTPStreamSettings(),
        hysteriaSettings = new HysteriaStreamSettings(),
        masqueSettings = new MasqueStreamSettings(),
        xdriveSettings = new XDriveStreamSettings(),
        finalmask = new FinalMaskStreamSettings(),
        sockopt = undefined,
    ) {
        super();
        this.network = network;
        this.security = security;
        this.tls = tlsSettings;
        this.reality = realitySettings;
        this.tcp = tcpSettings;
        this.kcp = kcpSettings;
        this.ws = wsSettings;
        this.grpc = grpcSettings;
        this.httpupgrade = httpupgradeSettings;
        this.xhttp = xhttpSettings;
        this.hysteria = hysteriaSettings;
        this.masque = masqueSettings;
        this.xdrive = xdriveSettings;
        this.finalmask = finalmask;
        this.sockopt = sockopt;
    }

    get hasFinalMask() {
        return (this.finalmask.tcp && this.finalmask.tcp.length > 0) ||
            (this.finalmask.udp && this.finalmask.udp.length > 0) ||
            (this.finalmask.quicParams && !!this.finalmask.quicParams.toJson());
    }

    get isTls() {
        return this.security === 'tls';
    }

    get isReality() {
        return this.security === "reality";
    }

    get sockoptSwitch() {
        return this.sockopt != undefined;
    }

    set sockoptSwitch(value) {
        this.sockopt = value ? new SockoptStreamSettings() : undefined;
    }

    static fromJson(json = {}) {
        let network = json.network === 'splithttp' ? 'xhttp' : json.network;
        return new StreamSettings(
            network,
            json.security,
            TlsStreamSettings.fromJson(json.tlsSettings),
            RealityStreamSettings.fromJson(json.realitySettings),
            TcpStreamSettings.fromJson(json.tcpSettings),
            KcpStreamSettings.fromJson(json.kcpSettings),
            WsStreamSettings.fromJson(json.wsSettings),
            GrpcStreamSettings.fromJson(json.grpcSettings),
            HttpUpgradeStreamSettings.fromJson(json.httpupgradeSettings),
            xHTTPStreamSettings.fromJson(json.xhttpSettings || json.splithttpSettings),
            HysteriaStreamSettings.fromJson(json.hysteriaSettings),
            MasqueStreamSettings.fromJson(json.masqueSettings),
            XDriveStreamSettings.fromJson(json.xdriveSettings).readStreamKeys(json.network === 'xdrive' ? json : {}),
            FinalMaskStreamSettings.fromJson(json.finalmask),
            SockoptStreamSettings.fromJson(json.sockopt),
        );
    }

    addUdpMask(type = 'salamander') {
        this.finalmask.udp.push(new UdpMask(type));
    }

    delUdpMask(index) {
        if (this.finalmask.udp) {
            this.finalmask.udp.splice(index, 1);
        }
    }

    addTcpMask(type = 'xmc') {
        const mask = new TcpMask(type);
        if (type === 'xmc') {
            mask.addProfile();
        }
        if (!this.finalmask) {
            this.finalmask = new FinalMaskStreamSettings();
        }
        if (!Array.isArray(this.finalmask.tcp)) {
            this.finalmask.tcp = [];
        }
        this.finalmask.tcp.push(mask);
    }

    delTcpMask(index) {
        if (this.finalmask.tcp) {
            this.finalmask.tcp.splice(index, 1);
        }
    }

    toJson() {
        const network = this.network;
        const hasTcp = !['kcp', 'hysteria'].includes(network) && this.finalmask.tcp && this.finalmask.tcp.length > 0;
        const hasUdp = this.finalmask.udp && this.finalmask.udp.length > 0;
        const hasQuic = this.finalmask.quicParams && !!this.finalmask.quicParams.toJson();
        const finalMaskEnabled = hasTcp || hasUdp || hasQuic;
        return {
            network: network,
            security: this.security,
            tlsSettings: this.security == 'tls' ? this.tls.toJson() : undefined,
            realitySettings: this.security == 'reality' ? this.reality.toJson() : undefined,
            tcpSettings: network === 'tcp' ? this.tcp.toJson() : undefined,
            kcpSettings: network === 'kcp' ? this.kcp.toJson() : undefined,
            wsSettings: network === 'ws' ? this.ws.toJson() : undefined,
            grpcSettings: network === 'grpc' ? this.grpc.toJson() : undefined,
            httpupgradeSettings: network === 'httpupgrade' ? this.httpupgrade.toJson() : undefined,
            xhttpSettings: (network === 'xhttp' || network === 'splithttp') ? this.xhttp.toJson() : undefined,
            hysteriaSettings: network === 'hysteria' ? this.hysteria.toJson() : undefined,
            masqueSettings: network === 'masque' ? this.masque.toJson() : undefined,
            xdriveSettings: network === 'xdrive' ? this.xdrive.toJson() : undefined,
            address: network === 'xdrive' && this.xdrive.frontAddress ? this.xdrive.frontAddress : undefined,
            port: network === 'xdrive' && this.xdrive.frontAddress && this.xdrive.frontPort ? this.xdrive.frontPort : undefined,
            finalmask: finalMaskEnabled ? this.finalmask.toJson(!['kcp', 'hysteria'].includes(network)) : undefined,
            sockopt: this.sockopt != undefined ? this.sockopt.toJson() : undefined,
        };
    }
}

class Mux extends CommonClass {
    constructor(
        enabled = false,
        maxInnerConns = 128,
        xudpMaxInnerConns = 16,
        xudpProxyUDP443 = "reject",
        maxReuseTimes = 0,
        xudpMaxReuseTimes = 0,
    ) {
        super();
        this.enabled = enabled;
        this.maxInnerConns = Math.max(0, Number(maxInnerConns) || 0);
        this.xudpMaxInnerConns = Math.max(0, Number(xudpMaxInnerConns) || 0);
        this.xudpProxyUDP443 = xudpProxyUDP443 || "reject";
        this.maxReuseTimes = Math.max(0, Number(maxReuseTimes) || 0);
        this.xudpMaxReuseTimes = Math.max(0, Number(xudpMaxReuseTimes) || 0);
    }

    static fromJson(json = {}) {
        if (!json || Object.keys(json).length === 0) return undefined;
        const maxInner = json.maxInnerConns ?? json.concurrency ?? 0;
        const xudpMaxInner = json.xudpMaxInnerConns ?? json.xudpConcurrency ?? 0;
        const enabled = json.enabled !== undefined
            ? (!!json.enabled && (maxInner > 0 || xudpMaxInner > 0))
            : (maxInner > 0 || xudpMaxInner > 0);
        return new Mux(
            enabled,
            Math.max(0, maxInner),
            Math.max(0, xudpMaxInner),
            json.xudpProxyUDP443 || "reject",
            Math.max(0, json.maxReuseTimes ?? 0),
            Math.max(0, json.xudpMaxReuseTimes ?? 0),
        );
    }

    toJson(network = '') {
        if (!this.enabled) return undefined;
        const maxInner = Math.max(0, Number(this.maxInnerConns) || 0);
        const xudpMaxInner = Math.max(0, Number(this.xudpMaxInnerConns) || 0);
        if (maxInner === 0 && xudpMaxInner === 0) return undefined;
        let udp443 = this.xudpProxyUDP443 || "reject";
        if (network === 'xdrive' && udp443 === 'skip') udp443 = 'reject';
        const out = {};
        if (maxInner > 0) out.maxInnerConns = maxInner;
        if (xudpMaxInner > 0) out.xudpMaxInnerConns = xudpMaxInner;
        out.xudpProxyUDP443 = udp443;
        if (this.maxReuseTimes > 0) out.maxReuseTimes = this.maxReuseTimes;
        if (this.xudpMaxReuseTimes > 0) out.xudpMaxReuseTimes = this.xudpMaxReuseTimes;
        return out;
    }
}

class Outbound extends CommonClass {
    constructor(
        tag = '',
        protocol = Protocols.VLESS,
        settings = null,
        streamSettings = new StreamSettings(),
        sendThrough,
        mux = new Mux(),
    ) {
        super();
        this.tag = tag;
        this._protocol = protocol;
        this.settings = settings == null ? Outbound.Settings.getSettings(protocol) : settings;
        this.stream = streamSettings;
        this.sendThrough = sendThrough;
        this.mux = mux;
    }

    get protocol() {
        return this._protocol;
    }

    get freedomStrategy() {
        return this.stream?.sockopt?.domainStrategy || 'AsIs';
    }

    set freedomStrategy(value) {
        if (!this.stream) this.stream = new StreamSettings();
        if (!this.stream.sockopt && value === 'AsIs') return;
        if (!this.stream.sockopt) this.stream.sockopt = new SockoptStreamSettings();
        this.stream.sockopt.domainStrategy = value === 'AsIs' ? '' : value;
    }

    set protocol(protocol) {
        this._protocol = protocol;
        this.settings = Outbound.Settings.getSettings(protocol);
        this.stream = new StreamSettings();
    }

    static fromJson(json = {}) {
        const stream = StreamSettings.fromJson(json.streamSettings);
        if (json.protocol === Protocols.Freedom) {
            const strategy = [json.targetStrategy, json.settings?.domainStrategy].find(value => value && value !== 'AsIs');
            if (strategy && !stream.sockopt?.domainStrategy) {
                if (!stream.sockopt) stream.sockopt = new SockoptStreamSettings();
                stream.sockopt.domainStrategy = strategy;
            }
        }
        if (json.protocol === Protocols.Freedom && json.settings) {
            if (Array.isArray(json.settings.noises) && json.settings.noises.length > 0) {
                const migratedNoise = json.settings.noises
                    .map(n => {
                        if (!n || typeof n !== 'object') return null;
                        const item = {};
                        if (n.delay) item.delay = n.delay;
                        if (n.type === 'rand') {
                            item.type = 'array';
                            if (n.packet) item.rand = n.packet;
                            else if (n.rand) item.rand = n.rand;
                            item.randRange = n.randRange || '0-255';
                        } else if (n.type) {
                            item.type = n.type;
                            if (n.packet) item.packet = n.packet;
                            if (n.rand) item.rand = n.rand;
                            if (n.randRange) item.randRange = n.randRange;
                        } else {
                            if (n.packet) item.packet = n.packet;
                            if (n.rand) item.rand = n.rand;
                            if (n.randRange) item.randRange = n.randRange;
                        }
                        return Object.keys(item).length > 0 ? item : null;
                    })
                    .filter(Boolean);
                if (migratedNoise.length > 0) {
                    stream.addUdpMask('noise');
                    const added = stream.finalmask.udp[stream.finalmask.udp.length - 1];
                    added.settings.noise = migratedNoise;
                }
            }
            if (json.settings.fragment && Object.keys(json.settings.fragment).length > 0) {
                const f = json.settings.fragment;
                const fragSettings = {};
                if (f.packets) fragSettings.packets = f.packets;
                if (f.length) fragSettings.length = f.length;
                if (f.delay) fragSettings.delay = f.delay;
                else if (f.interval) fragSettings.delay = f.interval;
                if (f.maxSplit) fragSettings.maxSplit = f.maxSplit;
                if (Object.keys(fragSettings).length > 0) {
                    stream.addTcpMask('fragment');
                    const added = stream.finalmask.tcp[stream.finalmask.tcp.length - 1];
                    added.settings = added._getDefaultSettings('fragment', fragSettings);
                }
            }
            const ppVersion = Number(json.settings.proxyProtocol);
            if ((ppVersion === 1 || ppVersion === 2) &&
                !(stream.finalmask?.tcp || []).some(m => (m.type || '').toLowerCase() === 'proxy-protocol')) {
                stream.addTcpMask('proxy-protocol');
                const added = stream.finalmask.tcp[stream.finalmask.tcp.length - 1];
                added.settings = { version: ppVersion };
            }
        }
        return new Outbound(
            json.tag,
            json.protocol,
            Outbound.Settings.fromJson(json.protocol, json.settings),
            stream,
            json.sendThrough,
            Mux.fromJson(json.settings?.multiplex || json.mux),
        )
    }

    static fromLink(link) {
        if (!link || typeof link !== 'string') return null;
        const trimmed = link.trim();

        if (trimmed.includes('[Interface]') || trimmed.includes('[Peer]')) {
            return this.fromWireguardConf(trimmed);
        }

        const data = trimmed.split('://');
        if (data.length != 2) return null;
        switch (data[0].toLowerCase()) {
            case Protocols.VMess:
                return this.fromVmessLink(JSON.parse(Base64.decode(data[1])));
            case Protocols.VLESS:
            case Protocols.Trojan:
            case 'ss':
                return this.fromParamLink(this.ssSIP002(trimmed));
            case 'hysteria2':
            case 'hy2':
                return this.fromHysteriaLink(trimmed);
            case Protocols.Hysteria:
                return null;
            case 'wireguard':
            case Protocols.Wireguard:
                return this.fromWireguardLink(trimmed);
            default:
                return null;
        }
    }

    static kcpLegacyMasks(headerType, seed) {
        const masks = [];
        if (seed) masks.push({ type: 'mkcp-legacy', settings: { value: seed } });
        const header = headerType === 'wechat-video' ? 'wechat' : headerType;
        if (header && header !== 'none') masks.push({ type: 'mkcp-legacy', settings: { header } });
        return masks;
    }

    static decodeLinkPart(text) {
        try {
            return decodeURIComponent(text);
        } catch (_) {
            return text;
        }
    }

    static ssUserInfo(userData) {
        const text = Outbound.decodeLinkPart(userData);
        if (text.includes(':')) return text.split(':');
        try {
            const base64 = text.replace(/-/g, '+').replace(/_/g, '/');
            const decoded = atob(base64 + '='.repeat((4 - base64.length % 4) % 4));
            return decoded.includes(':') ? decoded.split(':') : null;
        } catch (_) {
            return null;
        }
    }

    static ssSIP002(link) {
        const [main, hash = ''] = link.split('#');
        const body = main.substring('ss://'.length);
        if (body.includes('@')) return link;
        try {
            const decoded = atob(body.replace(/-/g, '+').replace(/_/g, '/'));
            const at = decoded.lastIndexOf('@');
            if (at < 0) return link;
            const userInfo = btoa(decoded.substring(0, at)).replace(/=+$/, '');
            return 'ss://' + userInfo + '@' + decoded.substring(at + 1) + (hash ? '#' + hash : '');
        } catch (_) {
            return link;
        }
    }

    static fromVmessLink(json = {}) {
        let stream = new StreamSettings(json.net, json.tls);

        let network = json.net;
        if (network === 'tcp') {
            stream.tcp = new TcpStreamSettings(
                json.type || 'none',
                json.host ?? '',
                json.path ?? '');
        } else if (network === 'kcp') {
            stream.kcp = new KcpStreamSettings();
            const masks = Outbound.kcpLegacyMasks(json.type, json.path);
            if (masks.length > 0) stream.finalmask = new FinalMaskStreamSettings(masks);
        } else if (network === 'ws') {
            stream.ws = new WsStreamSettings(json.path, json.host);
        } else if (network === 'grpc') {
            stream.grpc = new GrpcStreamSettings(json.path, json.authority, json.type == 'multi');
        } else if (network === 'httpupgrade') {
            stream.httpupgrade = new HttpUpgradeStreamSettings(json.path, json.host);
        } else if (network === 'xhttp') {
            stream.xhttp = new xHTTPStreamSettings(json.path, json.host, json.mode);
        }

        if (json.tls && json.tls == 'tls') {
            stream.tls = new TlsStreamSettings(
                json.sni,
                json.alpn ? json.alpn.split(',') : [],
                json.fp);
        }

        if (json.fm) {
            const finalmask = FinalMaskStreamSettings.fromShareParam(typeof json.fm === 'string' ? json.fm : JSON.stringify(json.fm));
            if (finalmask) stream.finalmask = finalmask;
        }

        const port = json.port * 1;

        return new Outbound(json.ps, Protocols.VMess, new Outbound.VmessSettings(json.add, port, json.id, json.scy), stream);
    }

    static fromParamLink(link) {
        const url = new URL(link);
        let type = url.searchParams.get('type') ?? 'tcp';
        let security = url.searchParams.get('security') ?? 'none';
        let stream = new StreamSettings(type, security);

        let headerType = url.searchParams.get('headerType') ?? undefined;
        let host = url.searchParams.get('host') ?? undefined;
        let path = url.searchParams.get('path') ?? undefined;
        let mode = url.searchParams.get('mode') ?? undefined;

        if (type === 'tcp' || type === 'none') {
            stream.tcp = new TcpStreamSettings(headerType ?? 'none', host, path);
        } else if (type === 'kcp') {
            stream.kcp = new KcpStreamSettings();
            const masks = Outbound.kcpLegacyMasks(headerType, url.searchParams.get('seed') ?? path);
            if (masks.length > 0) stream.finalmask = new FinalMaskStreamSettings(masks);
        } else if (type === 'ws') {
            stream.ws = new WsStreamSettings(path, host);
        } else if (type === 'grpc') {
            stream.grpc = new GrpcStreamSettings(
                url.searchParams.get('serviceName') ?? '',
                url.searchParams.get('authority') ?? '',
                url.searchParams.get('mode') == 'multi');
        } else if (type === 'httpupgrade') {
            stream.httpupgrade = new HttpUpgradeStreamSettings(path, host);
        } else if (type === 'xhttp') {
            stream.xhttp = new xHTTPStreamSettings(path, host, mode);
        }

        if (security == 'tls') {
            let fp = url.searchParams.get('fp') ?? 'none';
            let alpn = url.searchParams.get('alpn');
            let sni = url.searchParams.get('sni') ?? '';
            let ech = url.searchParams.get('ech') ?? '';
            stream.tls = new TlsStreamSettings(sni, alpn ? alpn.split(',') : [], fp, ech);
        }

        if (security == 'reality') {
            let pbk = url.searchParams.get('pbk');
            let fp = url.searchParams.get('fp');
            let sni = url.searchParams.get('sni') ?? '';
            let sid = url.searchParams.get('sid') ?? '';
            let spx = url.searchParams.get('spx') ?? '';
            let pqv = url.searchParams.get('pqv') ?? '';
            stream.reality = new RealityStreamSettings(pbk, fp, sni, sid, spx, pqv);
        }

        const finalmask = FinalMaskStreamSettings.fromShareParam(url.searchParams.get('fm'));
        if (finalmask) stream.finalmask = finalmask;

        const regex = /([^@]+):\/\/([^@]+)@(.+):(\d+)(.*)$/;
        const match = link.match(regex);

        if (!match) return null;
        let [, protocol, userData, address, port,] = match;
        port *= 1;
        if (protocol == 'ss') {
            protocol = 'shadowsocks';
            userData = Outbound.ssUserInfo(userData);
            if (!userData) return null;
        }
        var settings;
        switch (protocol) {
            case Protocols.VLESS:
                settings = new Outbound.VLESSSettings(address, port, userData, url.searchParams.get('flow') ?? '', url.searchParams.get('encryption') ?? 'none');
                break;
            case Protocols.Trojan:
                settings = new Outbound.TrojanSettings(address, port, Outbound.decodeLinkPart(userData));
                break;
            case Protocols.Shadowsocks:
                let method = userData.splice(0, 1)[0];
                settings = new Outbound.ShadowsocksSettings(address, port, userData.join(":"), method);
                break;
            default:
                return null;
        }
        let remark = decodeURIComponent(url.hash);
        // Remove '#' from url.hash
        remark = remark.length > 0 ? remark.substring(1) : 'out-' + protocol + '-' + port;
        return new Outbound(remark, protocol, settings, stream);
    }

    static fromHysteriaLink(link) {
        // Parse hysteria2://password@address:port[?param1=value1&param2=value2...][#remarks]
        const regex = /^(?:hysteria2|hy2):\/\/([^@]+)@([^:?#]+):(\d+)([^#]*)(#.*)?$/;
        const match = link.match(regex);

        if (!match) return null;

        let [, password, address, port, params, hash] = match;
        port = parseInt(port);

        // Parse URL parameters if present
        let urlParams = new URLSearchParams(params);

        // Create stream settings with hysteria network
        let stream = new StreamSettings('hysteria', 'tls');

        // Set hysteria stream settings
        stream.hysteria.auth = password;
        stream.hysteria.congestion = urlParams.get('congestion') ?? '';
        stream.hysteria.up = urlParams.get('up') ?? '0';
        stream.hysteria.down = urlParams.get('down') ?? '0';
        stream.hysteria.udphopPort = urlParams.get('udphopPort') ?? '';
        // Support both old single interval and new min/max range
        if (urlParams.has('udphopInterval')) {
            const interval = parseInt(urlParams.get('udphopInterval'));
            stream.hysteria.udphopIntervalMin = interval;
            stream.hysteria.udphopIntervalMax = interval;
        } else {
            stream.hysteria.udphopIntervalMin = parseInt(urlParams.get('udphopIntervalMin') ?? '30');
            stream.hysteria.udphopIntervalMax = parseInt(urlParams.get('udphopIntervalMax') ?? '30');
        }

        // Optional QUIC parameters
        if (urlParams.has('initStreamReceiveWindow')) {
            stream.hysteria.initStreamReceiveWindow = parseInt(urlParams.get('initStreamReceiveWindow'));
        }
        if (urlParams.has('maxStreamReceiveWindow')) {
            stream.hysteria.maxStreamReceiveWindow = parseInt(urlParams.get('maxStreamReceiveWindow'));
        }
        if (urlParams.has('initConnectionReceiveWindow')) {
            stream.hysteria.initConnectionReceiveWindow = parseInt(urlParams.get('initConnectionReceiveWindow'));
        }
        if (urlParams.has('maxConnectionReceiveWindow')) {
            stream.hysteria.maxConnectionReceiveWindow = parseInt(urlParams.get('maxConnectionReceiveWindow'));
        }
        if (urlParams.has('maxIdleTimeout')) {
            stream.hysteria.maxIdleTimeout = parseInt(urlParams.get('maxIdleTimeout'));
        }
        if (urlParams.has('keepAlivePeriod')) {
            stream.hysteria.keepAlivePeriod = parseInt(urlParams.get('keepAlivePeriod'));
        }
        if (urlParams.has('disablePathMTUDiscovery')) {
            stream.hysteria.disablePathMTUDiscovery = urlParams.get('disablePathMTUDiscovery') === 'true';
        }

        stream.finalmask = FinalMaskStreamSettings.fromShareParam(urlParams.get('fm'))
            ?? FinalMaskStreamSettings.fromLinkParams(urlParams);
        stream.tls = TlsStreamSettings.fromLinkParams(urlParams, ['h3'], 'pinSHA256');

        // Create settings
        let settings = new Outbound.HysteriaSettings(address, port, 2);

        // Extract remark from hash
        let remark = hash ? decodeURIComponent(hash.substring(1)) : `out-hysteria-${port}`;

        return new Outbound(remark, Protocols.Hysteria, settings, stream);
    }

    static fromWireguardLink(link) {
        try {
            const url = new URL(link);
            const params = url.searchParams;

            let secretKey = '';
            let endpoint = '';

            if (url.username) {
                secretKey = decodeURIComponent(url.username);
                endpoint = url.host;
            } else if (params.get('privatekey') || params.get('private_key') || params.get('secretkey') || params.get('secret_key')) {
                secretKey = params.get('privatekey') || params.get('private_key') || params.get('secretkey') || params.get('secret_key');
                endpoint = url.host;
            } else {
                endpoint = url.host;
            }

            if (!secretKey) {
                secretKey = params.get('privatekey') || params.get('private_key') || params.get('secretkey') || params.get('secret_key') || '';
            }

            if (params.get('endpoint')) {
                endpoint = params.get('endpoint');
            }

            const publicKey = params.get('publickey') || params.get('public_key') || params.get('peer_public_key') || params.get('peer_pubkey') || params.get('pubkey') || '';
            const psk = params.get('preshared_key') || params.get('pre_shared_key') || params.get('presharedkey') || params.get('psk') || '';
            const address = params.get('address') || params.get('ip') || '';
            const mtu = parseInt(params.get('mtu')) || 1420;
            const reserved = params.get('reserved') || '';
            const keepAlive = parseInt(params.get('keepalive') || params.get('persistentkeepalive') || params.get('persistent_keepalive')) || 0;
            const domainStrategy = params.get('domainStrategy') || params.get('domain_strategy') || '';

            let allowedIPs = ['0.0.0.0/0', '::/0'];
            const allowedStr = params.get('allowedips') || params.get('allowed_ips');
            if (allowedStr) {
                allowedIPs = allowedStr.split(',').map(s => s.trim()).filter(Boolean);
            }

            const peer = new Outbound.WireguardSettings.Peer(
                publicKey,
                psk,
                allowedIPs,
                endpoint,
                keepAlive
            );

            const settings = new Outbound.WireguardSettings(
                mtu,
                secretKey,
                address ? address.split(',').map(s => s.trim()) : [''],
                domainStrategy,
                reserved,
                [peer],
                false
            );

            let tag = url.hash ? decodeURIComponent(url.hash.substring(1)) : `out-wireguard-${endpoint ? endpoint.replace(/[^a-zA-Z0-9_.-]/g, '_') : 'link'}`;
            if (!tag) tag = 'out-wireguard';

            return new Outbound(tag, Protocols.Wireguard, settings, new StreamSettings());
        } catch (e) {
            console.error('Error parsing wireguard link:', e);
            return null;
        }
    }

    static fromWireguardConf(confText) {
        try {
            const lines = confText.split(/\r?\n/);
            let currentSection = '';

            let secretKey = '';
            let address = '';
            let mtu = 1420;
            let reserved = '';

            let peers = [];
            let currentPeer = null;

            for (let line of lines) {
                line = line.trim();
                if (!line || line.startsWith('#') || line.startsWith(';')) continue;

                if (line.startsWith('[') && line.endsWith(']')) {
                    currentSection = line.substring(1, line.length - 1).trim().toLowerCase();
                    if (currentSection === 'peer') {
                        currentPeer = {
                            publicKey: '',
                            psk: '',
                            endpoint: '',
                            allowedIPs: ['0.0.0.0/0', '::/0'],
                            keepAlive: 0
                        };
                        peers.push(currentPeer);
                    }
                    continue;
                }

                const eqIdx = line.indexOf('=');
                if (eqIdx === -1) continue;

                const key = line.substring(0, eqIdx).trim().toLowerCase();
                const val = line.substring(eqIdx + 1).trim();

                if (currentSection === 'interface') {
                    switch (key) {
                        case 'privatekey':
                            secretKey = val;
                            break;
                        case 'address':
                            address = val;
                            break;
                        case 'mtu':
                            mtu = parseInt(val) || 1420;
                            break;
                        case 'reserved':
                            reserved = val;
                            break;
                    }
                } else if (currentSection === 'peer' && currentPeer) {
                    switch (key) {
                        case 'publickey':
                            currentPeer.publicKey = val;
                            break;
                        case 'presharedkey':
                            currentPeer.psk = val;
                            break;
                        case 'endpoint':
                            currentPeer.endpoint = val;
                            break;
                        case 'allowedips':
                            currentPeer.allowedIPs = val.split(',').map(s => s.trim()).filter(Boolean);
                            break;
                        case 'persistentkeepalive':
                            currentPeer.keepAlive = parseInt(val) || 0;
                            break;
                    }
                }
            }

            if (!secretKey && peers.length === 0) {
                return null;
            }

            const peerObjects = peers.map(p => new Outbound.WireguardSettings.Peer(
                p.publicKey,
                p.psk,
                p.allowedIPs,
                p.endpoint,
                p.keepAlive
            ));

            if (peerObjects.length === 0) {
                peerObjects.push(new Outbound.WireguardSettings.Peer());
            }

            const settings = new Outbound.WireguardSettings(
                mtu,
                secretKey,
                address ? address.split(',').map(s => s.trim()) : [''],
                '',
                reserved,
                peerObjects,
                false
            );

            const firstEndpoint = peerObjects[0].endpoint || '';
            let tag = firstEndpoint ? `out-wireguard-${firstEndpoint.replace(/[^a-zA-Z0-9_.-]/g, '_')}` : 'out-wireguard';

            return new Outbound(tag, Protocols.Wireguard, settings, new StreamSettings());
        } catch (e) {
            console.error('Error parsing wireguard conf:', e);
            return null;
        }
    }

    canEnableTls() {
        if (this.protocol === Protocols.Hysteria || this.protocol === Protocols.Masque || this.protocol === Protocols.MASQUE) return true;
        if (![Protocols.VMess, Protocols.VLESS, Protocols.Trojan, Protocols.Shadowsocks].includes(this.protocol)) return false;
        return ["tcp", "ws", "http", "grpc", "httpupgrade", "xhttp", "masque", "xdrive"].includes(this.stream.network);
    }

    //this is used for xtls-rprx-vision
    canEnableTlsFlow() {
        if ((this.stream.security != 'none') && (this.stream.network === "tcp")) {
            return this.protocol === Protocols.VLESS;
        }
        return false;
    }

    canEnableReality() {
        if (![Protocols.VLESS, Protocols.Trojan].includes(this.protocol)) return false;
        return ["tcp", "http", "grpc", "xhttp"].includes(this.stream.network);
    }

    canEnableStream() {
        return [Protocols.VMess, Protocols.VLESS, Protocols.Trojan, Protocols.Shadowsocks, Protocols.Hysteria, Protocols.Masque, Protocols.MASQUE].includes(this.protocol);
    }

    canEnableUdpMask() {
        return [Protocols.Wireguard, Protocols.Freedom].includes(this.protocol);
    }

    canEnableTcpMask() {
        return this.protocol === Protocols.Freedom;
    }

    canEnableSockopt() {
        return this.canEnableStream() || this.canEnableUdpMask() ||
            [Protocols.Freedom, Protocols.DNS, Protocols.Socks, Protocols.HTTP].includes(this.protocol);
    }

    canEnableFinalMask() {
        return this.canEnableStream() || this.canEnableUdpMask() || this.canEnableTcpMask();
    }

    canEnableMux() {
        if (this.protocol === Protocols.VLESS && this.settings.flow && this.settings.flow !== '') {
            this.mux.enabled = false;
            return false;
        }
        if (this.stream.network === 'xhttp') {
            this.mux.enabled = false;
            return false;
        }

        // Xray-core v26.12.22 moved Multiplex into VLESS & VMess settings
        return [
            Protocols.VMess,
            Protocols.VLESS,
        ].includes(this.protocol);
    }

    hasVnext() {
        return [Protocols.VMess, Protocols.VLESS].includes(this.protocol);
    }

    hasServers() {
        return [Protocols.Trojan, Protocols.Shadowsocks, Protocols.Socks, Protocols.HTTP].includes(this.protocol);
    }

    hasAddressPort() {
        return [
            Protocols.DNS,
            Protocols.VMess,
            Protocols.VLESS,
            Protocols.Trojan,
            Protocols.Shadowsocks,
            Protocols.Socks,
            Protocols.HTTP
        ].includes(this.protocol);
    }

    hasUsername() {
        return [Protocols.Socks, Protocols.HTTP].includes(this.protocol);
    }

    toJson() {
        var stream;
        if (this.canEnableStream()) {
            stream = this.stream.toJson();
        } else {
            const sockopt = this.stream?.sockopt ? this.stream.sockopt.toJson() : undefined;
            const fm = ((this.canEnableUdpMask() || this.canEnableTcpMask()) && this.stream?.hasFinalMask)
                ? this.stream.finalmask.toJson()
                : undefined;
            if (sockopt || fm) {
                stream = {};
                if (sockopt) stream.sockopt = sockopt;
                if (fm) stream.finalmask = fm;
            }
        }
        let settingsOut = this.settings instanceof CommonClass ? this.settings.toJson() : this.settings;
        if (this.protocol === Protocols.VLESS && !this.canEnableTlsFlow() && settingsOut) {
            delete settingsOut.flow;
        }
        if ([Protocols.VMess, Protocols.VLESS].includes(this.protocol) && settingsOut) {
            if (this.mux?.enabled && this.canEnableMux()) {
                const mp = this.mux.toJson(this.stream?.network);
                if (mp) settingsOut.multiplex = mp;
            } else {
                delete settingsOut.multiplex;
            }
        }
        return {
            tag: this.tag == '' ? undefined : this.tag,
            protocol: this.protocol,
            settings: settingsOut,
            streamSettings: stream,
            sendThrough: this.sendThrough != "" ? this.sendThrough : undefined,
        };
    }
}

Outbound.Settings = class extends CommonClass {
    constructor(protocol) {
        super();
        this.protocol = protocol;
    }

    static getSettings(protocol) {
        switch (protocol) {
            case Protocols.Freedom:
                return new Outbound.FreedomSettings();
            case Protocols.Blackhole:
                return new Outbound.BlackholeSettings();
            case Protocols.DNS:
                return new Outbound.DNSSettings();
            case Protocols.VMess:
                return new Outbound.VmessSettings();
            case Protocols.VLESS:
                return new Outbound.VLESSSettings();
            case Protocols.Trojan:
                return new Outbound.TrojanSettings();
            case Protocols.Shadowsocks:
                return new Outbound.ShadowsocksSettings();
            case Protocols.Socks:
                return new Outbound.SocksSettings();
            case Protocols.HTTP:
                return new Outbound.HttpSettings();
            case Protocols.Wireguard:
                return new Outbound.WireguardSettings();
            case Protocols.Hysteria:
                return new Outbound.HysteriaSettings();
            case Protocols.Masque:
            case Protocols.MASQUE:
                return new Outbound.MasqueSettings();
            case Protocols.Loopback:
                return new Outbound.LoopbackSettings();
            default:
                return null;
        }
    }

    static fromJson(protocol, json) {
        switch (protocol) {
            case Protocols.Freedom:
                return Outbound.FreedomSettings.fromJson(json);
            case Protocols.Blackhole:
                return Outbound.BlackholeSettings.fromJson(json);
            case Protocols.DNS:
                return Outbound.DNSSettings.fromJson(json);
            case Protocols.VMess:
                return Outbound.VmessSettings.fromJson(json);
            case Protocols.VLESS:
                return Outbound.VLESSSettings.fromJson(json);
            case Protocols.Trojan:
                return Outbound.TrojanSettings.fromJson(json);
            case Protocols.Shadowsocks:
                return Outbound.ShadowsocksSettings.fromJson(json);
            case Protocols.Socks:
                return Outbound.SocksSettings.fromJson(json);
            case Protocols.HTTP:
                return Outbound.HttpSettings.fromJson(json);
            case Protocols.Wireguard:
                return Outbound.WireguardSettings.fromJson(json);
            case Protocols.Hysteria:
                return Outbound.HysteriaSettings.fromJson(json);
            case Protocols.Masque:
            case Protocols.MASQUE:
                return Outbound.MasqueSettings.fromJson(json);
            case Protocols.Loopback:
                return Outbound.LoopbackSettings.fromJson(json);
            default:
                return null;
        }
    }

    toJson() {
        return {};
    }
};
Outbound.FreedomSettings = class extends CommonClass {
    constructor(
        domainStrategy = '',
        redirect = '',
        fragment = {},
        noises = [],
        firewall = []
    ) {
        super();
        this.domainStrategy = domainStrategy;
        this.redirect = redirect;
        this.fragment = fragment;
        this.noises = noises;
        this.firewall = firewall;
    }

    static fromJson(json = {}) {
        const rules = Array.isArray(json.firewall) ? json.firewall : json.finalRules;
        return new Outbound.FreedomSettings(
            json.domainStrategy,
            json.redirect,
            json.fragment ? Outbound.FreedomSettings.Fragment.fromJson(json.fragment) : undefined,
            json.noises ? json.noises.map(noise => Outbound.FreedomSettings.Noise.fromJson(noise)) : undefined,
            rules ? rules.map(rule => Outbound.FreedomSettings.FinalRule.fromJson(rule)) : undefined,
        );
    }

    addNoise() {
        this.noises.push(new Outbound.FreedomSettings.Noise());
    }

    delNoise(index) {
        this.noises.splice(index, 1);
    }

    addFirewallRule() {
        this.firewall.push(new Outbound.FreedomSettings.FinalRule());
    }

    delFirewallRule(index) {
        this.firewall.splice(index, 1);
    }

    addFinalRule() {
        this.addFirewallRule();
    }

    delFinalRule(index) {
        this.delFirewallRule(index);
    }

    toJson() {
        return {
            redirect: ObjectUtil.isEmpty(this.redirect) ? undefined : this.redirect,
            firewall: this.firewall.length === 0 ? undefined : Outbound.FreedomSettings.FinalRule.toJsonArray(this.firewall),
        };
    }
};

Outbound.FreedomSettings.FinalRule = class extends CommonClass {
    constructor(
        action = 'block',
        network = 'tcp,udp',
        port = '',
        ip = [],
        delay = '',
        logLevel = '',
        reply = { type: '', customResponseData: '' }
    ) {
        super();
        this.action = action;
        this.network = network;
        this.port = port;
        this.ip = ip;
        this.delay = delay;
        this.logLevel = logLevel;
        this.reply = reply || { type: '', customResponseData: '' };
    }

    static fromJson(json = {}) {
        let ipList = [];
        if (json.ip) {
            if (Array.isArray(json.ip)) {
                ipList = json.ip;
            } else if (typeof json.ip === 'string') {
                ipList = json.ip.split(',').map(s => s.trim()).filter(Boolean);
            }
        }
        return new Outbound.FreedomSettings.FinalRule(
            json.action || 'block',
            Array.isArray(json.network) ? json.network.join(',') : (json.network || 'tcp,udp'),
            json.port || '',
            ipList,
            json.delay || json.blockDelay || '',
            json.logLevel || '',
            json.reply ? { type: json.reply.type || '', customResponseData: json.reply.customResponseData || '' } : { type: '', customResponseData: '' }
        );
    }

    toJson() {
        const block = this.action === 'block';
        const out = {
            action: this.action,
            network: this.network ? this.network.split(',').map(s => s.trim()).filter(Boolean) : undefined,
            port: ObjectUtil.isEmpty(this.port) ? undefined : this.port,
            ip: (this.ip && this.ip.length > 0) ? this.ip : undefined,
            delay: block && !ObjectUtil.isEmpty(this.delay) ? this.delay : undefined,
            logLevel: block && !ObjectUtil.isEmpty(this.logLevel) ? this.logLevel : undefined,
        };
        if (block && this.reply && !ObjectUtil.isEmpty(this.reply.type)) {
            out.reply = { type: this.reply.type };
            if (this.reply.type === 'custom' && !ObjectUtil.isEmpty(this.reply.customResponseData)) {
                out.reply.customResponseData = this.reply.customResponseData;
            }
        }
        return out;
    }
};

Outbound.FreedomSettings.Fragment = class extends CommonClass {
    constructor(
        packets = '1-3',
        length = '',
        interval = '',
        maxSplit = ''
    ) {
        super();
        this.packets = packets;
        this.length = length;
        this.interval = interval;
        this.maxSplit = maxSplit;
    }

    static fromJson(json = {}) {
        return new Outbound.FreedomSettings.Fragment(
            json.packets,
            json.length,
            json.interval,
            json.maxSplit
        );
    }
};

Outbound.FreedomSettings.Noise = class extends CommonClass {
    constructor(
        type = 'rand',
        packet = '10-20',
        delay = '10-16',
        applyTo = 'ip'
    ) {
        super();
        this.type = type;
        this.packet = packet;
        this.delay = delay;
        this.applyTo = applyTo;
    }

    static fromJson(json = {}) {
        return new Outbound.FreedomSettings.Noise(
            json.type,
            json.packet,
            json.delay,
            json.applyTo
        );
    }

    toJson() {
        return {
            type: this.type,
            packet: this.packet,
            delay: this.delay,
            applyTo: this.applyTo
        };
    }
};

Outbound.BlackholeSettings = class extends CommonClass {
    constructor(type) {
        super();
        this.type = type;
    }

    static fromJson(json = {}) {
        return new Outbound.BlackholeSettings(
            json.response ? json.response.type : undefined,
        );
    }

    toJson() {
        return {
            response: ObjectUtil.isEmpty(this.type) ? undefined : {type: this.type},
        };
    }
};
Outbound.LoopbackSettings = class extends CommonClass {
    constructor(inboundTag = '', sniffing = new ReverseSniffing()) {
        super();
        this.inboundTag = inboundTag;
        this.sniffing = sniffing;
    }

    static fromJson(json = {}) {
        return new Outbound.LoopbackSettings(
            json.inboundTag,
            ReverseSniffing.fromJson(json.sniffing),
        );
    }

    toJson() {
        return {
            inboundTag: this.inboundTag,
            sniffing: this.sniffing.enabled ? this.sniffing.toJson() : undefined,
        };
    }
};
Outbound.DNSSettings = class extends CommonClass {
    constructor(
        network = 'udp',
        address = '',
        port = 53,
        rules = Outbound.DNSSettings.legacyRules('reject', [])
    ) {
        super();
        this.network = network;
        this.address = address;
        this.port = port;
        this.rules = rules;
    }

    addRule() {
        this.rules.push(Outbound.DNSSettings.rule());
    }

    delRule(index) {
        this.rules.splice(index, 1);
    }

    static rule(json = {}) {
        return {
            action: json.action || 'direct',
            qType: Array.isArray(json.qType) ? json.qType.join(',') : String(json.qType ?? ''),
            domain: Array.isArray(json.domain) ? json.domain : (json.domain ? [json.domain] : []),
            rCode: json.rCode || 0,
        };
    }

    static legacyRules(nonIPQuery, blockTypes) {
        const mode = nonIPQuery || 'reject';
        const rules = [];
        if (blockTypes.length > 0) {
            rules.push(mode === 'reject'
                ? { action: 'return', qType: blockTypes, rCode: 5 }
                : { action: 'drop', qType: blockTypes });
        }
        rules.push({ action: 'hijack', qType: [1, 28] });
        rules.push(mode === 'reject'
            ? { action: 'return', rCode: 5 }
            : mode === 'drop' ? { action: 'drop' } : { action: 'direct' });
        return rules.map(rule => Outbound.DNSSettings.rule(rule));
    }

    static fromJson(json = {}) {
        let rules;
        if (Array.isArray(json.rules)) {
            rules = json.rules.map(rule => Outbound.DNSSettings.rule(rule));
        } else {
            const blockTypes = Array.isArray(json.blockTypes) ? json.blockTypes : [];
            rules = Outbound.DNSSettings.legacyRules(json.nonIPQuery, blockTypes);
        }
        return new Outbound.DNSSettings(json.network, json.address, json.port, rules);
    }

    toJson() {
        return {
            network: this.network,
            address: this.address || undefined,
            port: this.port,
            rules: this.rules.map(rule => {
                const out = { action: rule.action };
                const qType = String(rule.qType ?? '').split(',').map(t => t.trim()).filter(Boolean)
                    .map(t => /^\d+$/.test(t) ? Number(t) : t);
                if (qType.length > 0) out.qType = qType.length === 1 ? qType[0] : qType.join(',');
                if (rule.domain?.length > 0) out.domain = rule.domain;
                if (rule.action === 'return' && rule.rCode) out.rCode = rule.rCode;
                return out;
            }),
        };
    }
};
Outbound.VmessSettings = class extends CommonClass {
    constructor(address, port, id, security) {
        super();
        this.address = address;
        this.port = port;
        this.id = id;
        this.security = ['none', 'zero', 'plain'].includes(security) ? USERS_SECURITY.AUTO : (security || USERS_SECURITY.AUTO);
    }

    static fromJson(json = {}) {
        if (Array.isArray(json.vnext) && json.vnext.length > 0) {
            const vnext = json.vnext[0] || {};
            const user = Array.isArray(vnext.users) && vnext.users.length > 0 ? vnext.users[0] : {};
            return new Outbound.VmessSettings(
                vnext.address,
                vnext.port,
                user.id,
                user.security,
            );
        }
        return new Outbound.VmessSettings(
            json.address,
            json.port,
            json.id,
            json.security,
        );
    }

    toJson() {
        return {
            address: this.address,
            port: this.port,
            id: this.id,
            security: this.security,
        };
    }
};
Outbound.VLESSSettings = class extends CommonClass {
    constructor(address, port, id, flow, encryption = 'none',reverseTag = '', reverseSniffing = new ReverseSniffing(), testpre = 0, testseed = [900, 500, 900, 256]) {
        super();
        this.address = address;
        this.port = port;
        this.id = id;
        this.flow = flow;
        this.encryption = encryption;
        this.reverseTag = reverseTag;
        this.reverseSniffing = reverseSniffing;
        this.testpre = testpre;
        this.testseed = testseed;
    }

    static fromJson(json = {}) {
        const vnext = Array.isArray(json.vnext) && json.vnext.length > 0 ? json.vnext[0] : null;
        const user = vnext ? (Array.isArray(vnext.users) && vnext.users.length > 0 ? vnext.users[0] : {}) : json;
        return new Outbound.VLESSSettings(
            vnext ? vnext.address : json.address,
            vnext ? vnext.port : json.port,
            user.id,
            user.flow,
            user.encryption,
            user.reverse?.tag,
            ReverseSniffing.fromJson(user.reverse?.sniffing || {}),
            user.testpre || 0,
            user.testseed && user.testseed.length >= 4 ? user.testseed : [900, 500, 900, 256]
        );
    }

    toJson() {
        const result = {
            address: this.address,
            port: this.port,
            id: this.id,
            flow: this.flow,
            encryption: ObjectUtil.isEmpty(this.encryption) ? 'none' : this.encryption,
        };
        if (!ObjectUtil.isEmpty(this.reverseTag)) {
            const reverseSniffing = this.reverseSniffing ? this.reverseSniffing.toJson() : {};
            const defaultReverseSniffing = new ReverseSniffing().toJson();
            result.reverse = {
                tag: this.reverseTag,
                sniffing: JSON.stringify(reverseSniffing) === JSON.stringify(defaultReverseSniffing) ? {} : reverseSniffing,
            };
        }
        // Only include Vision settings when flow is set
        if (this.flow && this.flow !== '') {
            if (this.testpre > 0) {
                result.testpre = this.testpre;
            }
            if (this.testseed && this.testseed.length >= 4) {
                result.testseed = this.testseed;
            }
        }
        return result;
    }

};
// Newer Xray-core builds accept these outbounds only in flat form. Keep
// loading the first server and its first user from configs saved in the old
// "servers" shape.
Outbound.flatServer = function (json = {}) {
    if (!Array.isArray(json.servers) || json.servers.length === 0) return json;
    const server = json.servers[0] || {};
    const user = Array.isArray(server.users) && server.users.length > 0 ? server.users[0] : {};
    return { ...user, ...server };
};
Outbound.TrojanSettings = class extends CommonClass {
    constructor(address, port, password) {
        super();
        this.address = address;
        this.port = port;
        this.password = password;
    }

    static fromJson(json = {}) {
        const server = Outbound.flatServer(json);
        return new Outbound.TrojanSettings(
            server.address,
            server.port,
            server.password,
        );
    }

    toJson() {
        return {
            address: this.address,
            port: this.port,
            password: this.password,
        };
    }
};
Outbound.ShadowsocksSettings = class extends CommonClass {
    constructor(address, port, password, method) {
        super();
        this.address = address;
        this.port = port;
        this.password = password;
        this.method = method;
    }

    static fromJson(json = {}) {
        const server = Outbound.flatServer(json);
        return new Outbound.ShadowsocksSettings(
            server.address,
            server.port,
            server.password,
            server.method,
        );
    }

    toJson() {
        return {
            address: this.address,
            port: this.port,
            password: this.password,
            method: this.method,
        };
    }
};

Outbound.SocksSettings = class extends CommonClass {
    constructor(address, port, user, pass) {
        super();
        this.address = address;
        this.port = port;
        this.user = user;
        this.pass = pass;
    }

    static fromJson(json = {}) {
        const server = Outbound.flatServer(json);
        return new Outbound.SocksSettings(
            server.address,
            server.port,
            server.user ?? '',
            server.pass ?? '',
        );
    }

    toJson() {
        return {
            address: this.address,
            port: this.port,
            user: ObjectUtil.isEmpty(this.user) ? undefined : this.user,
            pass: ObjectUtil.isEmpty(this.user) ? undefined : this.pass,
        };
    }
};
Outbound.HttpSettings = class extends CommonClass {
    constructor(address, port, user, pass, headers = []) {
        super();
        this.address = address;
        this.port = port;
        this.user = user;
        this.pass = pass;
        this.headers = headers;
    }

    addHeader(name = '', value = '') { this.headers.push({ name, value }); }
    removeHeader(index) { this.headers.splice(index, 1); }

    static fromJson(json = {}) {
        const server = Outbound.flatServer(json);
        return new Outbound.HttpSettings(
            server.address,
            server.port,
            server.user ?? '',
            server.pass ?? '',
            CommonClass.toHeaders(json.headers),
        );
    }

    toJson() {
        return {
            address: this.address,
            port: this.port,
            user: ObjectUtil.isEmpty(this.user) ? undefined : this.user,
            pass: ObjectUtil.isEmpty(this.user) ? undefined : this.pass,
            headers: CommonClass.toV2Headers(this.headers, false),
        };
    }
};

Outbound.WireguardSettings = class extends CommonClass {
    constructor(
        mtu = 1420,
        secretKey = '',
        address = [''],
        domainStrategy = '',
        reserved = '',
        peers = [new Outbound.WireguardSettings.Peer()],
        noKernelTun = false,
    ) {
        super();
        this.mtu = mtu;
        this.secretKey = secretKey;
        this.pubKey = secretKey.length > 0 ? Wireguard.generateKeypair(secretKey).publicKey : '';
        this.address = Array.isArray(address) ? address.join(',') : address;
        this.domainStrategy = domainStrategy;
        this.reserved = Array.isArray(reserved) ? reserved.join(',') : reserved;
        this.peers = peers;
        this.noKernelTun = noKernelTun;
    }

    static fromJson(json = {}) {
        return new Outbound.WireguardSettings(
            json.mtu,
            json.secretKey,
            json.address,
            json.domainStrategy,
            json.reserved,
            (json.peers || []).map(peer => Outbound.WireguardSettings.Peer.fromJson(peer)),
            json.noKernelTun,
        );
    }

    addPeer() {
        this.peers.push(new Outbound.WireguardSettings.Peer());
    }

    delPeer(index) {
        this.peers.splice(index, 1);
    }

    toJson() {
        return {
            mtu: this.mtu ?? undefined,
            secretKey: this.secretKey,
            address: this.address ? this.address.split(",").map(address => address.trim()).filter(Boolean) : [],
            reserved: this.reserved ? this.reserved.split(",").map(Number) : undefined,
            peers: Outbound.WireguardSettings.Peer.toJsonArray(this.peers),
            noKernelTun: this.noKernelTun,
        };
    }
};

Outbound.MasqueSettings = class extends CommonClass {
    constructor(
        address = '',
        port = 443,
        remoteDNS = [],
    ) {
        super();
        this.address = address;
        this.port = port;
        this.remoteDNS = Array.isArray(remoteDNS) ? remoteDNS : (remoteDNS ? remoteDNS.split(',').map(s => s.trim()).filter(Boolean) : []);
    }

    static fromJson(json = {}) {
        return new Outbound.MasqueSettings(
            json.address,
            json.port ?? 443,
            json.remoteDNS || [],
        );
    }

    toJson() {
        return {
            address: this.address,
            port: this.port ? parseInt(this.port) : 443,
            remoteDNS: this.remoteDNS && this.remoteDNS.length > 0 ? this.remoteDNS : undefined,
        };
    }
};

Outbound.WireguardSettings.Peer = class extends CommonClass {
    constructor(
        publicKey = '',
        psk = '',
        allowedIPs = ['0.0.0.0/0', '::/0'],
        endpoint = '',
        keepAlive = 0
    ) {
        super();
        this.publicKey = publicKey;
        this.psk = psk;
        this.allowedIPs = allowedIPs;
        this.endpoint = endpoint;
        this.keepAlive = keepAlive;
    }

    static fromJson(json = {}) {
        return new Outbound.WireguardSettings.Peer(
            json.publicKey,
            json.preSharedKey,
            json.allowedIPs,
            json.endpoint,
            json.keepAlive
        );
    }

    toJson() {
        return {
            publicKey: this.publicKey,
            preSharedKey: this.psk.length > 0 ? this.psk : undefined,
            allowedIPs: this.allowedIPs ? this.allowedIPs : undefined,
            endpoint: this.endpoint,
            keepAlive: this.keepAlive ?? undefined,
        };
    }
};

Outbound.HysteriaSettings = class extends CommonClass {
    constructor(address = '', port = 443, version = 2) {
        super();
        this.address = address;
        this.port = port;
        this.version = version;
    }

    static fromJson(json = {}) {
        if (Object.keys(json).length === 0) return new Outbound.HysteriaSettings();
        return new Outbound.HysteriaSettings(
            json.address,
            json.port,
            json.version
        );
    }

    toJson() {
        return {
            address: this.address,
            port: this.port,
            version: this.version
        };
    }
};
