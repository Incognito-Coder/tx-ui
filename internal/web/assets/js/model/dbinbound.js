class DBInbound {

    constructor(data) {
        this.id = 0;
        this.userId = 0;
        this.nodeId = 0;
        this.nodeAddress = "";
        this.nodeName = "";
        this.up = 0;
        this.down = 0;
        this.total = 0;
        this.remark = "";
        this.enable = true;
        this.expiryTime = 0;

        this.listen = "";
        this.port = 0;
        this.extraPorts = "";
        this.protocol = "";
        this.settings = "";
        this.streamSettings = "";
        this.tag = "";
        this.sniffing = "";
        this.clientStats = ""
        if (data == null) {
            return;
        }
        ObjectUtil.cloneProps(this, data);
    }

    get totalGB() {
        return toFixed(this.total / ONE_GB, 2);
    }

    set totalGB(gb) {
        this.total = toFixed(gb * ONE_GB, 0);
    }

    get isVMess() {
        return this.protocol === Protocols.VMESS;
    }

    get isVLess() {
        return this.protocol === Protocols.VLESS;
    }

    get isTrojan() {
        return this.protocol === Protocols.TROJAN;
    }

    get isSS() {
        return this.protocol === Protocols.SHADOWSOCKS;
    }

    get isMixed() {
        return this.protocol === Protocols.MIXED;
    }

    get isHTTP() {
        return this.protocol === Protocols.HTTP;
    }

    get isWireguard() {
        return this.protocol === Protocols.WIREGUARD;
    }

    get isMasque() {
        return this.protocol === Protocols.MASQUE;
    }

    get isMtproto() {
        return this.protocol === Protocols.MTPROTO;
    }

    get isAmneziaWG() {
        return this.protocol === Protocols.AMNEZIAWG;
    }

    get isAmneziawg() {
        return this.protocol === Protocols.AMNEZIAWG;
    }

    get address() {
        let address = (this.nodeId > 0 && !ObjectUtil.isEmpty(this.nodeAddress)) ? this.nodeAddress : location.hostname;
        if (!ObjectUtil.isEmpty(this.listen) && this.listen !== "0.0.0.0" && this.listen !== "::") {
            address = this.listen;
        }
        return address;
    }

    get _expiryTime() {
        if (this.expiryTime === 0) {
            return null;
        }
        return moment(this.expiryTime);
    }

    set _expiryTime(t) {
        if (t == null) {
            this.expiryTime = 0;
        } else {
            this.expiryTime = t.valueOf();
        }
    }

    get isExpiry() {
        return this.expiryTime < new Date().getTime();
    }

    toInbound() {
        let settings = {};
        if (!ObjectUtil.isEmpty(this.settings)) {
            settings = JSON.parse(this.settings);
        }

        let streamSettings = {};
        if (!ObjectUtil.isEmpty(this.streamSettings)) {
            streamSettings = JSON.parse(this.streamSettings);
        }

        let sniffing = {};
        if (!ObjectUtil.isEmpty(this.sniffing)) {
            sniffing = JSON.parse(this.sniffing);
        }

        const config = {
            port: this.port,
            listen: this.listen,
            protocol: this.protocol,
            settings: settings,
            streamSettings: streamSettings,
            tag: this.tag,
            sniffing: sniffing,
            clientStats: this.clientStats,
        };
        const inbound = Inbound.fromJson(config);
        inbound.extraPorts = this.extraPorts || '';
        Object.defineProperty(inbound, '_nodeAddress', {
            value: (this.nodeId > 0 && !ObjectUtil.isEmpty(this.nodeAddress)) ? this.nodeAddress : '',
            enumerable: false,
            writable: true,
        });
        return inbound;
    }

    isMultiUser() {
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
                return this.toInbound().isSSMultiUser;
            default:
                return false;
        }
    }

    canAddClient() {
        return this.isMultiUser();
    }

    hasLink() {
        switch (this.protocol) {
            case Protocols.VMESS:
            case Protocols.VLESS:
            case Protocols.TROJAN:
            case Protocols.HYSTERIA:
            case Protocols.SHADOWSOCKS:
            case Protocols.WIREGUARD:
            case Protocols.MASQUE:
            case Protocols.MTPROTO:
            case Protocols.AMNEZIAWG:
                return true;
            default:
                return false;
        }
    }

    genInboundLinks(remarkModel) {
        const inbound = this.toInbound();
        return inbound.genInboundLinks(this.remark, remarkModel);
    }
}
