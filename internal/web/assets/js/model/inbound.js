const Protocols = {
    VMESS: 'vmess',
    VLESS: 'vless',
    TROJAN: 'trojan',
    SHADOWSOCKS: 'shadowsocks',
    TUNNEL: 'tunnel',
    MIXED: 'mixed',
    HTTP: 'http',
    WIREGUARD: 'wireguard',
    TUN: 'tun',
    HYSTERIA: 'hysteria',
    MASQUE: 'masque',
    MTPROTO: 'mtproto',
    AMNEZIAWG: 'amneziawg',
};
Object.defineProperty(Protocols, 'Wireguard', {
    value: 'wireguard',
    enumerable: false,
    writable: true,
    configurable: true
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

const TLS_FLOW_CONTROL = {
    VISION: "xtls-rprx-vision",
    VISION_UDP443: "xtls-rprx-vision-udp443",
};

const TLS_VERSION_OPTION = {
    TLS10: "1.0",
    TLS11: "1.1",
    TLS12: "1.2",
    TLS13: "1.3",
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
    FAKEDNS_OTHERS: "fakedns+others",
};

const USAGE_OPTION = {
    ENCIPHERMENT: "encipherment",
    VERIFY: "verify",
    ISSUE: "issue",
};

const DOMAIN_STRATEGY_OPTION = {
    AS_IS: "AsIs",
    USE_IP: "UseIP",
    USE_IPV6V4: "UseIPv6v4",
    USE_IPV6: "UseIPv6",
    USE_IPV4V6: "UseIPv4v6",
    USE_IPV4: "UseIPv4",
    FORCE_IP: "ForceIP",
    FORCE_IPV6V4: "ForceIPv6v4",
    FORCE_IPV6: "ForceIPv6",
    FORCE_IPV4V6: "ForceIPv4v6",
    FORCE_IPV4: "ForceIPv4",
};

const TCP_CONGESTION_OPTION = {
    BBR: "bbr",
    CUBIC: "cubic",
    RENO: "reno",
};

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

Object.freeze(Protocols);
Object.freeze(SSMethods);
Object.freeze(TLS_FLOW_CONTROL);
Object.freeze(TLS_VERSION_OPTION);
Object.freeze(TLS_CIPHER_OPTION);
Object.freeze(UTLS_FINGERPRINT);
Object.freeze(ALPN_OPTION);
Object.freeze(SNIFFING_OPTION);
Object.freeze(USAGE_OPTION);
Object.freeze(DOMAIN_STRATEGY_OPTION);
Object.freeze(TCP_CONGESTION_OPTION);
Object.freeze(USERS_SECURITY);
Object.freeze(MODE_OPTION);

class XrayCommonClass {

    static toJsonArray(arr) {
        return arr.map(obj => obj.toJson());
    }

    static fromJson() {
        return new XrayCommonClass();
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
        return v2Headers;
    }

    toJson() {
        return this;
    }

    toString(format = true) {
        return format ? JSON.stringify(this.toJson(), null, 2) : JSON.stringify(this.toJson());
    }
}

class TcpStreamSettings extends XrayCommonClass {
    constructor(
        acceptProxyProtocol = false,
        type = 'none',
        request = new TcpStreamSettings.TcpRequest(),
        response = new TcpStreamSettings.TcpResponse(),
    ) {
        super();
        this.acceptProxyProtocol = acceptProxyProtocol;
        this.type = type;
        this.request = request;
        this.response = response;
    }

    static fromJson(json = {}) {
        let header = json.header;
        if (!header) {
            header = {};
        }
        return new TcpStreamSettings(json.acceptProxyProtocol,
            header.type,
            TcpStreamSettings.TcpRequest.fromJson(header.request),
            TcpStreamSettings.TcpResponse.fromJson(header.response),
        );
    }

    toJson() {
        return {
            acceptProxyProtocol: this.acceptProxyProtocol,
            header: {
                type: this.type,
                request: this.type === 'http' ? this.request.toJson() : undefined,
                response: this.type === 'http' ? this.response.toJson() : undefined,
            },
        };
    }
}

TcpStreamSettings.TcpRequest = class extends XrayCommonClass {
    constructor(
        version = '1.1',
        method = 'GET',
        path = ['/'],
        headers = [],
    ) {
        super();
        this.version = version;
        this.method = method;
        this.path = path.length === 0 ? ['/'] : path;
        this.headers = headers;
    }

    static fromJson(json = {}) {
        return new TcpStreamSettings.TcpRequest(
            json.version,
            json.method,
            json.path,
            XrayCommonClass.toHeaders(json.headers),
        );
    }

    addPath(path) {
        this.path.push(path);
    }

    removePath(index) {
        this.path.splice(index, 1);
    }

    addHeader(name, value) {
        this.headers.push({name: name, value: value});
    }

    removeHeader(index) {
        this.headers.splice(index, 1);
    }

    toJson() {
        return {
            version: this.version,
            method: this.method,
            path: ObjectUtil.clone(this.path),
            headers: XrayCommonClass.toV2Headers(this.headers),
        };
    }
};

TcpStreamSettings.TcpResponse = class extends XrayCommonClass {
    constructor(
        version = '1.1',
        status = '200',
        reason = 'OK',
        headers = [],
    ) {
        super();
        this.version = version;
        this.status = status;
        this.reason = reason;
        this.headers = headers;
    }

    static fromJson(json = {}) {
        return new TcpStreamSettings.TcpResponse(
            json.version,
            json.status,
            json.reason,
            XrayCommonClass.toHeaders(json.headers),
        );
    }

    addHeader(name, value) {
        this.headers.push({name: name, value: value});
    }

    removeHeader(index) {
        this.headers.splice(index, 1);
    }

    toJson() {
        return {
            version: this.version,
            status: this.status,
            reason: this.reason,
            headers: XrayCommonClass.toV2Headers(this.headers),
        };
    }
};

class KcpStreamSettings extends XrayCommonClass {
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

class WsStreamSettings extends XrayCommonClass {
    constructor(
        acceptProxyProtocol = false,
        path = '/',
        host = '',
        headers = [],
        heartbeatPeriod = 0,
    ) {
        super();
        this.acceptProxyProtocol = acceptProxyProtocol;
        this.path = path;
        this.host = host;
        this.headers = headers;
        this.heartbeatPeriod = heartbeatPeriod;
    }

    static fromJson(json = {}) {
        return new WsStreamSettings(
            json.acceptProxyProtocol,
            json.path,
            json.host,
            XrayCommonClass.toHeaders(json.headers),
            json.heartbeatPeriod,
        );
    }

    addHeader(name, value) {
        this.headers.push({name: name, value: value});
    }

    removeHeader(index) {
        this.headers.splice(index, 1);
    }

    toJson() {
        return {
            acceptProxyProtocol: this.acceptProxyProtocol,
            path: this.path,
            host: this.host,
            headers: XrayCommonClass.toV2Headers(this.headers, false),
            heartbeatPeriod: this.heartbeatPeriod,
        };
    }
}

class GrpcStreamSettings extends XrayCommonClass {
    constructor(
        serviceName = "",
        authority = "",
        multiMode = false,
        userAgent = "",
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
        return new GrpcStreamSettings(
            json.serviceName,
            json.authority,
            json.multiMode,
            json.user_agent,
            json.idle_timeout,
            json.health_check_timeout,
            json.permit_without_stream,
            json.initial_windows_size,
        );
    }

    toJson() {
        const obj = {
            serviceName: this.serviceName,
            multiMode: this.multiMode,
        };
        if (this.authority && this.authority.length > 0) {
            obj.authority = this.authority;
        }
        obj.user_agent = this.userAgent || undefined;
        obj.idle_timeout = this.idleTimeout || undefined;
        obj.health_check_timeout = this.healthCheckTimeout || undefined;
        obj.permit_without_stream = this.permitWithoutStream || undefined;
        obj.initial_windows_size = this.initialWindowsSize || undefined;
        return obj;
    }
}

class HTTPUpgradeStreamSettings extends XrayCommonClass {
    constructor(
        acceptProxyProtocol = false,
        path = '/',
        host = '',
        headers = []
    ) {
        super();
        this.acceptProxyProtocol = acceptProxyProtocol;
        this.path = path;
        this.host = host;
        this.headers = headers;
    }

    static fromJson(json = {}) {
        return new HTTPUpgradeStreamSettings(
            json.acceptProxyProtocol,
            json.path,
            json.host,
            XrayCommonClass.toHeaders(json.headers),
        );
    }

    addHeader(name, value) {
        this.headers.push({name: name, value: value});
    }

    removeHeader(index) {
        this.headers.splice(index, 1);
    }

    toJson() {
        return {
            acceptProxyProtocol: this.acceptProxyProtocol,
            path: this.path,
            host: this.host,
            headers: XrayCommonClass.toV2Headers(this.headers, false),
        };
    }
}

class xHTTPStreamSettings extends XrayCommonClass {
    constructor(
        path = '/',
        host = '',
        headers = [],
        scMaxBufferedPosts = 30,
        scMaxEachPostBytes = "1000000",
        scStreamUpServerSecs = "20-80",
        noSSEHeader = false,
        xPaddingBytes = "100-1000",
        mode = MODE_OPTION.AUTO,
        xPaddingObfsMode = false,
        xPaddingKey = '',
        xPaddingHeader = '',
        xPaddingPlacement = '',
        xPaddingMethod = '',
        uplinkHTTPMethod = '',
        sessionIDPlacement = '',
        sessionIDKey = '',
        sessionIDTable = '',
        sessionIDLength = '',
        seqPlacement = '',
        seqKey = '',
        uplinkDataPlacement = '',
        uplinkDataKey = '',
        uplinkChunkSize = 0,
        noGRPCHeader = false,
        scMinPostsIntervalMs = "30",
        h2Params = '',
    ) {
        super();
        this.path = path;
        this.host = host;
        this.headers = headers;
        this.scMaxBufferedPosts = scMaxBufferedPosts;
        this.scMaxEachPostBytes = scMaxEachPostBytes;
        this.scStreamUpServerSecs = scStreamUpServerSecs;
        this.noSSEHeader = noSSEHeader;
        this.xPaddingBytes = xPaddingBytes;
        this.mode = mode;
        this.xPaddingObfsMode = xPaddingObfsMode;
        this.xPaddingKey = xPaddingKey;
        this.xPaddingHeader = xPaddingHeader;
        this.xPaddingPlacement = xPaddingPlacement;
        this.xPaddingMethod = xPaddingMethod;
        this.uplinkHTTPMethod = uplinkHTTPMethod;
        this.sessionIDPlacement = sessionIDPlacement;
        this.sessionIDKey = sessionIDKey;
        this.sessionIDTable = sessionIDTable;
        this.sessionIDLength = sessionIDLength === undefined || sessionIDLength === null ? '' : String(sessionIDLength);
        this.seqPlacement = seqPlacement;
        this.seqKey = seqKey;
        this.uplinkDataPlacement = uplinkDataPlacement;
        this.uplinkDataKey = uplinkDataKey;
        this.uplinkChunkSize = uplinkChunkSize;
        this.noGRPCHeader = noGRPCHeader;
        this.scMinPostsIntervalMs = scMinPostsIntervalMs;
        this.h2Params = h2Params;
    }

    static normalizeSessionIDLength(value) {
        const text = String(value ?? '').trim();
        if (text === '') return undefined;
        return /^\d+$/.test(text) ? Number(text) : text;
    }

    static fromJson(json = {}) {
        let h2Params = '';
        if (json.h2Params) {
            h2Params = typeof json.h2Params === 'string' ? json.h2Params : JSON.stringify(json.h2Params, null, 2);
        }
        return new xHTTPStreamSettings(
            json.path,
            json.host,
            XrayCommonClass.toHeaders(json.headers),
            json.scMaxBufferedPosts,
            json.scMaxEachPostBytes,
            json.scStreamUpServerSecs,
            json.noSSEHeader,
            json.xPaddingBytes,
            json.mode,
            json.xPaddingObfsMode,
            json.xPaddingKey,
            json.xPaddingHeader,
            json.xPaddingPlacement,
            json.xPaddingMethod,
            json.uplinkHTTPMethod,
            json.sessionIDPlacement,
            json.sessionIDKey,
            json.sessionIDTable,
            json.sessionIDLength,
            json.seqPlacement,
            json.seqKey,
            json.uplinkDataPlacement,
            json.uplinkDataKey,
            json.uplinkChunkSize,
            json.noGRPCHeader ?? false,
            json.scMinPostsIntervalMs ?? "30",
            h2Params,
        );
    }

    addHeader(name, value) {
        this.headers.push({name: name, value: value});
    }

    removeHeader(index) {
        this.headers.splice(index, 1);
    }

    toJson() {
        let h2Params = undefined;
        if (this.h2Params) {
            try {
                h2Params = JSON.parse(this.h2Params);
            } catch (e) {
                h2Params = this.h2Params;
            }
        }
        const placement = this.uplinkDataPlacement;
        const validPlacement = placement === 'auto' || placement === 'body'
            || (this.mode === 'packet-up' && (placement === 'header' || placement === 'cookie'));
        return {
            path: this.path,
            host: this.host,
            headers: XrayCommonClass.toV2Headers(this.headers, false),
            scMaxBufferedPosts: this.scMaxBufferedPosts,
            scMaxEachPostBytes: this.scMaxEachPostBytes,
            scStreamUpServerSecs: this.scStreamUpServerSecs,
            noSSEHeader: this.noSSEHeader,
            xPaddingBytes: this.xPaddingBytes,
            mode: this.mode,
            xPaddingObfsMode: this.xPaddingObfsMode,
            xPaddingKey: this.xPaddingKey,
            xPaddingHeader: this.xPaddingHeader,
            xPaddingPlacement: this.xPaddingPlacement,
            xPaddingMethod: this.xPaddingMethod,
            uplinkHTTPMethod: this.uplinkHTTPMethod,
            sessionIDPlacement: this.sessionIDPlacement || undefined,
            sessionIDKey: this.sessionIDKey || undefined,
            sessionIDTable: this.sessionIDTable || undefined,
            sessionIDLength: xHTTPStreamSettings.normalizeSessionIDLength(this.sessionIDLength),
            seqPlacement: this.seqPlacement,
            seqKey: this.seqKey,
            uplinkDataPlacement: validPlacement ? placement : undefined,
            uplinkDataKey: this.uplinkDataKey,
            uplinkChunkSize: this.uplinkChunkSize,
            noGRPCHeader: this.noGRPCHeader,
            scMinPostsIntervalMs: this.scMinPostsIntervalMs,
            h2Params: h2Params,
        };
    }
}

class HysteriaStreamSettings extends XrayCommonClass {
    constructor(
        protocol,
        version = 2,
        auth = '',
        udpIdleTimeout = 60,
        masquerade,
    ) {
        super();
        this.protocol = protocol;
        this.version = version;
        this.auth = auth;
        this.udpIdleTimeout = udpIdleTimeout;
        this.masquerade = masquerade;
    }

    static fromJson(json = {}) {
        return new HysteriaStreamSettings(
            json.protocol,
            json.version ?? 2,
            json.auth ?? '',
            json.udpIdleTimeout ?? 60,
            json.masquerade ? HysteriaMasquerade.fromJson(json.masquerade) : undefined,
        );
    }

    toJson() {
        return {
            protocol: this.protocol,
            version: this.version,
            auth: this.auth,
            udpIdleTimeout: this.udpIdleTimeout,
            masquerade: this.masqueradeSwitch ? this.masquerade.toJson() : undefined,
        };
    }

    get masqueradeSwitch() {
        return this.masquerade != undefined;
    }

    set masqueradeSwitch(value) {
        this.masquerade = value ? new HysteriaMasquerade() : undefined;
    }
};

class MasqueStreamSettings extends XrayCommonClass {
    constructor(
        host = '',
        path = '/.well-known/masque/ip/*/*/',
        user = '',
        pass = '',
        headers = [],
    ) {
        super();
        this.host = host;
        this.path = path;
        this.user = user;
        this.pass = pass;
        this.headers = headers;
    }

    static fromJson(json = {}) {
        return new MasqueStreamSettings(
            json.host ?? '',
            json.path ?? '/.well-known/masque/ip/*/*/',
            json.user ?? '',
            json.pass ?? '',
            XrayCommonClass.toHeaders(json.headers),
        );
    }

    addHeader(name, value) {
        this.headers.push({name: name, value: value});
    }

    removeHeader(index) {
        this.headers.splice(index, 1);
    }

    toJson() {
        return {
            host: this.host ? this.host : undefined,
            path: this.path ? this.path : undefined,
            user: this.user ? this.user : undefined,
            pass: this.pass ? this.pass : undefined,
            headers: XrayCommonClass.toV2Headers(this.headers, false),
        };
    }
}

class XDriveStreamSettings extends XrayCommonClass {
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
        xmux = undefined,
        serviceTls = false,
        serviceServerName = '',
        serviceFingerprint = '',
        serviceAlpn = [],
        frontAddress = '',
        frontPort = 0,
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
        this.xmux = xmux;
        this.serviceTls = serviceTls;
        this.serviceServerName = serviceServerName;
        this.serviceFingerprint = serviceFingerprint;
        this.serviceAlpn = serviceAlpn;
        this.frontAddress = frontAddress;
        this.frontPort = frontPort;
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
            json.xmux,
            json.serviceTls ?? false,
            json.serviceServerName ?? '',
            json.serviceFingerprint ?? '',
            json.serviceAlpn ?? [],
            json.frontAddress ?? '',
            json.frontPort ?? 0,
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
        let xmux = undefined;
        if (this.xmux) {
            xmux = {};
            for (const key of ['maxConcurrency', 'maxConnections', 'cMaxReuseTimes', 'hMaxRequestTimes', 'hMaxReusableSecs', 'hKeepAlivePeriod']) {
                if (this.xmux[key] !== undefined && this.xmux[key] !== '') xmux[key] = this.xmux[key];
            }
            if (Object.keys(xmux).length === 0) xmux = undefined;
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
            xmux: xmux,
        };
    }

    streamKeys() {
        const keys = {};
        if (this.serviceTls) {
            keys.security = 'tls';
            keys.tlsSettings = {
                serverName: this.serviceServerName || undefined,
                fingerprint: this.serviceFingerprint || undefined,
                alpn: this.serviceAlpn.length > 0 ? this.serviceAlpn : undefined,
            };
        }
        if (this.frontAddress) keys.address = this.frontAddress;
        if (this.frontAddress && this.frontPort) keys.port = this.frontPort;
        return keys;
    }

    readStreamKeys(json = {}) {
        if (json.security === 'tls') {
            const tls = json.tlsSettings || {};
            this.serviceTls = true;
            this.serviceServerName = tls.serverName || '';
            this.serviceFingerprint = tls.fingerprint || '';
            this.serviceAlpn = Array.isArray(tls.alpn) ? tls.alpn : [];
        }
        this.frontAddress = json.address || '';
        this.frontPort = json.port || 0;
        return this;
    }

    get enableXmux() { return this.xmux !== undefined; }
    set enableXmux(value) { this.xmux = value ? (this.xmux || {}) : undefined; }
}

class HysteriaMasquerade extends XrayCommonClass {
    constructor(
        type = 'proxy',
        dir = '',
        url = '',
        rewriteHost = false,
        xForwarded = false,
        insecure = false,
        content = '',
        headers = [],
        statusCode = 0,
    ) {
        super();
        this.type = type;
        this.dir = dir;
        this.url = url;
        this.rewriteHost = rewriteHost;
        this.xForwarded = xForwarded;
        this.insecure = insecure;
        this.content = content;
        this.headers = headers;
        this.statusCode = statusCode;
    }

    addHeader(name, value) {
        this.headers.push({ name: name, value: value });
    }

    removeHeader(index) {
        this.headers.splice(index, 1);
    }

    static fromJson(json = {}) {
        return new HysteriaMasquerade(
            json.type,
            json.dir,
            json.url,
            json.rewriteHost,
            json.xForwarded ?? false,
            json.insecure,
            json.content,
            XrayCommonClass.toHeaders(json.headers),
            json.statusCode,
        );
    }

    toJson() {
        return {
            type: this.type,
            dir: this.dir,
            url: this.url,
            rewriteHost: this.rewriteHost,
            xForwarded: this.xForwarded,
            insecure: this.insecure,
            content: this.content,
            headers: XrayCommonClass.toV2Headers(this.headers, false),
            statusCode: this.statusCode,
        };
    }
};

class TlsStreamSettings extends XrayCommonClass {
    constructor(
        serverName = '',
        minVersion = TLS_VERSION_OPTION.TLS12,
        maxVersion = TLS_VERSION_OPTION.TLS13,
        cipherSuites = '',
        rejectUnknownSni = false,
        enableSessionResumption = false,
        certificates = [new TlsStreamSettings.Cert()],
        alpn = [ALPN_OPTION.H2, ALPN_OPTION.HTTP1],
        echServerKeys = '',
        settings = new TlsStreamSettings.Settings(),
        useSystemCA = false
    ) {
        super();
        this.sni = serverName;
        this.minVersion = minVersion;
        this.maxVersion = maxVersion;
        this.cipherSuites = cipherSuites;
        this.rejectUnknownSni = rejectUnknownSni;
        this.enableSessionResumption = enableSessionResumption;
        this.certs = certificates;
        this.alpn = alpn;
        this.echServerKeys = echServerKeys;
        this.settings = settings;
        this.useSystemCA = useSystemCA;
    }

    static fromJson(json = {}) {
        let certs;
        if (!ObjectUtil.isEmpty(json.certificates)) {
            certs = json.certificates.map(cert => TlsStreamSettings.Cert.fromJson(cert));
        }

        const echConfigList = json.settings?.echConfigList || json.echConfigList || '';
        const fingerprint = json.settings?.fingerprint || json.fingerprint || UTLS_FINGERPRINT.UTLS_CHROME;
        const settings = new TlsStreamSettings.Settings(fingerprint, echConfigList);

        return new TlsStreamSettings(
            json.serverName,
            json.minVersion,
            json.maxVersion,
            json.cipherSuites,
            json.rejectUnknownSni,
            json.enableSessionResumption,
            certs,
            json.alpn,
            json.echServerKeys ? json.echServerKeys.trim() : '',
            settings,
            json.useSystemCA ?? false,
        );
    }

    addCert() {
        this.certs.push(new TlsStreamSettings.Cert());
    }

    removeCert(index) {
        this.certs.splice(index, 1);
    }

    toJson() {
        const echServerKeys = this.echServerKeys ? this.echServerKeys.trim() : '';
        const echConfigList = this.settings?.echConfigList ? this.settings.echConfigList.trim() : '';
        return {
            serverName: this.sni,
            minVersion: this.minVersion,
            maxVersion: this.maxVersion,
            cipherSuites: this.cipherSuites,
            rejectUnknownSni: this.rejectUnknownSni,
            enableSessionResumption: this.enableSessionResumption,
            certificates: TlsStreamSettings.toJsonArray(this.certs),
            alpn: this.alpn,
            echServerKeys: echServerKeys,
            echConfigList: echConfigList,
            settings: this.settings,
            useSystemCA: this.useSystemCA ? true : undefined,
        };
    }
}

TlsStreamSettings.Cert = class extends XrayCommonClass {
    constructor(
        useFile = true,
        certificateFile = '',
        keyFile = '',
        certificate = '',
        key = '',
        oneTimeLoading = false,
        usage = USAGE_OPTION.ENCIPHERMENT,
        buildChain = false,
        ocspStapling = 0,
    ) {
        super();
        this.useFile = useFile;
        this.certFile = certificateFile;
        this.keyFile = keyFile;
        this.cert = Array.isArray(certificate) ? certificate.join('\n') : certificate;
        this.key = Array.isArray(key) ? key.join('\n') : key;
        this.oneTimeLoading = oneTimeLoading;
        this.usage = usage;
        this.buildChain = buildChain;
        this.ocspStapling = ocspStapling;
    }

    static fromJson(json = {}) {
        const text = value => Array.isArray(value) ? value.join('\n') : (value ?? '');
        if ('certificateFile' in json || 'keyFile' in json) {
            return new TlsStreamSettings.Cert(
                true,
                json.certificateFile ?? '',
                json.keyFile ?? '', '', '',
                json.oneTimeLoading,
                json.usage,
                json.buildChain,
                json.ocspStapling || 0,
            );
        } else {
            return new TlsStreamSettings.Cert(
                false, '', '',
                text(json.certificate),
                text(json.key),
                json.oneTimeLoading,
                json.usage,
                json.buildChain,
                json.ocspStapling || 0,
            );
        }
    }

    toJson() {
        const base = {
            oneTimeLoading: this.oneTimeLoading,
            usage: this.usage,
            buildChain: this.buildChain,
            ocspStapling: this.ocspStapling > 0 ? Number(this.ocspStapling) : undefined,
        };
        if (this.useFile) {
            return {
                certificateFile: this.certFile,
                keyFile: this.keyFile || undefined,
                ...base,
            };
        } else {
            return {
                certificate: this.cert.split('\n'),
                key: this.key ? this.key.split('\n') : undefined,
                ...base,
            };
        }
    }
};

TlsStreamSettings.Settings = class extends XrayCommonClass {
    constructor(
        fingerprint = UTLS_FINGERPRINT.UTLS_CHROME,
        echConfigList = '',
    ) {
        super();
        this.fingerprint = fingerprint;
        this.echConfigList = echConfigList;
    }

    static fromJson(json = {}) {
        return new TlsStreamSettings.Settings(
            json.fingerprint,
            json.echConfigList,
        );
    }

    toJson() {
        return {
            fingerprint: this.fingerprint,
            echConfigList: this.echConfigList
        };
    }
};

class ExternalProxy extends XrayCommonClass {
    constructor(
        forceTls = 'same',
        dest = '',
        port = 443,
        remark = '',
        tlsSettings = new ExternalProxy.TlsSettings()
    ) {
        super();
        this.forceTls = forceTls;
        this.dest = dest;
        this.port = port;
        this.remark = remark;
        this.tlsSettings = tlsSettings;
    }

    static fromJson(json = {}) {
        return new ExternalProxy(
            json.forceTls || 'same',
            json.dest || '',
            json.port !== undefined ? json.port : 443,
            json.remark || '',
            ExternalProxy.TlsSettings.fromJson(json.tlsSettings)
        );
    }

    toJson() {
        return {
            forceTls: this.forceTls,
            dest: this.dest,
            port: this.port,
            remark: this.remark,
            tlsSettings: this.forceTls === 'tls' && this.tlsSettings ? this.tlsSettings.toJson() : undefined,
        };
    }
}

ExternalProxy.TlsSettings = class extends XrayCommonClass {
    constructor(
        serverName = '',
        minVersion = TLS_VERSION_OPTION.TLS12,
        maxVersion = TLS_VERSION_OPTION.TLS13,
        cipherSuites = '',
        fingerprint = UTLS_FINGERPRINT.UTLS_CHROME,
        alpn = [ALPN_OPTION.H2, ALPN_OPTION.HTTP1],
        allowInsecure = false,
        echConfigList = '',
        useSystemCA = false
    ) {
        super();
        this.serverName = serverName;
        this.minVersion = minVersion;
        this.maxVersion = maxVersion;
        this.cipherSuites = cipherSuites;
        this.fingerprint = fingerprint;
        this.alpn = alpn;
        this.allowInsecure = allowInsecure;
        this.echConfigList = echConfigList;
        this.useSystemCA = useSystemCA;
    }

    get sni() {
        return this.serverName;
    }

    set sni(val) {
        this.serverName = val;
    }

    static fromJson(json = {}) {
        return new ExternalProxy.TlsSettings(
            json.serverName || json.sni || '',
            json.minVersion || TLS_VERSION_OPTION.TLS12,
            json.maxVersion || TLS_VERSION_OPTION.TLS13,
            json.cipherSuites || '',
            json.fingerprint || json.settings?.fingerprint || UTLS_FINGERPRINT.UTLS_CHROME,
            json.alpn || [ALPN_OPTION.H2, ALPN_OPTION.HTTP1],
            json.allowInsecure ?? json.settings?.allowInsecure ?? false,
            json.echConfigList || json.settings?.echConfigList || json.ech || '',
            json.useSystemCA ?? false
        );
    }

    toJson() {
        return {
            serverName: this.serverName ? this.serverName.trim() : '',
            minVersion: this.minVersion,
            maxVersion: this.maxVersion,
            cipherSuites: this.cipherSuites,
            fingerprint: this.fingerprint,
            alpn: this.alpn,
            allowInsecure: this.allowInsecure ? true : undefined,
            echConfigList: this.echConfigList ? this.echConfigList.trim() : '',
            useSystemCA: this.useSystemCA ? true : undefined,
        };
    }
};


class RealityStreamSettings extends XrayCommonClass {
    constructor(
        show = false,
        xver = 0,
        target = undefined,
        serverNames = undefined,
        privateKey = '',
        minClientVer = '',
        maxClientVer = '',
        maxTimediff = 0,
        shortIds = RandomUtil.randomShortIds(),
        mldsa65Seed = '',
        settings = new RealityStreamSettings.Settings()
    ) {
        super();
        if (target === undefined && serverNames === undefined) {
            const picked = RealityStreamSettings.randomTarget();
            target = `${picked}:443`;
            serverNames = picked;
        }
        this.show = show;
        this.xver = xver;
        this.target = target ?? '';
        this.serverNames = Array.isArray(serverNames) ? serverNames.join(",") : (serverNames ?? '');
        this.privateKey = privateKey;
        this.minClientVer = minClientVer;
        this.maxClientVer = maxClientVer;
        this.maxTimediff = maxTimediff;
        this.shortIds = Array.isArray(shortIds) ? shortIds.join(",") : shortIds;
        this.mldsa65Seed = mldsa65Seed;
        this.settings = settings;
    }

    static fromJson(json = {}) {
        let settings;
        if (!ObjectUtil.isEmpty(json.settings)) {
            settings = new RealityStreamSettings.Settings(
                json.settings.publicKey,
                json.settings.fingerprint,
                json.settings.serverName,
                json.settings.spiderX,
                json.settings.mldsa65Verify
            );
        }
        return new RealityStreamSettings(
            json.show,
            json.xver,
            json.target || json.dest,
            json.serverNames,
            json.privateKey,
            json.minClientVer,
            json.maxClientVer,
            json.maxTimediff,
            json.shortIds,
            json.mldsa65Seed,
            settings,
        );
    }

    toJson() {
        const serverNames = Array.isArray(this.serverNames)
            ? this.serverNames
            : (this.serverNames ? this.serverNames.split(",") : []);
        const shortIds = Array.isArray(this.shortIds)
            ? this.shortIds
            : (this.shortIds ? this.shortIds.split(",") : []);
        return {
            show: this.show,
            xver: this.xver,
            target: this.target,
            dest: this.target,
            serverNames: serverNames.map(name => name.trim()),
            privateKey: this.privateKey,
            minClientVer: this.minClientVer,
            maxClientVer: this.maxClientVer,
            maxTimediff: this.maxTimediff,
            shortIds: shortIds.map(id => String(id).trim()).filter(Boolean),
            mldsa65Seed: this.mldsa65Seed,
            settings: this.settings,
        };
    }
}

RealityStreamSettings.Targets = ['www.cloudflare.com', 'www.amd.com', 'www.nvidia.com', 'www.yahoo.com', 'dl.google.com', 'www.lovelive-anime.jp'];
RealityStreamSettings.randomTarget = () =>
    RealityStreamSettings.Targets[Math.floor(Math.random() * RealityStreamSettings.Targets.length)];

RealityStreamSettings.Settings = class extends XrayCommonClass {
    constructor(
        publicKey = '',
        fingerprint = UTLS_FINGERPRINT.UTLS_CHROME,
        serverName = '',
        spiderX = '/',
        mldsa65Verify = '',
    ) {
        super();
        this.publicKey = publicKey;
        this.fingerprint = fingerprint;
        this.serverName = serverName;
        this.spiderX = spiderX;
        this.mldsa65Verify = mldsa65Verify;
    }

    static fromJson(json = {}) {
        return new RealityStreamSettings.Settings(
            json.publicKey,
            json.fingerprint,
            json.serverName,
            json.spiderX,
            json.mldsa65Verify
        );
    }

    toJson() {
        return {
            publicKey: this.publicKey,
            fingerprint: this.fingerprint,
            serverName: this.serverName,
            spiderX: this.spiderX,
            mldsa65Verify: this.mldsa65Verify
        };
    }
};

class SockoptStreamSettings extends XrayCommonClass {
    constructor(
        acceptProxyProtocol = false,
        tcpFastOpen = false,
        tcpNoDelay =false,
        mark = 0,
        tproxy = "off",
        tcpMptcp = false,
        penetrate = false,
        domainStrategy = DOMAIN_STRATEGY_OPTION.USE_IP,
        tcpMaxSeg = 1440,
        dialerProxy = "",
        tcpKeepAliveInterval = 0,
        tcpKeepAliveIdle = 300,
        tcpUserTimeout = 10000,
        tcpcongestion = TCP_CONGESTION_OPTION.BBR,
        V6Only = false,
        tcpWindowClamp = 600,
        interfaceName = "",
    ) {
        super();
        this.acceptProxyProtocol = acceptProxyProtocol;
        this.tcpFastOpen = tcpFastOpen;
        this.tcpNoDelay = tcpNoDelay;
        this.mark = mark;
        this.tproxy = tproxy;
        this.tcpMptcp = tcpMptcp;
        this.penetrate = penetrate;
        this.domainStrategy = domainStrategy;
        this.tcpMaxSeg = tcpMaxSeg;
        this.dialerProxy = dialerProxy;
        this.tcpKeepAliveInterval = tcpKeepAliveInterval;
        this.tcpKeepAliveIdle = tcpKeepAliveIdle;
        this.tcpUserTimeout = tcpUserTimeout;
        this.tcpcongestion = tcpcongestion;
        this.V6Only = V6Only;
        this.tcpWindowClamp = tcpWindowClamp;
        this.interfaceName = interfaceName;
    }

    static fromJson(json = {}) {
        if (Object.keys(json).length === 0) return undefined;
        return new SockoptStreamSettings(
            json.acceptProxyProtocol,
            json.tcpFastOpen,
            json.tcpNoDelay,
            json.mark,
            json.tproxy,
            json.tcpMptcp,
            json.penetrate,
            json.domainStrategy,
            json.tcpMaxSeg,
            json.dialerProxy,
            json.tcpKeepAliveInterval,
            json.tcpKeepAliveIdle,
            json.tcpUserTimeout,
            json.tcpcongestion,
            json.V6Only,
            json.tcpWindowClamp,
            json.interface,
        );
    }

    toJson() {
        return {
            acceptProxyProtocol: this.acceptProxyProtocol,
            tcpFastOpen: this.tcpFastOpen,
            tcpNoDelay: this.tcpNoDelay,
            mark: this.mark,
            tproxy: this.tproxy,
            tcpMptcp: this.tcpMptcp,
            penetrate: this.penetrate,
            domainStrategy: this.domainStrategy,
            tcpMaxSeg: this.tcpMaxSeg,
            dialerProxy: this.dialerProxy,
            tcpKeepAliveInterval: this.tcpKeepAliveInterval,
            tcpKeepAliveIdle: this.tcpKeepAliveIdle,
            tcpUserTimeout: this.tcpUserTimeout,
            tcpcongestion: this.tcpcongestion,
            V6Only: this.V6Only,
            tcpWindowClamp: this.tcpWindowClamp,
            interface: this.interfaceName,
        };
    }
}

class UdpMask extends XrayCommonClass {
    constructor(type = 'salamander', settings = {}) {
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
            case 'xicmp':
                return {ip: settings.ip || '', id: settings.id ?? 0};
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
            case 'mkcp-original':
            case 'header-dtls':
            case 'header-srtp':
            case 'header-utp':
            case 'header-wechat':
            case 'header-wireguard':
                return {};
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
            case 'udpHop':
                return { ports: settings.ports || '', interval: settings.interval || '' };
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
        };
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

class TcpMask extends XrayCommonClass {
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

class QuicParams extends XrayCommonClass {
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

class FinalMaskStreamSettings extends XrayCommonClass {
    constructor(tcp = [], udp = [], quicParams = undefined) {
        super();
        this.tcp = Array.isArray(tcp) ? tcp.map(mask => TcpMask.fromJson(mask)) : [];
        this.udp = Array.isArray(udp) ? udp.map(u => new UdpMask(u.type, u.settings)) : [];
        this.quicParams = quicParams;
    }

    static fromJson(json = {}) {
        const quicParams = QuicParams.hasAnyMeaningfulValue(json.quicParams)
            ? QuicParams.fromJson(json.quicParams) : undefined;
        return new FinalMaskStreamSettings(
            json.tcp || [],
            json.udp || [],
            quicParams,
        );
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

class StreamSettings extends XrayCommonClass {
    constructor(network = 'tcp',
                security = 'none',
                externalProxy = [],
                tlsSettings = new TlsStreamSettings(),
                realitySettings = new RealityStreamSettings(),
                tcpSettings = new TcpStreamSettings(),
                kcpSettings = new KcpStreamSettings(),
                wsSettings = new WsStreamSettings(),
                grpcSettings = new GrpcStreamSettings(),
                httpupgradeSettings = new HTTPUpgradeStreamSettings(),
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
        this.externalProxy = externalProxy;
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
        return this.security === "tls";
    }

    set isTls(isTls) {
        if (isTls) {
            this.security = 'tls';
        } else {
            this.security = 'none';
        }
    }

    //for Reality
    get isReality() {
        return this.security === "reality";
    }

    set isReality(isReality) {
        if (isReality) {
            this.security = 'reality';
        } else {
            this.security = 'none';
        }
    }

    get sockoptSwitch() {
        return this.sockopt != undefined;
    }

    set sockoptSwitch(value) {
        this.sockopt = value ? new SockoptStreamSettings() : undefined;
    }

    static fromJson(json = {}) {
        let externalProxy = [];
        if (Array.isArray(json.externalProxy)) {
            externalProxy = json.externalProxy.map(ep => ExternalProxy.fromJson(ep));
        }
        let network = json.network === 'splithttp' ? 'xhttp' : json.network;
        return new StreamSettings(
            network,
            json.security,
            externalProxy,
            TlsStreamSettings.fromJson(json.tlsSettings),
            RealityStreamSettings.fromJson(json.realitySettings),
            TcpStreamSettings.fromJson(json.tcpSettings),
            KcpStreamSettings.fromJson(json.kcpSettings),
            WsStreamSettings.fromJson(json.wsSettings),
            GrpcStreamSettings.fromJson(json.grpcSettings),
            HTTPUpgradeStreamSettings.fromJson(json.httpupgradeSettings),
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
        if (network === 'xdrive') {
            return {
                network: network,
                security: 'none',
                externalProxy: this.externalProxy && this.externalProxy.map(ep => ep instanceof ExternalProxy ? ep.toJson() : ep),
                xdriveSettings: this.xdrive.toJson(),
                finalmask: finalMaskEnabled ? this.finalmask.toJson() : undefined,
                sockopt: this.sockopt != undefined ? this.sockopt.toJson() : undefined,
                ...this.xdrive.streamKeys(),
            };
        }
        return {
            network: network,
            security: this.security,
            externalProxy: this.externalProxy && this.externalProxy.map(ep => ep instanceof ExternalProxy ? ep.toJson() : ep),
            tlsSettings: this.isTls ? this.tls.toJson() : undefined,
            realitySettings: this.isReality ? this.reality.toJson() : undefined,
            tcpSettings: network === 'tcp' ? this.tcp.toJson() : undefined,
            kcpSettings: network === 'kcp' ? this.kcp.toJson() : undefined,
            wsSettings: network === 'ws' ? this.ws.toJson() : undefined,
            grpcSettings: network === 'grpc' ? this.grpc.toJson() : undefined,
            httpupgradeSettings: network === 'httpupgrade' ? this.httpupgrade.toJson() : undefined,
            xhttpSettings: (network === 'xhttp' || network === 'splithttp') ? this.xhttp.toJson() : undefined,
            hysteriaSettings: network === 'hysteria' ? this.hysteria.toJson() : undefined,
            masqueSettings: network === 'masque' ? this.masque.toJson() : undefined,
            xdriveSettings: network === 'xdrive' ? this.xdrive.toJson() : undefined,
            finalmask: finalMaskEnabled ? this.finalmask.toJson(!['kcp', 'hysteria'].includes(network)) : undefined,
            sockopt: this.sockopt != undefined ? this.sockopt.toJson() : undefined,
        };
    }
}

class Sniffing extends XrayCommonClass {
    constructor(
        enabled = false,
        destOverride = ['http', 'tls', 'quic', 'fakedns'],
        metadataOnly = false,
        routeOnly = false,
        ipsExcluded = [],
        domainsExcluded = []) {
        super();
        this.enabled = enabled;
        this.destOverride = Array.isArray(destOverride) && destOverride.length > 0 ? destOverride : ['http', 'tls', 'quic', 'fakedns'];
        this.metadataOnly = metadataOnly;
        this.routeOnly = routeOnly;
        this.ipsExcluded = Array.isArray(ipsExcluded) ? ipsExcluded : [];
        this.domainsExcluded = Array.isArray(domainsExcluded) ? domainsExcluded : [];
    }

    static fromJson(json = {}) {
        let destOverride = ObjectUtil.clone(json.destOverride);
        if (ObjectUtil.isEmpty(destOverride) || ObjectUtil.isArrEmpty(destOverride) || ObjectUtil.isEmpty(destOverride[0])) {
            destOverride = ['http', 'tls', 'quic', 'fakedns'];
        }
        return new Sniffing(
            !!json.enabled,
            destOverride,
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

class Inbound extends XrayCommonClass {
    constructor(
        port = RandomUtil.randomIntRange(10000, 60000),
        listen = '',
        protocol = Protocols.VLESS,
        settings = null,
        streamSettings = new StreamSettings(),
        tag = '',
        sniffing = new Sniffing(),
        clientStats = '',
        extraPorts = '',
    ) {
        super();
        this.port = port;
        this.extraPorts = extraPorts || '';
        this.listen = listen;
        this._protocol = protocol;
        this.settings = ObjectUtil.isEmpty(settings) ? Inbound.Settings.getSettings(protocol) : settings;
        this.stream = streamSettings;
        this.tag = tag;
        this.sniffing = sniffing;
        this.clientStats = clientStats;
    }

    get clients() {
        switch (this.protocol) {
            case Protocols.VMESS:
                return this.settings.vmesses;
            case Protocols.VLESS:
                return this.settings.vlesses;
            case Protocols.TROJAN:
                return this.settings.trojans;
            case Protocols.SHADOWSOCKS:
                return this.isSSMultiUser ? this.settings.shadowsockses : null;
            case Protocols.HYSTERIA: return this.settings.hysterias;
            case Protocols.WIREGUARD: return this.settings.peers;
            case Protocols.MASQUE: return this.settings.clients;
            case Protocols.MTPROTO: return this.settings.clients;
            case Protocols.AMNEZIAWG: return this.settings.clients;
            default:
                return null;
        }
    }

    get protocol() {
        return this._protocol;
    }

    set protocol(protocol) {
        this._protocol = protocol;
        this.settings = Inbound.Settings.getSettings(protocol);
        this.stream = new StreamSettings();
        if (protocol === Protocols.TROJAN) {
            this.tls = false;
        }
        if (protocol === Protocols.HYSTERIA) {
            this.stream.network = 'hysteria';
            this.stream.security = 'tls';
        }
        if (protocol === Protocols.MASQUE) {
            this.stream.network = 'masque';
            this.stream.security = 'tls';
        }
    }

    get network() {
        return this.stream.network;
    }

    set network(network) {
        this.stream.network = network;
    }

    get isTcp() {
        return this.network === "tcp";
    }

    get isWs() {
        return this.network === "ws";
    }

    get isKcp() {
        return this.network === "kcp";
    }

    get isGrpc() {
        return this.network === "grpc";
    }

    get isHttpupgrade() {
        return this.network === "httpupgrade";
    }

    get isXHTTP() {
        return this.network === "xhttp";
    }

    get isMasque() {
        return this.network === "masque";
    }

    get isXDrive() {
        return this.network === "xdrive";
    }

    // Shadowsocks
    get method() {
        switch (this.protocol) {
            case Protocols.SHADOWSOCKS:
                return this.settings.method;
            default:
                return "";
        }
    }

    get isSSMultiUser() {
        return this.method != SSMethods.BLAKE3_CHACHA20_POLY1305;
    }

    get isSS2022() {
        return this.method.substring(0, 4) === "2022";
    }

    get serverName() {
        if (this.stream.isTls) return this.stream.tls.sni;
        if (this.stream.isReality) return this.stream.reality.serverNames;
        return "";
    }

    get host() {
        if (this.isTcp) {
            return this.getHeader(this.stream.tcp.request, 'host');
        } else if (this.isWs) {
            return this.stream.ws.host?.length > 0 ? this.stream.ws.host : this.getHeader(this.stream.ws, 'host');
        } else if (this.isHttpupgrade) {
            return this.stream.httpupgrade.host?.length > 0 ? this.stream.httpupgrade.host : this.getHeader(this.stream.httpupgrade, 'host');
        } else if (this.isXHTTP) {
            return this.stream.xhttp.host?.length > 0 ? this.stream.xhttp.host : this.getHeader(this.stream.xhttp, 'host');
        } else if (this.isMasque) {
            return this.stream.masque?.host;
        }
        return null;
    }

    get path() {
        if (this.isTcp) {
            return this.stream.tcp.request.path[0];
        } else if (this.isWs) {
            return this.stream.ws.path;
        } else if (this.isHttpupgrade) {
            return this.stream.httpupgrade.path;
        } else if (this.isXHTTP) {
            return this.stream.xhttp.path;
        } else if (this.isMasque) {
            return this.stream.masque?.path;
        }
        return null;
    }

    get serviceName() {
        return this.stream.grpc.serviceName;
    }

    static fromJson(json = {}) {
        let protocol = json.protocol;
        if (protocol === 'dokodemo-door') {
            protocol = Protocols.TUNNEL;
        }
        return new Inbound(
            json.port,
            json.listen,
            protocol,
            Inbound.Settings.fromJson(protocol, json.settings),
            StreamSettings.fromJson(json.streamSettings),
            json.tag,
            Sniffing.fromJson(json.sniffing),
            json.clientStats,
            json.extraPorts,
        );
    }

    getClientStats() {
        return this.clientStats;
    }

    getHeader(obj, name) {
        for (const header of obj.headers) {
            if (header.name.toLowerCase() === name.toLowerCase()) {
                return header.value;
            }
        }
        return "";
    }

    isExpiry(index) {
        if (!this.clients || index < 0 || index >= this.clients.length || !this.clients[index]) {
            return false;
        }
        let exp = this.clients[index].expiryTime;
        return exp > 0 ? exp < new Date().getTime() : false;
    }

    get canAddClient() {
        switch (this.protocol) {
            case Protocols.VMESS:
            case Protocols.VLESS:
            case Protocols.TROJAN:
            case Protocols.HYSTERIA:
            case Protocols.WIREGUARD:
            case Protocols.MASQUE:
            case Protocols.MTPROTO:
            case Protocols.AMNEZIAWG:
                return true;
            case Protocols.SHADOWSOCKS:
                return this.isSSMultiUser;
            default:
                return false;
        }
    }

    canEnableTls() {
        if (this.protocol === Protocols.HYSTERIA || this.protocol === Protocols.MASQUE) return true;
        if (![Protocols.VMESS, Protocols.VLESS, Protocols.TROJAN, Protocols.SHADOWSOCKS].includes(this.protocol)) return false;
        return ["tcp", "ws", "http", "grpc", "httpupgrade", "xhttp", "masque", "xdrive"].includes(this.network);
    }

    //this is used for xtls-rprx-vision
    canEnableTlsFlow() {
        if (((this.stream.security === 'tls') || (this.stream.security === 'reality')) && (this.network === "tcp")) {
            return this.protocol === Protocols.VLESS;
        }
        return false;
    }

    canEnableReality() {
        if (![Protocols.VLESS, Protocols.TROJAN].includes(this.protocol)) return false;
        return ["tcp", "http", "grpc", "xhttp"].includes(this.network);
    }

    canEnableStream() {
        return [Protocols.VMESS, Protocols.VLESS, Protocols.TROJAN, Protocols.SHADOWSOCKS, Protocols.HYSTERIA, Protocols.MASQUE].includes(this.protocol);
    }

    canEnableUdpMask() {
        return this.protocol === Protocols.WIREGUARD;
    }

    streamToJson() {
        if (this.canEnableStream() || (this.canEnableExternalProxy() && this.stream?.externalProxy?.length > 0)) {
            return this.stream.toJson();
        }
        const sockopt = this.stream?.sockopt?.toJson();
        const finalmask = this.canEnableUdpMask() && this.stream?.hasFinalMask
            ? this.stream.finalmask.toJson()
            : undefined;
        return sockopt || finalmask ? { finalmask, sockopt } : undefined;
    }

    canEnableExternalProxy() {
        return this.canEnableStream() || [Protocols.WIREGUARD, Protocols.AMNEZIAWG, Protocols.MTPROTO].includes(this.protocol);
    }

    reset() {
        this.port = RandomUtil.randomIntRange(10000, 60000);
        this.extraPorts = '';
        this.listen = '';
        this.protocol = Protocols.VMESS;
        this.settings = Inbound.Settings.getSettings(Protocols.VMESS);
        this.stream = new StreamSettings();
        this.tag = '';
        this.sniffing = new Sniffing();
    }

    genVmessLink(address = '', port = this.port, forceTls, remark = '', clientId, security, ep = null) {
        if (this.protocol !== Protocols.VMESS) {
            return '';
        }
        const tls = forceTls == 'same' ? this.stream.security : forceTls;
        let obj = {
            v: '2',
            ps: remark,
            add: address,
            port: port,
            id: clientId,
            scy: security,
            net: this.stream.network,
            tls: tls,
        };
        const network = this.stream.network;
        if (network === 'tcp') {
            const tcp = this.stream.tcp;
            obj.type = tcp.type;
            if (tcp.type === 'http') {
                const request = tcp.request;
                obj.path = request.path.join(',');
                const host = this.getHeader(request, 'host');
                if (host) obj.host = host;
            }
        } else if (network === 'kcp') {
            const kcp = this.stream.kcp;
        } else if (network === 'ws') {
            const ws = this.stream.ws;
            obj.path = ws.path;
            obj.host = ws.host?.length > 0 ? ws.host : this.getHeader(ws, 'host');
        } else if (network === 'grpc') {
            obj.path = this.stream.grpc.serviceName;
            if (this.stream.grpc.authority?.length > 0) obj.authority = this.stream.grpc.authority;
            if (this.stream.grpc.multiMode) {
                obj.type = 'multi'
            }
        } else if (network === 'httpupgrade') {
            const httpupgrade = this.stream.httpupgrade;
            obj.path = httpupgrade.path;
            obj.host = httpupgrade.host?.length > 0 ? httpupgrade.host : this.getHeader(httpupgrade, 'host');
        } else if (network === 'xhttp') {
            const xhttp = this.stream.xhttp;
            obj.path = xhttp.path;
            obj.host = xhttp.host?.length > 0 ? xhttp.host : this.getHeader(xhttp, 'host');
            obj.type = xhttp.mode;
        }

        if (tls === 'tls') {
            const epTls = (ep && (forceTls === 'tls' || ep.tlsSettings)) ? ep.tlsSettings : null;
            const sni = (epTls && !ObjectUtil.isEmpty(epTls.serverName)) ? epTls.serverName : this.stream.tls.sni;
            if (!ObjectUtil.isEmpty(sni)) {
                obj.sni = sni;
            }
            const fp = (epTls && !ObjectUtil.isEmpty(epTls.fingerprint)) ? epTls.fingerprint : this.stream.tls.settings?.fingerprint;
            if (!ObjectUtil.isEmpty(fp)) {
                obj.fp = fp;
            }
            const alpn = (epTls && epTls.alpn && epTls.alpn.length > 0) ? epTls.alpn : this.stream.tls.alpn;
            if (Array.isArray(alpn) && alpn.length > 0) {
                obj.alpn = alpn.join(',');
            } else if (typeof alpn === 'string' && alpn.length > 0) {
                obj.alpn = alpn;
            }
            const echConfig = (epTls && !ObjectUtil.isEmpty(epTls.echConfigList)) ? epTls.echConfigList : (this.stream.tls.settings?.echConfigList || this.stream.tls.echConfigList);
            if (echConfig?.length > 0) {
                obj.ech = echConfig.trim();
            }
        }

        const fm = this.getFinalMaskForShare();
        if (fm) {
            obj.fm = JSON.stringify(fm);
        }

        return 'vmess://' + base64(JSON.stringify(obj, null, 2));
    }

    // The "fm" parameter of Xray's share link standard: the whole finalmask as
    // the client needs it. Port hopping, kept here as quicParams.udpHop for
    // share links, reaches the client as the udphop mask the core expects.
    getFinalMaskForShare() {
        const includeTcp = !['kcp', 'hysteria'].includes(this.stream.network);
        const fm = this.stream.finalmask?.toJson(includeTcp);
        if (!fm) return undefined;
        if (fm.tcp) {
            fm.tcp = fm.tcp.filter(m => m && m.type !== 'filter');
            if (fm.tcp.length === 0) delete fm.tcp;
        }
        if (fm.udp) {
            fm.udp = fm.udp.filter(m => m && m.type !== 'filter');
            if (fm.udp.length === 0) delete fm.udp;
        }
        const udpHop = fm.quicParams?.udpHop;
        if (udpHop) {
            delete fm.quicParams.udpHop;
            if (Object.keys(fm.quicParams).length === 0) delete fm.quicParams;
            if (udpHop.ports) {
                const settings = { mode: 'intervalLocal,intervalRemote', remotePorts: String(udpHop.ports) };
                if (udpHop.interval) settings.interval = String(udpHop.interval);
                fm.udp = [...(fm.udp || []), { type: 'udphop', settings }]
                    .sort((a, b) => new UdpMask(a.type).order - new UdpMask(b.type).order);
            }
        }
        return Object.keys(fm).length > 0 ? fm : undefined;
    }

    genVLESSLink(address = '', port = this.port, forceTls, remark = '', clientId, flow, ep = null) {
        const settings = this.settings;
        const uuid = clientId;
        const type = this.stream.network;
        const security = forceTls == 'same' ? this.stream.security : forceTls;
        const params = new Map();
        params.set("type", this.stream.network);
        params.set("encryption", settings.encryption);
        switch (type) {
            case "tcp":
                const tcp = this.stream.tcp;
                if (tcp.type === 'http') {
                    const request = tcp.request;
                    params.set("path", request.path.join(','));
                    const index = request.headers.findIndex(header => header.name.toLowerCase() === 'host');
                    if (index >= 0) {
                        const host = request.headers[index].value;
                        params.set("host", host);
                    }
                    params.set("headerType", 'http');
                }
                break;
            case "kcp":
                const kcp = this.stream.kcp;
                break;
            case "ws":
                const ws = this.stream.ws;
                params.set("path", ws.path);
                params.set("host", ws.host?.length > 0 ? ws.host : this.getHeader(ws, 'host'));
                break;
            case "grpc":
                const grpc = this.stream.grpc;
                params.set("serviceName", grpc.serviceName);
                if (grpc.authority?.length > 0) params.set("authority", grpc.authority);
                if (grpc.multiMode) {
                    params.set("mode", "multi");
                }
                break;
            case "httpupgrade":
                const httpupgrade = this.stream.httpupgrade;
                params.set("path", httpupgrade.path);
                params.set("host", httpupgrade.host?.length > 0 ? httpupgrade.host : this.getHeader(httpupgrade, 'host'));
                break;
            case "xhttp":
                const xhttp = this.stream.xhttp;
                params.set("path", xhttp.path);
                params.set("host", xhttp.host?.length > 0 ? xhttp.host : this.getHeader(xhttp, 'host'));
                params.set("mode", xhttp.mode);
                break;
        }

        const fm = this.getFinalMaskForShare();
        if (fm) params.set("fm", JSON.stringify(fm));

        if (security === 'tls') {
            params.set("security", "tls");
            const epTls = (ep && (forceTls === 'tls' || ep.tlsSettings)) ? ep.tlsSettings : null;
            const fp = (epTls && !ObjectUtil.isEmpty(epTls.fingerprint)) ? epTls.fingerprint : (this.stream.isTls ? this.stream.tls.settings?.fingerprint : '');
            if (!ObjectUtil.isEmpty(fp)) {
                params.set("fp", fp);
            }
            const alpn = (epTls && epTls.alpn && epTls.alpn.length > 0) ? epTls.alpn : (this.stream.isTls ? this.stream.tls.alpn : []);
            if (Array.isArray(alpn) && alpn.length > 0) {
                params.set("alpn", alpn.join(','));
            } else if (typeof alpn === 'string' && alpn.length > 0) {
                params.set("alpn", alpn);
            }
            const sni = (epTls && !ObjectUtil.isEmpty(epTls.serverName)) ? epTls.serverName : (this.stream.isTls ? this.stream.tls.sni : '');
            if (!ObjectUtil.isEmpty(sni)) {
                params.set("sni", sni);
            }
            const echConfig = (epTls && !ObjectUtil.isEmpty(epTls.echConfigList)) ? epTls.echConfigList : (this.stream.isTls ? (this.stream.tls.settings?.echConfigList || this.stream.tls.echConfigList) : '');
            if (echConfig?.length > 0) {
                params.set("ech", echConfig.trim());
            }
            const allowInsecure = epTls ? epTls.allowInsecure : (this.stream.isTls ? (this.stream.tls.settings?.allowInsecure || this.stream.tls.allowInsecure) : false);
            if (allowInsecure) {
                params.set("insecure", "1");
            }
            if (type == "tcp" && !ObjectUtil.isEmpty(flow)) {
                params.set("flow", flow);
            }
        } else if (security === 'reality') {
            params.set("security", "reality");
            params.set("pbk", this.stream.reality.settings.publicKey);
            params.set("fp", this.stream.reality.settings.fingerprint);
            if (!ObjectUtil.isArrEmpty(this.stream.reality.serverNames)) {
                params.set("sni", this.stream.reality.serverNames.split(",")[0]);
            }
            if (this.stream.reality.shortIds.length > 0) {
                params.set("sid", this.stream.reality.shortIds.split(",")[0].trim());
            }
            if (!ObjectUtil.isEmpty(this.stream.reality.settings.spiderX)) {
                params.set("spx", this.stream.reality.settings.spiderX);
            }
            if (!ObjectUtil.isEmpty(this.stream.reality.settings.mldsa65Verify)) {
                params.set("pqv", this.stream.reality.settings.mldsa65Verify);
            }
            if (type == 'tcp' && !ObjectUtil.isEmpty(flow)) {
                params.set("flow", flow);
            }
        } else {
            params.set("security", "none");
        }

        if (!ObjectUtil.isEmpty(settings.encryption) && settings.encryption !== 'none') {
            params.set("encryption", settings.encryption);
        } else if (!ObjectUtil.isEmpty(settings.decryption) && settings.decryption !== 'none') {
            params.set("encryption", settings.decryption);
        } else {
            params.set("encryption", "none");
        }

        const link = `vless://${uuid}@${address}:${port}`;
        const url = new URL(link);
        for (const [key, value] of params) {
            url.searchParams.set(key, value)
        }
        url.hash = encodeURIComponent(remark);
        return this.cleanUrl(url);
    }

    cleanUrl(url) {
        return url.toString()
            .replace(/%2C/gi, ',')
            .replace(/%2F/gi, '/')
            .replace(/%3A/gi, ':')
            .replace(/%2B/gi, '+');
    }

    genSSLink(address = '', port = this.port, forceTls, remark = '', clientPassword, ep = null) {
        let settings = this.settings;
        const type = this.stream.network;
        const security = forceTls == 'same' ? this.stream.security : forceTls;
        const params = new Map();
        params.set("type", this.stream.network);
        switch (type) {
            case "tcp":
                const tcp = this.stream.tcp;
                if (tcp.type === 'http') {
                    const request = tcp.request;
                    params.set("path", request.path.join(','));
                    const index = request.headers.findIndex(header => header.name.toLowerCase() === 'host');
                    if (index >= 0) {
                        const host = request.headers[index].value;
                        params.set("host", host);
                    }
                    params.set("headerType", 'http');
                }
                break;
            case "kcp":
                const kcp = this.stream.kcp;
                break;
            case "ws":
                const ws = this.stream.ws;
                params.set("path", ws.path);
                params.set("host", ws.host?.length > 0 ? ws.host : this.getHeader(ws, 'host'));
                break;
            case "grpc":
                const grpc = this.stream.grpc;
                params.set("serviceName", grpc.serviceName);
                if (grpc.authority?.length > 0) params.set("authority", grpc.authority);
                if (grpc.multiMode) {
                    params.set("mode", "multi");
                }
                break;
            case "httpupgrade":
                const httpupgrade = this.stream.httpupgrade;
                params.set("path", httpupgrade.path);
                params.set("host", httpupgrade.host?.length > 0 ? httpupgrade.host : this.getHeader(httpupgrade, 'host'));
                break;
            case "xhttp":
                const xhttp = this.stream.xhttp;
                params.set("path", xhttp.path);
                params.set("host", xhttp.host?.length > 0 ? xhttp.host : this.getHeader(xhttp, 'host'));
                params.set("mode", xhttp.mode);
                break;
        }

        const fm = this.getFinalMaskForShare();
        if (fm) params.set("fm", JSON.stringify(fm));

        if (security === 'tls') {
            params.set("security", "tls");
            const epTls = (ep && (forceTls === 'tls' || ep.tlsSettings)) ? ep.tlsSettings : null;
            const fp = (epTls && !ObjectUtil.isEmpty(epTls.fingerprint)) ? epTls.fingerprint : (this.stream.isTls ? this.stream.tls.settings?.fingerprint : '');
            if (!ObjectUtil.isEmpty(fp)) {
                params.set("fp", fp);
            }
            const alpn = (epTls && epTls.alpn && epTls.alpn.length > 0) ? epTls.alpn : (this.stream.isTls ? this.stream.tls.alpn : []);
            if (Array.isArray(alpn) && alpn.length > 0) {
                params.set("alpn", alpn.join(','));
            } else if (typeof alpn === 'string' && alpn.length > 0) {
                params.set("alpn", alpn);
            }
            const echConfig = (epTls && !ObjectUtil.isEmpty(epTls.echConfigList)) ? epTls.echConfigList : (this.stream.isTls ? (this.stream.tls.settings?.echConfigList || this.stream.tls.echConfigList) : '');
            if (echConfig?.length > 0) {
                params.set("ech", echConfig.trim());
            }
            const sni = (epTls && !ObjectUtil.isEmpty(epTls.serverName)) ? epTls.serverName : (this.stream.isTls ? this.stream.tls.sni : '');
            if (!ObjectUtil.isEmpty(sni)) {
                params.set("sni", sni);
            }
            const allowInsecure = epTls ? epTls.allowInsecure : (this.stream.isTls ? (this.stream.tls.settings?.allowInsecure || this.stream.tls.allowInsecure) : false);
            if (allowInsecure) {
                params.set("insecure", "1");
            }
        }


        let password = new Array();
        if (this.isSS2022) {
            if (settings.password) password.push(settings.password);
            if (clientPassword) password.push(clientPassword);
        } else {
            if (clientPassword) {
                password.push(clientPassword);
            } else if (settings.password) {
                password.push(settings.password);
            }
        }
        if (password.length === 0 && settings.password) {
            password.push(settings.password);
        }

        let link = `ss://${safeBase64(settings.method + ':' + password.join(':'))}@${address}:${port}`;
        const url = new URL(link);
        for (const [key, value] of params) {
            url.searchParams.set(key, value)
        }
        url.hash = encodeURIComponent(remark);
        return this.cleanUrl(url);
    }

    genTrojanLink(address = '', port = this.port, forceTls, remark = '', clientPassword, ep = null) {
        const security = forceTls == 'same' ? this.stream.security : forceTls;
        const type = this.stream.network;
        const params = new Map();
        params.set("type", this.stream.network);
        switch (type) {
            case "tcp":
                const tcp = this.stream.tcp;
                if (tcp.type === 'http') {
                    const request = tcp.request;
                    params.set("path", request.path.join(','));
                    const index = request.headers.findIndex(header => header.name.toLowerCase() === 'host');
                    if (index >= 0) {
                        const host = request.headers[index].value;
                        params.set("host", host);
                    }
                    params.set("headerType", 'http');
                }
                break;
            case "kcp":
                const kcp = this.stream.kcp;
                break;
            case "ws":
                const ws = this.stream.ws;
                params.set("path", ws.path);
                params.set("host", ws.host?.length > 0 ? ws.host : this.getHeader(ws, 'host'));
                break;
            case "grpc":
                const grpc = this.stream.grpc;
                params.set("serviceName", grpc.serviceName);
                if (grpc.authority?.length > 0) params.set("authority", grpc.authority);
                if (grpc.multiMode) {
                    params.set("mode", "multi");
                }
                break;
            case "httpupgrade":
                const httpupgrade = this.stream.httpupgrade;
                params.set("path", httpupgrade.path);
                params.set("host", httpupgrade.host?.length > 0 ? httpupgrade.host : this.getHeader(httpupgrade, 'host'));
                break;
            case "xhttp":
                const xhttp = this.stream.xhttp;
                params.set("path", xhttp.path);
                params.set("host", xhttp.host?.length > 0 ? xhttp.host : this.getHeader(xhttp, 'host'));
                params.set("mode", xhttp.mode);
                break;
        }

        const fm = this.getFinalMaskForShare();
        if (fm) params.set("fm", JSON.stringify(fm));

        if (security === 'tls') {
            params.set("security", "tls");
            const epTls = (ep && (forceTls === 'tls' || ep.tlsSettings)) ? ep.tlsSettings : null;
            const fp = (epTls && !ObjectUtil.isEmpty(epTls.fingerprint)) ? epTls.fingerprint : (this.stream.isTls ? this.stream.tls.settings?.fingerprint : '');
            if (!ObjectUtil.isEmpty(fp)) {
                params.set("fp", fp);
            }
            const alpn = (epTls && epTls.alpn && epTls.alpn.length > 0) ? epTls.alpn : (this.stream.isTls ? this.stream.tls.alpn : []);
            if (Array.isArray(alpn) && alpn.length > 0) {
                params.set("alpn", alpn.join(','));
            } else if (typeof alpn === 'string' && alpn.length > 0) {
                params.set("alpn", alpn);
            }
            const echConfig = (epTls && !ObjectUtil.isEmpty(epTls.echConfigList)) ? epTls.echConfigList : (this.stream.isTls ? (this.stream.tls.settings?.echConfigList || this.stream.tls.echConfigList) : '');
            if (echConfig?.length > 0) {
                params.set("ech", echConfig.trim());
            }
            const sni = (epTls && !ObjectUtil.isEmpty(epTls.serverName)) ? epTls.serverName : (this.stream.isTls ? this.stream.tls.sni : '');
            if (!ObjectUtil.isEmpty(sni)) {
                params.set("sni", sni);
            }
            const allowInsecure = epTls ? epTls.allowInsecure : (this.stream.isTls ? (this.stream.tls.settings?.allowInsecure || this.stream.tls.allowInsecure) : false);
            if (allowInsecure) {
                params.set("insecure", "1");
            }
        } else if (security === 'reality') {
            params.set("security", "reality");
            params.set("pbk", this.stream.reality.settings.publicKey);
            params.set("fp", this.stream.reality.settings.fingerprint);
            if (!ObjectUtil.isArrEmpty(this.stream.reality.serverNames)) {
                params.set("sni", this.stream.reality.serverNames.split(",")[0]);
            }
            if (this.stream.reality.shortIds.length > 0) {
                params.set("sid", this.stream.reality.shortIds.split(",")[0].trim());
            }
            if (!ObjectUtil.isEmpty(this.stream.reality.settings.spiderX)) {
                params.set("spx", this.stream.reality.settings.spiderX);
            }
            if (!ObjectUtil.isEmpty(this.stream.reality.settings.mldsa65Verify)) {
                params.set("pqv", this.stream.reality.settings.mldsa65Verify);
            }
        } else {
            params.set("security", "none");
        }

        const link = `trojan://${clientPassword}@${address}:${port}`;
        const url = new URL(link);
        for (const [key, value] of params) {
            url.searchParams.set(key, value)
        }
        url.hash = encodeURIComponent(remark);
        return this.cleanUrl(url);
    }

    genHysteriaLink(address = '', port = this.port, remark = '', clientAuth, ep = null) {
        const protocol = this.settings.version === 2 ? "hysteria2" : "hysteria";
        const auth = (clientAuth && clientAuth.length > 0) ? clientAuth : (this.stream.hysteria?.auth || '');
        const link = `${protocol}://${auth}@${address}:${port}`;

        const params = new Map();
        params.set("security", "tls");
        const epTls = (ep && (ep.forceTls === 'tls' || ep.tlsSettings)) ? ep.tlsSettings : null;
        const fp = (epTls && !ObjectUtil.isEmpty(epTls.fingerprint)) ? epTls.fingerprint : this.stream.tls.settings?.fingerprint;
        if (!ObjectUtil.isEmpty(fp)) params.set("fp", fp);
        const alpn = (epTls && epTls.alpn && epTls.alpn.length > 0) ? epTls.alpn : this.stream.tls.alpn;
        if (Array.isArray(alpn) && alpn.length > 0) params.set("alpn", alpn.join(','));
        else if (typeof alpn === 'string' && alpn.length > 0) params.set("alpn", alpn);
        const allowInsecure = epTls ? epTls.allowInsecure : (this.stream.tls.settings?.allowInsecure || this.stream.tls.allowInsecure);
        if (allowInsecure) params.set("insecure", "1");
        const echConfig = (epTls && !ObjectUtil.isEmpty(epTls.echConfigList)) ? epTls.echConfigList : (this.stream.tls.settings?.echConfigList || this.stream.tls.echConfigList);
        if (echConfig?.length > 0) params.set("ech", echConfig.trim());
        const sni = (epTls && !ObjectUtil.isEmpty(epTls.serverName)) ? epTls.serverName : this.stream.tls.sni;
        if (!ObjectUtil.isEmpty(sni)) params.set("sni", sni);

        // Obfuscation and udpHop from FinalMask UDP masks or quicParams
        if (this.stream.finalmask && Array.isArray(this.stream.finalmask.udp)) {
            for (const mask of this.stream.finalmask.udp) {
                if (mask.type === 'salamander' && mask.settings?.password) {
                    params.set("obfs", "salamander");
                    params.set("obfs-password", mask.settings.password);
                }
                const maskType = mask.type ? mask.type.toLowerCase() : '';
                if (maskType === 'udphop') {
                    const ports = mask.settings?.ports || mask.settings?.remotePorts;
                    if (ports) params.set("mport", ports);
                }
            }
        }
        if (!params.has("mport") && this.stream.finalmask?.quicParams?.udpHopPorts) {
            params.set("mport", this.stream.finalmask.quicParams.udpHopPorts);
        }
        if (!params.has("mport") && this.stream.hysteria?.udphopPort) {
            params.set("mport", this.stream.hysteria.udphopPort);
        }

        const fm = this.getFinalMaskForShare();
        if (fm) params.set("fm", JSON.stringify(fm));

        const url = new URL(link);
        for (const [key, value] of params) {
            url.searchParams.set(key, value);
        }
        url.hash = encodeURIComponent(remark);
        return this.cleanUrl(url);
    }

    getWireguardLink(address, port, remark, peerId) {
        let peer = this.settings.peers[peerId];
        let privKey = peer.privateKey || peer.password || '';
        let allowedIp = (peer.allowedIPs && peer.allowedIPs.length > 0) ? peer.allowedIPs.join(', ') : '10.0.0.2/32';
        let pubKey = this.settings.pubKey || '';
        if (!pubKey && this.settings.secretKey) {
            try {
                pubKey = Wireguard.generateKeypair(this.settings.secretKey).publicKey;
            } catch (e) {}
        }
        let txt = `[Interface]\n`
        txt += `PrivateKey = ${privKey}\n`
        txt += `Address = ${allowedIp}\n`
        txt += `DNS = 1.1.1.1, 1.0.0.1\n`
        if (this.settings.mtu) {
            txt += `MTU = ${this.settings.mtu}\n`
        }
        txt += `\n# ${remark}\n`
        txt += `[Peer]\n`
        txt += `PublicKey = ${pubKey}\n`
        txt += `AllowedIPs = 0.0.0.0/0, ::/0\n`
        txt += `Endpoint = ${address}:${port}\n`;
        let psk = peer.preSharedKey || peer.psk || '';
        if (psk) {
            txt += `PresharedKey = ${psk}\n`;
        }
        if (peer.keepAlive) {
            txt += `PersistentKeepalive = ${peer.keepAlive}\n`;
        }
        if (Array.isArray(this.settings.reserved) && this.settings.reserved.length > 0) {
            txt += `Reserved = ${this.settings.reserved.join(', ')}\n`;
        }
        return txt;
    }

    genWireguardClientLink(address, port, remark, client) {
        if (!client) return '';
        const isValid = (k) => typeof Wireguard !== 'undefined' && typeof Wireguard.isValidKey === 'function' ? Wireguard.isValidKey(k) : (k && typeof k === 'string' && k.length === 44 && k.endsWith('='));
        let privKey = isValid(client.privateKey) ? client.privateKey : (isValid(client.password) ? client.password : '');
        if (!privKey && typeof Wireguard !== 'undefined' && typeof Wireguard.generateKeypair === 'function') {
            privKey = Wireguard.generateKeypair().privateKey;
        }
        let allowedIp = (client.allowedIPs && client.allowedIPs.length > 0) ? client.allowedIPs.join(', ') : '10.0.0.2/32';
        let pubKey = this.settings ? (this.settings.pubKey || this.settings.publicKey || '') : '';
        if (!isValid(pubKey) && this.settings && (this.settings.secretKey || this.settings.privateKey)) {
            try {
                pubKey = Wireguard.generateKeypair(this.settings.secretKey || this.settings.privateKey).publicKey;
            } catch (e) {}
        }
        let txt = `[Interface]\n`;
        txt += `PrivateKey = ${privKey}\n`;
        txt += `Address = ${allowedIp}\n`;
        txt += `DNS = 1.1.1.1, 1.0.0.1\n`;
        if (this.settings && this.settings.mtu) {
            txt += `MTU = ${this.settings.mtu}\n`;
        }
        txt += `\n# ${remark}\n`;
        txt += `[Peer]\n`;
        txt += `PublicKey = ${pubKey}\n`;
        txt += `AllowedIPs = 0.0.0.0/0, ::/0\n`;
        txt += `Endpoint = ${address}:${port}\n`;
        let psk = (client.preSharedKey || client.psk || '').trim();
        if (psk && isValid(psk)) {
            txt += `PresharedKey = ${psk}\n`;
        }
        if (client.keepAlive) {
            txt += `PersistentKeepalive = ${client.keepAlive}\n`;
        }
        if (this.settings && Array.isArray(this.settings.reserved) && this.settings.reserved.length > 0) {
            txt += `Reserved = ${this.settings.reserved.join(', ')}\n`;
        }
        return txt;
    }

    genWireguardUrl(address = '', port = this.port, remark = '', client) {
        if (!client) return '';
        const isValid = (k) => typeof Wireguard !== 'undefined' && typeof Wireguard.isValidKey === 'function' ? Wireguard.isValidKey(k) : (k && typeof k === 'string' && k.length === 44 && k.endsWith('='));
        let privKey = isValid(client.privateKey) ? client.privateKey : (isValid(client.password) ? client.password : '');
        if (!privKey && typeof Wireguard !== 'undefined' && typeof Wireguard.generateKeypair === 'function') {
            privKey = Wireguard.generateKeypair().privateKey;
        }
        let allowedIp = (client.allowedIPs && client.allowedIPs.length > 0) ? client.allowedIPs.join(',') : '10.0.0.2/32';
        let pubKey = this.settings ? (this.settings.pubKey || this.settings.publicKey || '') : '';
        if (!isValid(pubKey) && this.settings && (this.settings.secretKey || this.settings.privateKey)) {
            try {
                pubKey = Wireguard.generateKeypair(this.settings.secretKey || this.settings.privateKey).publicKey;
            } catch (e) {}
        }
        let mtu = (this.settings && this.settings.mtu) ? this.settings.mtu : 1420;

        const params = new URLSearchParams();
        if (pubKey) {
            params.set('publickey', pubKey);
            params.set('pubkey', pubKey);
            params.set('peer_public_key', pubKey);
            params.set('peer_pubkey', pubKey);
            params.set('public_key', pubKey);
        }
        if (privKey) {
            params.set('privatekey', privKey);
            params.set('private_key', privKey);
        }
        params.set('address', allowedIp);
        params.set('ip', allowedIp);
        params.set('dns', '1.1.1.1,1.0.0.1');
        params.set('mtu', mtu.toString());
        params.set('allowed_ips', '0.0.0.0/0,::/0');
        params.set('allowedips', '0.0.0.0/0,::/0');
        let psk = (client.preSharedKey || client.psk || '').trim();
        if (psk && isValid(psk)) {
            params.set('presharedkey', psk);
            params.set('psk', psk);
            params.set('preshared_key', psk);
            params.set('pre_shared_key', psk);
        }
        if (client.keepAlive) {
            params.set('keepalive', client.keepAlive.toString());
            params.set('persistentkeepalive', client.keepAlive.toString());
            params.set('persistent_keepalive', client.keepAlive.toString());
        }
        let reservedStr = '0,0,0';
        if (this.settings && Array.isArray(this.settings.reserved) && this.settings.reserved.length > 0) {
            reservedStr = this.settings.reserved.join(',');
        } else if (this.settings && typeof this.settings.reserved === 'string' && this.settings.reserved.trim().length > 0) {
            reservedStr = this.settings.reserved.trim();
        } else if (client.reserved && Array.isArray(client.reserved) && client.reserved.length > 0) {
            reservedStr = client.reserved.join(',');
        }
        params.set('reserved', reservedStr);

        let userPart = privKey ? `${encodeURIComponent(privKey)}@` : '';
        let link = `wireguard://${userPart}${address}:${port}?${params.toString()}`;
        if (remark) {
            link += `#${encodeURIComponent(remark)}`;
        }
        return link;
    }

    genLink(address = '', port = this.port, forceTls = 'same', remark = '', client, ep = null) {
        if (!client) {
            return '';
        }
        switch (this.protocol) {
            case Protocols.VMESS:
                return this.genVmessLink(address, port, forceTls, remark, client.id, client.security, ep);
            case Protocols.VLESS:
                return this.genVLESSLink(address, port, forceTls, remark, client.id, client.flow, ep);
            case Protocols.SHADOWSOCKS:
                return this.genSSLink(address, port, forceTls, remark, this.isSSMultiUser ? client.password : '', ep);
            case Protocols.TROJAN:
                return this.genTrojanLink(address, port, forceTls, remark, client.password, ep);
            case Protocols.HYSTERIA:
                return this.genHysteriaLink(address, port, remark, client.auth && client.auth.length > 0 ? client.auth : this.stream.hysteria.auth, ep);
            case Protocols.WIREGUARD:
                return this.genWireguardClientLink(address, port, remark, client);
            case Protocols.MASQUE:
                return this.genMasqueLink(address, port, remark, client.password || client.pass || client.id, ep);
            case Protocols.MTPROTO:
                return this.genMtprotoClientLink(address, port, remark, client);
            case Protocols.AMNEZIAWG:
                return this.genAmneziawgClientLink(address, port, remark, client);
            default:
                return '';
        }
    }

    genMtprotoClientLink(address = '', port = this.port, remark = '', client) {
        const isValid = (s) => {
            if (typeof RandomUtil !== 'undefined' && typeof RandomUtil.isValidMtprotoSecret === 'function') {
                return RandomUtil.isValidMtprotoSecret(s);
            }
            return !!(s && typeof s === 'string' && (s.startsWith('ee') || s.startsWith('dd') || s.length >= 32));
        };
        let secret = client ? (client.secret || '') : '';
        if (!isValid(secret)) {
            if (client && isValid(client.password)) {
                secret = client.password;
            } else if (client && isValid(client.id)) {
                secret = client.id;
            } else if (typeof RandomUtil !== 'undefined' && typeof RandomUtil.randomMtprotoSecret === 'function') {
                secret = RandomUtil.randomMtprotoSecret();
            } else {
                return '';
            }
        }
        let link = `tg://proxy?server=${address}&port=${port}&secret=${encodeURIComponent(secret)}`;
        if (remark) link += `#${encodeURIComponent(remark)}`;
        return link;
    }

    genAmneziawgClientConf(address = '', port = this.port, remark = '', client) {
        if (!client) return '';
        const s = this.settings?.server || {};
        const allowedIP = (client.allowedIPs && client.allowedIPs.length > 0) ? client.allowedIPs.join(', ') : '10.8.1.2/32';
        const dns = s.primaryDns ? (s.secondaryDns ? `${s.primaryDns}, ${s.secondaryDns}` : s.primaryDns) : '1.1.1.1, 1.0.0.1';
        const mtu = s.mtu || 1420;
        const isValid = (k) => typeof Wireguard !== 'undefined' && typeof Wireguard.isValidKey === 'function' ? Wireguard.isValidKey(k) : (k && typeof k === 'string' && k.length === 44 && k.endsWith('='));
        let privKey = isValid(client.privateKey) ? client.privateKey : (isValid(client.password) ? client.password : '');
        if (!privKey && typeof Wireguard !== 'undefined' && typeof Wireguard.generateKeypair === 'function') {
            privKey = Wireguard.generateKeypair().privateKey;
        }

        let conf = `[Interface]\nAddress = ${allowedIP}\nPrivateKey = ${privKey}\nDNS = ${dns}\nMTU = ${mtu}\n`;
        if (s.jc) conf += `Jc = ${s.jc}\n`;
        if (s.jmin) conf += `Jmin = ${s.jmin}\n`;
        if (s.jmax) conf += `Jmax = ${s.jmax}\n`;
        if (s.s1) conf += `S1 = ${s.s1}\n`;
        if (s.s2) conf += `S2 = ${s.s2}\n`;
        if (s.s3) conf += `S3 = ${s.s3}\n`;
        if (s.s4) conf += `S4 = ${s.s4}\n`;
        if (s.h1) conf += `H1 = ${s.h1}\n`;
        if (s.h2) conf += `H2 = ${s.h2}\n`;
        if (s.h3) conf += `H3 = ${s.h3}\n`;
        if (s.h4) conf += `H4 = ${s.h4}\n`;
        if (s.i1) conf += `I1 = ${s.i1}\n`;
        if (s.i2) conf += `I2 = ${s.i2}\n`;
        if (s.i3) conf += `I3 = ${s.i3}\n`;
        if (s.i4) conf += `I4 = ${s.i4}\n`;
        if (s.i5) conf += `I5 = ${s.i5}\n`;
        if (s.headerProtectionKey) conf += `HeaderProtectionKey = ${s.headerProtectionKey}\n`;
        if (s.contentPaddingAddition) conf += `ContentPaddingAddition = ${s.contentPaddingAddition}\n`;
        if (s.rekeyAfterTime) conf += `RekeyAfterTime = ${s.rekeyAfterTime}\n`;
        if (s.rekeyTimeout) conf += `RekeyTimeout = ${s.rekeyTimeout}\n`;
        if (s.rejectAfterTime) conf += `RejectAfterTime = ${s.rejectAfterTime}\n`;
        if (s.keepaliveTimeout) conf += `KeepaliveTimeout = ${s.keepaliveTimeout}\n`;
        if (s.maxHandshakeAttempts) conf += `MaxHandshakeAttempts = ${s.maxHandshakeAttempts}\n`;
        if (s.randomTrailers === true || s.randomTrailers === 'true' || s.randomTrailers === 'on') conf += `RandomTrailers = on\n`;
        if (s.disableCookies === true || s.disableCookies === 'true' || s.disableCookies === 'on') conf += `DisableCookies = on\n`;

        if (remark) {
            conf += `\n# ${remark}\n`;
        } else {
            conf += `\n`;
        }
        let serverPub = s.publicKey || '';
        if (!isValid(serverPub) && s.privateKey && typeof Wireguard !== 'undefined' && typeof Wireguard.generateKeypair === 'function') {
            try {
                serverPub = Wireguard.generateKeypair(s.privateKey).publicKey;
            } catch (e) {}
        }
        conf += `[Peer]\nPublicKey = ${serverPub}\n`;
        let psk = client.preSharedKey || client.psk;
        if (psk && isValid(psk)) conf += `PresharedKey = ${psk}\n`;
        conf += `Endpoint = ${address}:${port}\nAllowedIPs = 0.0.0.0/0, ::/0\nPersistentKeepalive = 25\n`;
        return conf;
    }

    genAmneziawgClientLink(address = '', port = this.port, remark = '', client) {
        const conf = this.genAmneziawgClientConf(address, port, remark, client);
        if (!conf) return '';
        const b64 = safeBase64(conf);
        let link = `vpn://${b64}`;
        if (remark) {
            link += `#${encodeURIComponent(remark)}`;
        }
        return link;
    }

    genMasqueLink(address = '', port = this.port, remark = '', clientPass, ep = null) {
        const params = new Map();
        params.set("type", "masque");
        if (this.stream.masque?.host) {
            params.set("host", this.stream.masque.host);
        }
        if (this.stream.masque?.path) {
            params.set("path", this.stream.masque.path);
        }
        const forceTls = ep ? ep.forceTls : 'same';
        const isTls = forceTls === 'tls' || (forceTls === 'same' && this.stream.isTls);
        if (isTls) {
            params.set("security", "tls");
            const epTls = (ep && (forceTls === 'tls' || ep.tlsSettings)) ? ep.tlsSettings : null;
            const sni = (epTls && !ObjectUtil.isEmpty(epTls.serverName)) ? epTls.serverName : this.stream.tls?.sni;
            if (sni) {
                params.set("sni", sni);
            }
            const alpn = (epTls && epTls.alpn && epTls.alpn.length > 0) ? epTls.alpn : this.stream.tls?.alpn;
            if (alpn) {
                params.set("alpn", Array.isArray(alpn) ? alpn.join(',') : alpn);
            }
        }
        const fm = this.getFinalMaskForShare();
        if (fm) {
            params.set("fm", JSON.stringify(fm));
        }

        const link = `masque://${encodeURIComponent(clientPass)}@${address}:${port}`;
        const url = new URL(link);
        for (const [key, value] of params) {
            url.searchParams.set(key, value);
        }
        url.hash = encodeURIComponent(remark);
        return url.toString();
    }

    genAllLinks(remark = '', remarkModel = '-ieo', client) {
        if (!client) {
            return [];
        }
        let result = [];
        let email = client ? client.email : '';
        let addr = !ObjectUtil.isEmpty(this.listen) && this.listen !== "0.0.0.0" && this.listen !== "::" ? this.listen : (this._nodeAddress || location.hostname);
        let port = this.port;
        const separationChar = remarkModel.charAt(0);
        const orderChars = remarkModel.slice(1);
        let orders = {
            'i': remark,
            'e': email,
            'o': '',
        };
        if (ObjectUtil.isArrEmpty(this.stream.externalProxy)) {
            let r = orderChars.split('').map(char => orders[char]).filter(x => x.length > 0).join(separationChar);
            let linkVal = this.genLink(addr, port, 'same', r, client);
            let urlVal = linkVal;
            if (this.protocol === Protocols.WIREGUARD) {
                urlVal = this.genWireguardUrl(addr, port, r, client);
            } else if (this.protocol === Protocols.AMNEZIAWG) {
                urlVal = this.genAmneziawgClientLink(addr, port, r, client);
                linkVal = this.genAmneziawgClientConf(addr, port, r, client);
            }
            result.push({
                remark: r,
                link: linkVal,
                url: urlVal,
                conf: (this.protocol === Protocols.AMNEZIAWG) ? this.genAmneziawgClientConf(addr, port, r, client) : (this.protocol === Protocols.WIREGUARD ? this.genWireguardClientLink(addr, port, r, client) : undefined),
                dest: addr,
                port: port,
            });
        } else {
            this.stream.externalProxy.forEach((ep) => {
                orders['o'] = ep.remark;
                let r = orderChars.split('').map(char => orders[char]).filter(x => x.length > 0).join(separationChar);
                let epDest = ep.dest || addr;
                let epPort = ep.port || port;
                let linkVal = this.genLink(epDest, epPort, ep.forceTls, r, client, ep);
                let urlVal = linkVal;
                if (this.protocol === Protocols.WIREGUARD) {
                    urlVal = this.genWireguardUrl(epDest, epPort, r, client);
                } else if (this.protocol === Protocols.AMNEZIAWG) {
                    urlVal = this.genAmneziawgClientLink(epDest, epPort, r, client);
                    linkVal = this.genAmneziawgClientConf(epDest, epPort, r, client);
                }
                result.push({
                    remark: r,
                    link: linkVal,
                    url: urlVal,
                    conf: (this.protocol === Protocols.AMNEZIAWG) ? this.genAmneziawgClientConf(epDest, epPort, r, client) : (this.protocol === Protocols.WIREGUARD ? this.genWireguardClientLink(epDest, epPort, r, client) : undefined),
                    dest: epDest,
                    port: epPort,
                });
            });
        }
        return result;
    }

    genInboundLinks(remark = '', remarkModel = '-ieo') {
        let addr = !ObjectUtil.isEmpty(this.listen) && this.listen !== "0.0.0.0" && this.listen !== "::" ? this.listen : (this._nodeAddress || location.hostname);
        if (this.clients && this.clients.length > 0) {
            let links = [];
            this.clients.forEach((client) => {
                this.genAllLinks(remark, remarkModel, client).forEach(l => {
                    const linkVal = ([Protocols.WIREGUARD, Protocols.AMNEZIAWG, Protocols.MTPROTO].includes(this.protocol) && l.url) ? l.url : l.link;
                    links.push(linkVal);
                });
            });
            return links.join('\r\n');
        } else {
            if (this.protocol == Protocols.SHADOWSOCKS && !this.isSSMultiUser) return this.genSSLink(addr, this.port, 'same', remark);
            if (this.protocol == Protocols.WIREGUARD && this.settings && Array.isArray(this.settings.peers)) {
                let links = [];
                let endpoints = [{ dest: addr, port: this.port, remark: '' }];
                if (!ObjectUtil.isArrEmpty(this.stream?.externalProxy)) {
                    endpoints = this.stream.externalProxy.map(ep => ({
                        dest: ep.dest || addr,
                        port: ep.port || this.port,
                        remark: ep.remark || '',
                    }));
                }
                this.settings.peers.forEach((p, index) => {
                    endpoints.forEach(ep => {
                        let r = remark + remarkModel.charAt(0) + (index + 1);
                        if (ep.remark) r += '-' + ep.remark;
                        links.push(this.getWireguardLink(ep.dest, ep.port, r, index));
                    });
                });
                return links.join('\r\n');
            }
            return '';
        }
    }

    toJson() {
        const streamSettings = this.streamToJson();
        const settings = this.settings instanceof XrayCommonClass ? this.settings.toJson() : this.settings;
        if (this.protocol === Protocols.VLESS && !this.canEnableTlsFlow() && Array.isArray(settings?.clients)) {
            settings.clients.forEach(client => { if (client) client.flow = ''; });
        }
        return {
            port: this.port,
            extraPorts: this.extraPorts || undefined,
            listen: this.listen,
            protocol: this.protocol,
            settings: settings,
            streamSettings: streamSettings,
            tag: this.tag,
            sniffing: this.sniffing.toJson(),
            clientStats: this.clientStats
        };
    }
}

Inbound.Settings = class extends XrayCommonClass {
    constructor(protocol) {
        super();
        this.protocol = protocol;
    }

    static getSettings(protocol) {
        switch (protocol) {
            case Protocols.VMESS:
                return new Inbound.VmessSettings(protocol);
            case Protocols.VLESS:
                return new Inbound.VLESSSettings(protocol);
            case Protocols.TROJAN:
                return new Inbound.TrojanSettings(protocol);
            case Protocols.SHADOWSOCKS:
                return new Inbound.ShadowsocksSettings(protocol);
            case Protocols.TUNNEL:
                return new Inbound.TunnelSettings(protocol);
            case Protocols.MIXED:
                return new Inbound.MixedSettings(protocol);
            case Protocols.HTTP:
                return new Inbound.HttpSettings(protocol);
            case Protocols.WIREGUARD:
                return new Inbound.WireguardSettings(protocol);
            case Protocols.TUN:
                return new Inbound.TunSettings(protocol);
            case Protocols.HYSTERIA: return new Inbound.HysteriaSettings(protocol);
            case Protocols.MASQUE: return new Inbound.MasqueSettings(protocol);
            case Protocols.MTPROTO: return new Inbound.MtprotoSettings(protocol);
            case Protocols.AMNEZIAWG: return new Inbound.AmneziawgSettings(protocol);
            default:
                return null;
        }
    }

    static fromJson(protocol, json) {
        switch (protocol) {
            case Protocols.VMESS:
                return Inbound.VmessSettings.fromJson(json);
            case Protocols.VLESS:
                return Inbound.VLESSSettings.fromJson(json);
            case Protocols.TROJAN:
                return Inbound.TrojanSettings.fromJson(json);
            case Protocols.SHADOWSOCKS:
                return Inbound.ShadowsocksSettings.fromJson(json);
            case Protocols.TUNNEL:
            case 'dokodemo-door':
                return Inbound.TunnelSettings.fromJson(json);
            case Protocols.MIXED:
                return Inbound.MixedSettings.fromJson(json);
            case Protocols.HTTP:
                return Inbound.HttpSettings.fromJson(json);
            case Protocols.WIREGUARD:
                return Inbound.WireguardSettings.fromJson(json);
            case Protocols.TUN:
                return Inbound.TunSettings.fromJson(json);
            case Protocols.HYSTERIA: return Inbound.HysteriaSettings.fromJson(json);
            case Protocols.MASQUE: return Inbound.MasqueSettings.fromJson(json);
            case Protocols.MTPROTO: return Inbound.MtprotoSettings.fromJson(json);
            case Protocols.AMNEZIAWG: return Inbound.AmneziawgSettings.fromJson(json);
            default:
                return null;
        }
    }

    toJson() {
        return {};
    }
};

Inbound.ClientBase = class extends XrayCommonClass {
    constructor(
        email = RandomUtil.randomLowerAndNum(8),
        limitIp = 0,
        totalGB = 0,
        expiryTime = 0,
        enable = true,
        tgId = 0,
        subId = RandomUtil.randomLowerAndNum(16),
        comment = '',
        reset = 0
    ) {
        super();
        this.email = email;
        this.limitIp = limitIp;
        this.totalGB = totalGB;
        this.expiryTime = expiryTime;
        this.enable = enable;
        this.tgId = tgId;
        this.subId = subId;
        this.comment = comment;
        this.reset = reset;
    }

    get _expiryTime() {
        if (this.expiryTime === 0 || this.expiryTime === '') {
            return null;
        }
        if (this.expiryTime < 0) {
            return this.expiryTime / -86400000;
        }
        return moment(this.expiryTime);
    }

    set _expiryTime(t) {
        if (t == null || t === '') {
            this.expiryTime = 0;
        } else {
            this.expiryTime = t.valueOf();
        }
    }

    get _totalGB() {
        return (this.totalGB && this.totalGB > 0) ? toFixed(this.totalGB / ONE_GB, 2) : 0;
    }

    set _totalGB(gb) {
        const num = Number(gb);
        this.totalGB = (!isNaN(num) && num > 0) ? Math.round(num * ONE_GB) : 0;
    }

    static commonArgsFromJson(json = {}) {
        return [
            json.email || ((typeof RandomUtil !== 'undefined' && typeof RandomUtil.randomLowerAndNum === 'function') ? RandomUtil.randomLowerAndNum(8) : ''),
            json.limitIp,
            json.totalGB,
            json.expiryTime,
            json.enable,
            json.tgId ?? 0,
            json.subId,
            json.comment,
            json.reset
        ];
    }

    _clientBaseToJson() {
        const tgId = Number(this.tgId);
        return {
            email: this.email,
            limitIp: this.limitIp,
            totalGB: this.totalGB,
            expiryTime: this.expiryTime,
            enable: this.enable,
            // Go stores tgId as int64; keep empty input fields numeric in JSON.
            tgId: Number.isFinite(tgId) ? tgId : 0,
            subId: this.subId,
            comment: this.comment,
            reset: this.reset
        };
    }
};

Inbound.VmessSettings = class extends Inbound.Settings {
    constructor(protocol,
                vmesses = []) {
        super(protocol);
        this.vmesses = vmesses;
    }

    indexOfVmessById(id) {
        return this.vmesses.findIndex(VMESS => VMESS.id === id);
    }

    addVmess(VMESS) {
        if (this.indexOfVmessById(VMESS.id) >= 0) {
            return false;
        }
        this.vmesses.push(VMESS);
    }

    delVmess(VMESS) {
        const i = this.indexOfVmessById(VMESS.id);
        if (i >= 0) {
            this.vmesses.splice(i, 1);
        }
    }

    static fromJson(json = {}) {
        return new Inbound.VmessSettings(
            Protocols.VMESS,
            (json.clients || []).map(client => Inbound.VmessSettings.VMESS.fromJson(client)),
        );
    }

    toJson() {
        return {
            clients: Inbound.VmessSettings.toJsonArray(this.vmesses),
        };
    }
};

Inbound.VmessSettings.VMESS = class extends Inbound.ClientBase {
    constructor(
        id = RandomUtil.randomUUID(),
        security = USERS_SECURITY.AUTO,
        email, limitIp, totalGB, expiryTime, enable, tgId, subId, comment, reset, created_at, updated_at,
    ) {
        super(email, limitIp, totalGB, expiryTime, enable, tgId, subId, comment, reset, created_at, updated_at);
        this.id = id;
        this.security = ['none', 'zero', 'plain'].includes(security) ? USERS_SECURITY.AUTO : (security || USERS_SECURITY.AUTO);
    }

    static fromJson(json = {}) {
        return new Inbound.VmessSettings.VMESS(
            json.id,
            json.security,
            ...Inbound.ClientBase.commonArgsFromJson(json),
        );
    }

    toJson() {
        return {
            id: this.id,
            security: this.security,
            ...this._clientBaseToJson(),
        };
    }
};

Inbound.VLESSSettings = class extends Inbound.Settings {
    constructor(
        protocol,
        vlesses = [],
        decryption = "none",
        encryption = "none",
        fallbacks = [],
        selectedAuth = undefined,
        testseed = [900, 500, 900, 256],
    ) {
        super(protocol);
        this.vlesses = vlesses;
        this.decryption = decryption;
        this.encryption = encryption;
        this.fallbacks = fallbacks;
        this.selectedAuth = selectedAuth;
        this.testseed = testseed;
    }

    static fromJson(json = {}) {
        // Ensure testseed is always initialized as an array
        let testseed = [900, 500, 900, 256];
        if (json.testseed && Array.isArray(json.testseed) && json.testseed.length >= 4) {
            testseed = json.testseed;
        }

        const obj = new Inbound.VLESSSettings(
            Protocols.VLESS,
            (json.clients || []).map(client => Inbound.VLESSSettings.VLESS.fromJson(client)),
            json.decryption,
            json.encryption,
            Inbound.VLESSSettings.Fallback.fromJson(json.fallbacks || []),
            json.selectedAuth,
            testseed
        );
        return obj;
    }

    addFallback() {
        this.fallbacks.push(new Inbound.VLESSSettings.Fallback());
    }

    delFallback(index) {
        this.fallbacks.splice(index, 1);
    }

    toJson() {
        const json = {
            clients: Inbound.VLESSSettings.toJsonArray(this.vlesses),
        };

        if (this.decryption) {
            json.decryption = this.decryption;
        }

        if (this.encryption) {
            json.encryption = this.encryption;
        }

        if (this.fallbacks && this.fallbacks.length > 0) {
            json.fallbacks = Inbound.VLESSSettings.toJsonArray(this.fallbacks);
        }
        if (this.selectedAuth) {
            json.selectedAuth = this.selectedAuth;
        }

        // Only include testseed if at least one client has a flow set
        const hasFlow = this.vlesses && this.vlesses.some(vless => vless.flow && vless.flow !== '');
        if (hasFlow && this.testseed && this.testseed.length >= 4) {
            json.testseed = this.testseed;
        }

        return json;
    }


};

Inbound.VLESSSettings.VLESS = class extends Inbound.ClientBase {
    constructor(
        id = RandomUtil.randomUUID(),
        flow = '',
        reverseTag = '',
        email, limitIp, totalGB, expiryTime, enable, tgId, subId, comment, reset,
    ) {
        super(email, limitIp, totalGB, expiryTime, enable, tgId, subId, comment, reset);
        this.id = id;
        this.flow = flow;
        this.reverseTag = reverseTag;
    }

    static fromJson(json = {}) {
        return new Inbound.VLESSSettings.VLESS(
            json.id,
            json.flow,
            json.reverse?.tag,
            ...Inbound.ClientBase.commonArgsFromJson(json)
        );
    }

    toJson() {
        return {
            id: this.id,
            flow: this.flow,
            reverse: this.reverseTag ? {tag: this.reverseTag,} : undefined,
            ...this._clientBaseToJson(),
        };
    }
};
Inbound.VLESSSettings.Fallback = class extends XrayCommonClass {
    constructor(name = "", alpn = '', path = '', dest = '', xver = 0) {
        super();
        this.name = name;
        this.alpn = alpn;
        this.path = path;
        this.dest = dest;
        this.xver = xver;
    }

    static fromJson(json = []) {
        const fallbacks = [];
        for (let fallback of json) {
            fallbacks.push(new Inbound.VLESSSettings.Fallback(
                fallback.name,
                fallback.alpn,
                fallback.path,
                fallback.dest,
                fallback.xver,
            ))
        }
        return fallbacks;
    }

    toJson() {
        let xver = this.xver;
        if (!Number.isInteger(xver)) {
            xver = 0;
        }
        return {
            name: this.name,
            alpn: this.alpn,
            path: this.path,
            dest: this.dest,
            xver: xver,
        }
    }
};

Inbound.TrojanSettings = class extends Inbound.Settings {
    constructor(protocol,
                trojans = [],
                fallbacks = [],) {
        super(protocol);
        this.trojans = trojans;
        this.fallbacks = fallbacks;
    }

    static fromJson(json = {}) {
        return new Inbound.TrojanSettings(
            Protocols.TROJAN,
            (json.clients || []).map(client => Inbound.TrojanSettings.Trojan.fromJson(client)),
            Inbound.TrojanSettings.Fallback.fromJson(json.fallbacks),);
    }

    addFallback() {
        this.fallbacks.push(new Inbound.TrojanSettings.Fallback());
    }

    delFallback(index) {
        this.fallbacks.splice(index, 1);
    }

    toJson() {
        return {
            clients: Inbound.TrojanSettings.toJsonArray(this.trojans),
            fallbacks: Inbound.TrojanSettings.toJsonArray(this.fallbacks)
        };
    }
};

Inbound.TrojanSettings.Trojan = class extends Inbound.ClientBase {
    constructor(
        password = RandomUtil.randomTrojanPassword(),
        email, limitIp, totalGB, expiryTime, enable, tgId, subId, comment, reset
    ) {
        super(email, limitIp, totalGB, expiryTime, enable, tgId, subId, comment, reset);
        this.password = password;
    }

    static fromJson(json = {}) {
        return new Inbound.TrojanSettings.Trojan(
            json.password,
            ...Inbound.ClientBase.commonArgsFromJson(json),
        );
    }

    toJson() {
        return {
            password: this.password,
            ...this._clientBaseToJson(),
        };
    }

};

Inbound.TrojanSettings.Fallback = class extends XrayCommonClass {
    constructor(name = "", alpn = '', path = '', dest = '', xver = 0) {
        super();
        this.name = name;
        this.alpn = alpn;
        this.path = path;
        this.dest = dest;
        this.xver = xver;
    }

    static fromJson(json = []) {
        const fallbacks = [];
        for (let fallback of json) {
            fallbacks.push(new Inbound.TrojanSettings.Fallback(
                fallback.name,
                fallback.alpn,
                fallback.path,
                fallback.dest,
                fallback.xver,
            ))
        }
        return fallbacks;
    }

    toJson() {
        let xver = this.xver;
        if (!Number.isInteger(xver)) {
            xver = 0;
        }
        return {
            name: this.name,
            alpn: this.alpn,
            path: this.path,
            dest: this.dest,
            xver: xver,
        }
    }
};

Inbound.ShadowsocksSettings = class extends Inbound.Settings {
    constructor(protocol,
                method = SSMethods.BLAKE3_AES_256_GCM,
                password = RandomUtil.randomShadowsocksPassword(SSMethods.BLAKE3_AES_256_GCM),
                network = 'tcp,udp',
                shadowsockses = [],
    ) {
        super(protocol);
        this.method = method;
        this.password = password;
        this.network = network;
        this.shadowsockses = shadowsockses;
    }

    static fromJson(json = {}) {
        return new Inbound.ShadowsocksSettings(
            Protocols.SHADOWSOCKS,
            json.method,
            json.password,
            json.network,
            (json.clients || []).map(client => Inbound.ShadowsocksSettings.Shadowsocks.fromJson(client)),
        );
    }

    toJson() {
        return {
            method: this.method,
            password: this.password,
            network: this.network,
            clients: (this.shadowsockses && this.shadowsockses.length > 0) ? Inbound.ShadowsocksSettings.toJsonArray(this.shadowsockses) : undefined,
        };
    }
};

Inbound.ShadowsocksSettings.Shadowsocks = class extends Inbound.ClientBase {
    constructor(
        method = '',
        password = '',
        email, limitIp, totalGB, expiryTime, enable, tgId, subId, comment, reset
    ) {
        super(email, limitIp, totalGB, expiryTime, enable, tgId, subId, comment, reset);
        this.method = method;
        this.password = password || RandomUtil.randomShadowsocksPassword(method);
    }

    static fromJson(json = {}) {
        return new Inbound.ShadowsocksSettings.Shadowsocks(
            json.method,
            json.password,
            ...Inbound.ClientBase.commonArgsFromJson(json),
        );
    }

    toJson() {
        return {
            method: this.method,
            password: this.password,
            ...this._clientBaseToJson(),
        };
    }

};

Inbound.TunnelSettings = class extends Inbound.Settings {
    constructor(
        protocol,
        address,
        port,
        portMap = [],
        network = 'tcp,udp',
        followRedirect = false
    ) {
        super(protocol);
        this.address = address;
        this.port = port;
        this.portMap = portMap;
        this.network = network;
        this.followRedirect = followRedirect;
    }

    static fromJson(json = {}) {
        return new Inbound.TunnelSettings(
            Protocols.TUNNEL,
            json.address,
            json.port,
            XrayCommonClass.toHeaders(json.portMap),
            json.network,
            json.followRedirect,
        );
    }

    toJson() {
        const res = {
            network: this.network,
            followRedirect: this.followRedirect,
        };
        if (this.address) {
            res.address = this.address;
        } else if (!this.followRedirect) {
            res.address = this.address;
        }
        if (this.port !== undefined && this.port !== null && this.port !== '') {
            res.port = Number(this.port);
        }
        if (this.portMap && this.portMap.length > 0) {
            res.portMap = XrayCommonClass.toV2Headers(this.portMap, false);
        }
        return res;
    }
};

Inbound.MixedSettings = class extends Inbound.Settings {
    constructor(protocol, auth = 'password', accounts = [new Inbound.MixedSettings.SocksAccount()], udp = false, ip = '') {
        super(protocol);
        this.auth = auth;
        this.accounts = accounts;
        this.udp = udp;
        this.ip = ip;
    }

    static fromJson(json = {}) {
        let accounts;
        if (json.auth === 'password') {
            accounts = json.accounts.map(
                account => Inbound.MixedSettings.SocksAccount.fromJson(account)
            )
        }
        return new Inbound.MixedSettings(
            Protocols.MIXED,
            json.auth,
            accounts,
            json.udp,
            json.ip,
        );
    }

    addAccount(account) {
        this.accounts.push(account);
    }

    delAccount(index) {
        this.accounts.splice(index, 1);
    }

    toJson() {
        return {
            auth: this.auth,
            accounts: this.auth === 'password' ? this.accounts.map(account => account.toJson()) : undefined,
            udp: this.udp,
            ip: this.ip || undefined,
        };
    }
};
Inbound.MixedSettings.SocksAccount = class extends XrayCommonClass {
    constructor(user = RandomUtil.randomSeq(10), pass = RandomUtil.randomSeq(10)) {
        super();
        this.user = user;
        this.pass = pass;
    }

    static fromJson(json = {}) {
        return new Inbound.MixedSettings.SocksAccount(json.user, json.pass);
    }
};

Inbound.HttpSettings = class extends Inbound.Settings {
    constructor(
        protocol,
        accounts = [new Inbound.HttpSettings.HttpAccount()],
        allowTransparent = false,
    ) {
        super(protocol);
        this.accounts = accounts;
        this.allowTransparent = allowTransparent;
    }

    static fromJson(json = {}) {
        return new Inbound.HttpSettings(
            Protocols.HTTP,
            json.accounts.map(account => Inbound.HttpSettings.HttpAccount.fromJson(account)),
            json.allowTransparent,
        );
    }

    addAccount(account) {
        this.accounts.push(account);
    }

    delAccount(index) {
        this.accounts.splice(index, 1);
    }

    toJson() {
        return {
            accounts: Inbound.HttpSettings.toJsonArray(this.accounts),
            allowTransparent: this.allowTransparent,
        };
    }
};

Inbound.HttpSettings.HttpAccount = class extends XrayCommonClass {
    constructor(user = RandomUtil.randomSeq(10), pass = RandomUtil.randomSeq(10)) {
        super();
        this.user = user;
        this.pass = pass;
    }

    static fromJson(json = {}) {
        return new Inbound.HttpSettings.HttpAccount(json.user, json.pass);
    }
};

Inbound.WireguardSettings = class extends XrayCommonClass {
    constructor(
        protocol,
        mtu = 1420,
        secretKey = Wireguard.generateKeypair().privateKey,
        peers = [],
        noKernelTun = false,
        address = [],
    ) {
        super(protocol);
        this.mtu = mtu;
        this.secretKey = secretKey;
        this.pubKey = secretKey.length > 0 ? Wireguard.generateKeypair(secretKey).publicKey : '';
        this.peers = peers;
        this.noKernelTun = noKernelTun;
        this.address = Array.isArray(address) ? address : (typeof address === 'string' && address.length > 0 ? [address] : []);
    }

    static fromJson(json = {}) {
        let rawPeers = json.clients && Array.isArray(json.clients) && json.clients.length > 0 ? json.clients : json.peers;
        return new Inbound.WireguardSettings(
            Protocols.WIREGUARD,
            json.mtu,
            json.secretKey,
            (rawPeers || []).map(peer => Inbound.WireguardSettings.Peer.fromJson(peer)),
            json.noKernelTun,
            json.address || [],
        );
    }

    addPeer() {
        this.peers.push(new Inbound.WireguardSettings.Peer(null, null, '', ['10.0.0.' + (this.peers.length + 2) + '/32']));
    }

    delPeer(index) {
        this.peers.splice(index, 1);
    }

    toJson() {
        let peersJson = Inbound.WireguardSettings.Peer.toJsonArray(this.peers);
        const addresses = (Array.isArray(this.address) ? this.address : (typeof this.address === 'string' && this.address.length > 0 ? [this.address] : []))
            .map(address => String(address).trim()).filter(Boolean);
        return {
            mtu: this.mtu ?? undefined,
            secretKey: this.secretKey,
            pubKey: this.pubKey,
            peers: peersJson,
            clients: peersJson,
            noKernelTun: this.noKernelTun,
            address: addresses.length > 0 ? addresses : ['10.0.0.1/24'],
        };
    }
};

Inbound.WireguardSettings.Peer = class extends Inbound.ClientBase {
    constructor(privateKey, publicKey, psk = '', allowedIPs = ['10.0.0.2/32'], keepAlive = 0, email = '', level = 0, limitIp = 0, totalGB = 0, expiryTime = 0, enable = true, tgId = '', subId = '', comment = '', reset = 0) {
        if (!email) {
            email = RandomUtil.randomLowerAndNum(8);
        }
        if (!subId) {
            subId = RandomUtil.randomLowerAndNum(16);
        }
        const isValid = (k) => typeof Wireguard !== 'undefined' && typeof Wireguard.isValidKey === 'function' ? Wireguard.isValidKey(k) : (k && typeof k === 'string' && k.length === 44 && k.endsWith('='));
        if (!isValid(psk)) {
            psk = (typeof Wireguard !== 'undefined' && typeof Wireguard.generatePresharedKey === 'function') ? Wireguard.keyToBase64(Wireguard.generatePresharedKey()) : '';
        }
        super(email, limitIp, totalGB, expiryTime, enable, tgId, subId, comment, reset);
        if (!isValid(privateKey) || !isValid(publicKey)) {
            if (typeof Wireguard !== 'undefined' && typeof Wireguard.generateKeypair === 'function') {
                let kp = Wireguard.generateKeypair(isValid(privateKey) ? privateKey : '');
                publicKey = kp.publicKey;
                privateKey = kp.privateKey;
            }
        }
        this.privateKey = privateKey;
        this.publicKey = publicKey;
        this.id = this.publicKey;
        this.password = this.privateKey;
        this.psk = psk;
        this.preSharedKey = psk;
        allowedIPs = Array.isArray(allowedIPs) ? allowedIPs : [];
        allowedIPs.forEach((a, index) => {
            if (a.length > 0 && !a.includes('/')) allowedIPs[index] += '/32';
        });
        this.allowedIPs = allowedIPs;
        this.keepAlive = keepAlive;
        this.level = level;
    }

    get id() {
        return this.publicKey;
    }

    set id(v) {
        const isValid = (k) => typeof Wireguard !== 'undefined' && typeof Wireguard.isValidKey === 'function' ? Wireguard.isValidKey(k) : (k && typeof k === 'string' && k.length === 44 && k.endsWith('='));
        if (isValid(v)) {
            this.publicKey = v;
        }
    }

    get password() {
        return this.privateKey;
    }

    set password(v) {
        const isValid = (k) => typeof Wireguard !== 'undefined' && typeof Wireguard.isValidKey === 'function' ? Wireguard.isValidKey(k) : (k && typeof k === 'string' && k.length === 44 && k.endsWith('='));
        if (isValid(v)) {
            this.privateKey = v;
        }
    }

    get preSharedKey() {
        return this.psk;
    }

    set preSharedKey(v) {
        this.psk = v;
    }

    static fromJson(json = {}) {
        const isValid = (k) => typeof Wireguard !== 'undefined' && typeof Wireguard.isValidKey === 'function' ? Wireguard.isValidKey(k) : (k && typeof k === 'string' && k.length === 44 && k.endsWith('='));
        let priv = isValid(json.privateKey) ? json.privateKey : (isValid(json.password) ? json.password : '');
        let pub = isValid(json.publicKey) ? json.publicKey : (isValid(json.id) ? json.id : '');
        return new Inbound.WireguardSettings.Peer(
            priv,
            pub,
            json.psk || json.preSharedKey || '',
            json.allowedIPs || ['10.0.0.2/32'],
            json.keepAlive || 0,
            json.email,
            json.level || 0,
            json.limitIp || 0,
            json.totalGB || 0,
            json.expiryTime || 0,
            json.enable !== false,
            json.tgId || '',
            json.subId || '',
            json.comment || '',
            json.reset || 0,
        );
    }

    toJson() {
        this.allowedIPs.forEach((a, index) => {
            if (a.length > 0 && !a.includes('/')) this.allowedIPs[index] += '/32';
        });
        return {
            id: this.publicKey,
            publicKey: this.publicKey,
            privateKey: this.privateKey,
            password: this.privateKey,
            preSharedKey: this.psk ? this.psk : undefined,
            psk: this.psk ? this.psk : undefined,
            allowedIPs: this.allowedIPs,
            keepAlive: this.keepAlive ?? undefined,
            email: this.email || undefined,
            level: this.level || 0,
            limitIp: this.limitIp,
            totalGB: this.totalGB,
            expiryTime: this.expiryTime,
            enable: this.enable,
            tgId: this.tgId,
            subId: this.subId,
            comment: this.comment,
            reset: this.reset,
        };
    }
};

Inbound.TunSettings = class extends Inbound.Settings {
    constructor(
        protocol,
        name = '',
        desc = '',
        guid = '',
        mtu = 1500,
        userLevel = 0,
        gateway = [],
        dns = [],
        autoSystemRoutingTable = [],
        autoOutboundsInterface = '',
        autoSystemDnsToGateway = false,
        autoSystemWfpBlockLeak = [],
    ) {
        super(protocol);
        this.name = name;
        this.desc = desc;
        this.guid = guid;
        this.mtu = mtu;
        this.userLevel = userLevel;
        this.gateway = Array.isArray(gateway) ? gateway : [];
        this.dns = Array.isArray(dns) ? dns : [];
        this.autoSystemRoutingTable = Array.isArray(autoSystemRoutingTable) ? autoSystemRoutingTable : [];
        this.autoOutboundsInterface = autoOutboundsInterface || '';
        this.autoSystemDnsToGateway = !!autoSystemDnsToGateway;
        this.autoSystemWfpBlockLeak = Array.isArray(autoSystemWfpBlockLeak) ? autoSystemWfpBlockLeak : [];
    }

    static fromJson(json = {}) {
        return new Inbound.TunSettings(
            Protocols.TUN,
            json.name ?? '',
            json.desc ?? '',
            json.guid ?? '',
            json.mtu ?? json.MTU ?? 1500,
            json.userLevel ?? 0,
            json.gateway || [],
            json.dns || [],
            json.autoSystemRoutingTable || [],
            json.autoOutboundsInterface ?? '',
            json.autoSystemDnsToGateway ?? false,
            json.autoSystemWfpBlockLeak || [],
        );
    }

    toJson() {
        return {
            name: this.name || undefined,
            desc: this.desc || undefined,
            guid: this.guid || undefined,
            mtu: this.mtu || 1500,
            userLevel: this.userLevel || 0,
            gateway: this.gateway.length > 0 ? this.gateway : undefined,
            dns: this.dns.length > 0 ? this.dns : undefined,
            autoSystemRoutingTable: this.autoSystemRoutingTable.length > 0 ? this.autoSystemRoutingTable : undefined,
            autoOutboundsInterface: this.autoOutboundsInterface || undefined,
            autoSystemDnsToGateway: this.autoSystemDnsToGateway ? true : undefined,
            autoSystemWfpBlockLeak: this.autoSystemWfpBlockLeak && this.autoSystemWfpBlockLeak.length > 0 ? this.autoSystemWfpBlockLeak : undefined,
        };
    }
};

Inbound.HysteriaSettings = class extends Inbound.Settings {
    constructor(protocol, version = 2, hysterias = []) {
        super(protocol);
        this.version = version;
        this.hysterias = hysterias;
    }

    static fromJson(json = {}) {
        return new Inbound.HysteriaSettings(
            Protocols.HYSTERIA,
            json.version ?? 2,
            (json.clients || []).map(client => Inbound.HysteriaSettings.Hysteria.fromJson(client)),
        );
    }

    toJson() {
        return {
            version: this.version,
            clients: Inbound.HysteriaSettings.toJsonArray(this.hysterias),
        };
    }
};

Inbound.HysteriaSettings.Hysteria = class extends Inbound.ClientBase {
    constructor(
        auth = RandomUtil.randomSeq(10),
        email, limitIp, totalGB, expiryTime, enable, tgId, subId, comment, reset
    ) {
        super(email, limitIp, totalGB, expiryTime, enable, tgId, subId, comment, reset);
        this.auth = auth;
    }

    toJson() {
        return {
            auth: this.auth,
            ...this._clientBaseToJson(),
        };
    }

    static fromJson(json = {}) {
        return new Inbound.HysteriaSettings.Hysteria(
            json.auth,
            ...Inbound.ClientBase.commonArgsFromJson(json),
        );
    }
};

Inbound.MasqueSettings = class extends Inbound.Settings {
    constructor(
        protocol,
        address = ['10.13.0.1/24'],
        mtu = 1500,
        clients = []
    ) {
        super(protocol);
        this.address = Array.isArray(address) ? address : (address ? [address] : ['10.13.0.1/24']);
        this.mtu = mtu;
        this.clients = clients;
    }

    indexOfClient(client) {
        return this.clients.indexOf(client);
    }

    addClient(client = new Inbound.MasqueSettings.Masque()) {
        this.clients.push(client);
    }

    delClient(index) {
        this.clients.splice(index, 1);
    }

    static fromJson(json = {}) {
        let address = json.address || ['10.13.0.1/24'];
        if (typeof address === 'string') {
            address = [address];
        }
        const clientList = json.clients || json.users || [];
        return new Inbound.MasqueSettings(
            Protocols.MASQUE,
            address,
            json.mtu ?? 1500,
            clientList.map(client => Inbound.MasqueSettings.Masque.fromJson(client)),
        );
    }

    toJson() {
        return {
            address: this.address,
            mtu: this.mtu ? parseInt(this.mtu) : 1500,
            clients: Inbound.MasqueSettings.toJsonArray(this.clients),
        };
    }
};

Inbound.MasqueSettings.Masque = class extends Inbound.ClientBase {
    constructor(
        pass = RandomUtil.randomMasquePassword(),
        email, limitIp, totalGB, expiryTime, enable, tgId, subId, comment, reset
    ) {
        super(email, limitIp, totalGB, expiryTime, enable, tgId, subId, comment, reset);
        this.pass = pass;
    }

    get password() {
        return this.pass;
    }

    set password(v) {
        this.pass = v;
    }

    get id() {
        return this.pass;
    }

    set id(v) {
        this.pass = v;
    }

    toJson() {
        return {
            pass: this.pass,
            password: this.pass,
            ...this._clientBaseToJson(),
        };
    }

    static fromJson(json = {}) {
        return new Inbound.MasqueSettings.Masque(
            json.pass || json.password || json.id || RandomUtil.randomMasquePassword(),
            ...Inbound.ClientBase.commonArgsFromJson(json),
        );
    }
};

Inbound.MtprotoSettings = class extends XrayCommonClass {
    constructor(
        protocol = Protocols.MTPROTO,
        routeThroughXray = false,
        routeXrayPort = 0,
        preferIp = 'prefer-ipv4',
        proxyProtocolListener = false,
        throttleMaxConnections = 0,
        pendingHandshakesMaxPerIP = 0,
        domainFronting = { ip: '', port: 443, proxyProtocol: false },
        publicIpv4 = '',
        publicIpv6 = '',
        debug = false,
        clients = [new Inbound.MtprotoSettings.Client()]
    ) {
        super();
        this.protocol = protocol;
        this.routeThroughXray = routeThroughXray;
        this.routeXrayPort = routeXrayPort;
        this.preferIp = preferIp;
        this.proxyProtocolListener = proxyProtocolListener;
        this.throttleMaxConnections = throttleMaxConnections;
        this.pendingHandshakesMaxPerIP = pendingHandshakesMaxPerIP;
        this.domainFronting = domainFronting || { ip: '', port: 443, proxyProtocol: false };
        this.publicIpv4 = publicIpv4;
        this.publicIpv6 = publicIpv6;
        this.debug = debug;
        this.clients = clients;
    }

    addClient(client) {
        this.clients.push(client);
    }

    delClient(index) {
        this.clients.splice(index, 1);
    }

    static fromJson(json = {}) {
        const clientList = json.clients || [];
        return new Inbound.MtprotoSettings(
            Protocols.MTPROTO,
            json.routeThroughXray ?? false,
            json.routeXrayPort ?? 0,
            json.preferIp ?? 'prefer-ipv4',
            json.proxyProtocolListener ?? false,
            json.throttleMaxConnections ?? 0,
            json.pendingHandshakesMaxPerIP ?? 0,
            json.domainFronting || { ip: '', port: 443, proxyProtocol: false },
            json.publicIpv4 ?? '',
            json.publicIpv6 ?? '',
            json.debug ?? false,
            clientList.map(c => Inbound.MtprotoSettings.Client.fromJson(c))
        );
    }

    toJson() {
        return {
            routeThroughXray: this.routeThroughXray,
            routeXrayPort: this.routeXrayPort ? parseInt(this.routeXrayPort) : 0,
            preferIp: this.preferIp || 'prefer-ipv4',
            proxyProtocolListener: this.proxyProtocolListener,
            throttleMaxConnections: this.throttleMaxConnections ? parseInt(this.throttleMaxConnections) : 0,
            pendingHandshakesMaxPerIP: this.pendingHandshakesMaxPerIP ? parseInt(this.pendingHandshakesMaxPerIP) : 0,
            domainFronting: this.domainFronting,
            publicIpv4: this.publicIpv4,
            publicIpv6: this.publicIpv6,
            debug: this.debug,
            clients: (this.clients || []).map(c => c.toJson()),
        };
    }
};

Inbound.MtprotoSettings.Client = class extends Inbound.ClientBase {
    constructor(
        secret,
        adTag = '',
        email, limitIp, totalGB, expiryTime, enable, tgId, subId, comment, reset
    ) {
        const isValid = (s) => {
            if (typeof RandomUtil !== 'undefined' && typeof RandomUtil.isValidMtprotoSecret === 'function') {
                return RandomUtil.isValidMtprotoSecret(s);
            }
            return !!(s && typeof s === 'string' && (s.startsWith('ee') || s.startsWith('dd') || s.length >= 32));
        };
        const genSecret = () => {
            return (typeof RandomUtil !== 'undefined' && typeof RandomUtil.randomMtprotoSecret === 'function')
                ? RandomUtil.randomMtprotoSecret()
                : 'ee' + Array.from(crypto.getRandomValues(new Uint8Array(16))).map(b => b.toString(16).padStart(2,'0')).join('') + '676f6f676c652e636f6d';
        };
        if (!isValid(secret)) {
            secret = genSecret();
        }
        if (!email && typeof RandomUtil !== 'undefined' && typeof RandomUtil.randomLowerAndNum === 'function') {
            email = RandomUtil.randomLowerAndNum(8);
        }
        super(email, limitIp, totalGB, expiryTime, enable, tgId, subId, comment, reset);
        this.secret = secret;
        this.adTag = adTag;
    }

    get id() {
        return this.secret;
    }

    set id(v) {
        if (typeof RandomUtil !== 'undefined' && typeof RandomUtil.isValidMtprotoSecret === 'function') {
            if (RandomUtil.isValidMtprotoSecret(v)) {
                this.secret = v;
            }
        } else if (v && (v.startsWith('ee') || v.startsWith('dd') || v.length >= 32)) {
            this.secret = v;
        }
    }

    get password() {
        return this.secret;
    }

    set password(v) {
        if (typeof RandomUtil !== 'undefined' && typeof RandomUtil.isValidMtprotoSecret === 'function') {
            if (RandomUtil.isValidMtprotoSecret(v)) {
                this.secret = v;
            }
        } else if (v && (v.startsWith('ee') || v.startsWith('dd') || v.length >= 32)) {
            this.secret = v;
        }
    }

    toJson() {
        return {
            id: this.secret,
            secret: this.secret,
            password: this.secret,
            adTag: this.adTag,
            ...this._clientBaseToJson(),
        };
    }

    static fromJson(json = {}) {
        const isValid = (s) => {
            if (typeof RandomUtil !== 'undefined' && typeof RandomUtil.isValidMtprotoSecret === 'function') {
                return RandomUtil.isValidMtprotoSecret(s);
            }
            return !!(s && typeof s === 'string' && (s.startsWith('ee') || s.startsWith('dd') || s.length >= 32));
        };
        let secret = json.secret;
        if (!isValid(secret)) {
            if (isValid(json.password)) {
                secret = json.password;
            } else if (isValid(json.id)) {
                secret = json.id;
            } else {
                secret = (typeof RandomUtil !== 'undefined' && typeof RandomUtil.randomMtprotoSecret === 'function')
                    ? RandomUtil.randomMtprotoSecret()
                    : 'ee' + Array.from(crypto.getRandomValues(new Uint8Array(16))).map(b => b.toString(16).padStart(2,'0')).join('') + '676f6f676c652e636f6d';
            }
        }
        return new Inbound.MtprotoSettings.Client(
            secret,
            json.adTag || '',
            ...Inbound.ClientBase.commonArgsFromJson(json)
        );
    }
};

Inbound.AmneziawgSettings = class extends XrayCommonClass {
    constructor(
        protocol = Protocols.AMNEZIAWG,
        server = null,
        clients = []
    ) {
        super();
        this.protocol = protocol;
        if (!server) {
            let keypair = (typeof Wireguard !== 'undefined' && Wireguard.generateKeypair) ? Wireguard.generateKeypair() : { publicKey: '', privateKey: '' };
            server = {
                privateKey: keypair.privateKey || '',
                publicKey: keypair.publicKey || '',
                subnetIp: '10.8.1.1',
                subnetCidr: 24,
                mtu: 1420,
                primaryDns: '1.1.1.1',
                secondaryDns: '1.0.0.1',
                ipv6Enabled: false,
                ipv6Subnet: '',
                jc: 4,
                jmin: 40,
                jmax: 70,
                s1: 15,
                s2: 30,
                s3: 15,
                s4: 30,
                h1: '1',
                h2: '2',
                h3: '3',
                h4: '4',
                i1: '',
                i2: '',
                i3: '',
                i4: '',
                i5: '',
                headerProtectionKey: '',
                contentPaddingAddition: '',
                rekeyAfterTime: '',
                rekeyTimeout: '',
                rejectAfterTime: '',
                keepaliveTimeout: '',
                maxHandshakeAttempts: '',
                randomTrailers: false,
                disableCookies: false,
            };
        } else {
            if (server.randomTrailers === undefined) server.randomTrailers = false;
            if (server.disableCookies === undefined) server.disableCookies = false;
            if (server.ipv6Enabled === undefined) server.ipv6Enabled = false;
        }
        this.server = server;
        if (!clients || clients.length === 0) {
            clients = [new Inbound.AmneziawgSettings.Client()];
        }
        this.clients = clients;
    }

    addClient(client) {
        this.clients.push(client);
    }

    delClient(index) {
        this.clients.splice(index, 1);
    }

    static fromJson(json = {}) {
        const clientList = json.clients || [];
        return new Inbound.AmneziawgSettings(
            Protocols.AMNEZIAWG,
            json.server,
            clientList.map(c => Inbound.AmneziawgSettings.Client.fromJson(c))
        );
    }

    toJson() {
        return {
            server: this.server,
            clients: (this.clients || []).map(c => c.toJson()),
        };
    }

    static generateHeaderProtectionKey() {
        if (typeof Wireguard !== 'undefined' && typeof Wireguard.generatePresharedKey === 'function' && typeof Wireguard.keyToBase64 === 'function') {
            return Wireguard.keyToBase64(Wireguard.generatePresharedKey());
        }
        const bytes = new Uint8Array(32);
        if (typeof window !== 'undefined' && window.crypto && window.crypto.getRandomValues) {
            window.crypto.getRandomValues(bytes);
        }
        let binary = '';
        for (let i = 0; i < bytes.length; i++) {
            binary += String.fromCharCode(bytes[i]);
        }
        return btoa(binary);
    }

    static randomizeObfuscation(server) {
        if (!server) return;
        const randInt = (min, max) => Math.floor(Math.random() * (max - min + 1)) + min;
        server.jc = randInt(3, 6);
        server.jmin = randInt(40, 89);
        server.jmax = server.jmin + randInt(50, 250);
        server.s1 = randInt(15, 150);
        server.s2 = randInt(15, 150);
        while (server.s1 + 56 === server.s2) {
            server.s2 = randInt(15, 150);
        }
        server.s3 = randInt(12, 55);
        server.s4 = randInt(12, 27);

        const lo = 5;
        const awgHMax = 2147483647;
        const bandSize = Math.floor((awgHMax - lo + 1) / 4);
        server.h1 = String(randInt(lo, lo + bandSize - 1));
        server.h2 = String(randInt(lo + bandSize, lo + 2 * bandSize - 1));
        server.h3 = String(randInt(lo + 2 * bandSize, lo + 3 * bandSize - 1));
        server.h4 = String(randInt(lo + 3 * bandSize, lo + 4 * bandSize - 1));

        server.i1 = `<r ${randInt(32, 256)}>`;
        server.i2 = '';
        server.i3 = '';
        server.i4 = '';
        server.i5 = '';

        server.headerProtectionKey = Inbound.AmneziawgSettings.generateHeaderProtectionKey();
        const cpLo = randInt(8, 24);
        server.contentPaddingAddition = `${cpLo}-${cpLo + randInt(8, 40)}`;

        const rkLo = randInt(100, 120);
        const rkHi = rkLo + randInt(10, 40);
        server.rekeyAfterTime = `${rkLo}-${rkHi}`;

        const rjLo = rkHi + randInt(30, 60);
        server.rejectAfterTime = `${rjLo}-${rjLo + randInt(30, 90)}`;

        const rtLo = randInt(3, 6);
        server.rekeyTimeout = `${rtLo}-${rtLo + randInt(1, 4)}`;

        const kaLo = randInt(8, 12);
        server.keepaliveTimeout = `${kaLo}-${kaLo + randInt(2, 8)}`;

        const haLo = randInt(15, 25);
        server.maxHandshakeAttempts = `${haLo}-${haLo + randInt(5, 25)}`;

        server.randomTrailers = true;
        server.disableCookies = true;
    }
};

Inbound.AmneziawgSettings.Client = class extends Inbound.ClientBase {
    constructor(
        publicKey = '',
        privateKey = '',
        preSharedKey = '',
        allowedIPs = ['10.8.1.2/32'],
        forwardedPorts = '',
        email, limitIp, totalGB, expiryTime, enable, tgId, subId, comment, reset
    ) {
        if (!email && typeof RandomUtil !== 'undefined' && typeof RandomUtil.randomLowerAndNum === 'function') {
            email = RandomUtil.randomLowerAndNum(8);
        }
        super(email, limitIp, totalGB, expiryTime, enable, tgId, subId, comment, reset);
        const isValid = (k) => typeof Wireguard !== 'undefined' && typeof Wireguard.isValidKey === 'function' ? Wireguard.isValidKey(k) : (k && typeof k === 'string' && k.length === 44 && k.endsWith('='));
        if (!isValid(privateKey) || !isValid(publicKey)) {
            if (typeof Wireguard !== 'undefined' && Wireguard.generateKeypair) {
                let kp = Wireguard.generateKeypair(isValid(privateKey) ? privateKey : '');
                publicKey = kp.publicKey;
                privateKey = kp.privateKey;
            }
        }
        if (!isValid(preSharedKey) && typeof Wireguard !== 'undefined' && Wireguard.generatePresharedKey) {
            preSharedKey = Wireguard.keyToBase64(Wireguard.generatePresharedKey());
        }
        this.publicKey = publicKey;
        this.privateKey = privateKey;
        this.preSharedKey = preSharedKey;
        this.allowedIPs = allowedIPs;
        this.forwardedPorts = forwardedPorts;
    }

    get id() {
        return this.publicKey;
    }

    set id(v) {
        const isValid = (k) => typeof Wireguard !== 'undefined' && typeof Wireguard.isValidKey === 'function' ? Wireguard.isValidKey(k) : (k && typeof k === 'string' && k.length === 44 && k.endsWith('='));
        if (isValid(v)) {
            this.publicKey = v;
        }
    }

    get password() {
        return this.privateKey;
    }

    set password(v) {
        const isValid = (k) => typeof Wireguard !== 'undefined' && typeof Wireguard.isValidKey === 'function' ? Wireguard.isValidKey(k) : (k && typeof k === 'string' && k.length === 44 && k.endsWith('='));
        if (isValid(v)) {
            this.privateKey = v;
        }
    }

    get psk() {
        return this.preSharedKey;
    }

    set psk(v) {
        this.preSharedKey = v;
    }

    toJson() {
        return {
            id: this.publicKey,
            publicKey: this.publicKey,
            privateKey: this.privateKey,
            password: this.privateKey,
            preSharedKey: this.preSharedKey,
            psk: this.preSharedKey,
            allowedIPs: this.allowedIPs,
            forwardedPorts: this.forwardedPorts,
            ...this._clientBaseToJson(),
        };
    }

    static fromJson(json = {}) {
        const isValid = (k) => typeof Wireguard !== 'undefined' && typeof Wireguard.isValidKey === 'function' ? Wireguard.isValidKey(k) : (k && typeof k === 'string' && k.length === 44 && k.endsWith('='));
        let priv = isValid(json.privateKey) ? json.privateKey : (isValid(json.password) ? json.password : '');
        let pub = isValid(json.publicKey) ? json.publicKey : (isValid(json.id) ? json.id : '');
        return new Inbound.AmneziawgSettings.Client(
            pub,
            priv,
            json.preSharedKey || json.psk || '',
            json.allowedIPs || ['10.8.1.2/32'],
            json.forwardedPorts || '',
            ...Inbound.ClientBase.commonArgsFromJson(json)
        );
    }
};
