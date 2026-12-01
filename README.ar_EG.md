[English](/README.md) | [中文](/README.zh_CN.md) | [Español](/README.es_ES.md) | [Русский](/README.ru_RU.md) | [العربية](#)

<p align="center">
  <picture>
    <img alt="tx-ui" src="./media/tx-ui-dark.png" style="width:512px;height:512px;">
  </picture>
</p>

**لوحة ويب متقدمة • مبنية على Xray Core**
**هذا المشروع هو نسخة معدلة (fork) من لوحة 3x-ui.**

[![](https://img.shields.io/github/v/release/Incognito-Coder/tx-ui.svg)](https://github.com/Incognito-Coder/tx-ui/releases)
[![](https://img.shields.io/github/actions/workflow/status/Incognito-Coder/tx-ui/release.yml.svg)](#)
[![GO Version](https://img.shields.io/github/go-mod/go-version/Incognito-Coder/tx-ui.svg)](#)
[![Downloads](https://img.shields.io/github/downloads/Incognito-Coder/tx-ui/total.svg)](#)
[![License](https://img.shields.io/badge/license-GPL%20V3-blue.svg?longCache=true)](https://www.gnu.org/licenses/gpl-3.0.en.html)

> **إخلاء مسؤولية:** هذا المشروع مخصص للتعلم والتواصل الشخصي فقط، يرجى عدم استخدامه لأغراض غير قانونية، ويرجى عدم
> استخدامه في بيئة إنتاجية.

**إذا كان هذا المشروع مفيدًا لك، يمكنك دعمه بنجمة**:star2:

**USDT(TON):** ```UQD6dwK0jcZuJfH-xMPu4HcnXru9xMKVIzTy_2oZZm-HZzCl```

## التثبيت والترقية

```sh
bash <(curl -Ls https://raw.githubusercontent.com/Incognito-Coder/tx-ui/master/install.sh)
```

لأجهزة توجيه OpenWrt / صدفة POSIX `sh` (مبنية على musl libc، بدون الحاجة إلى `bash`):

```sh
wget -qO- https://raw.githubusercontent.com/Incognito-Coder/tx-ui/master/install.sh | sh
# أو باستخدام curl:
curl -Ls https://raw.githubusercontent.com/Incognito-Coder/tx-ui/master/install.sh | sh
```

## شهادة SSL

<details>
  <summary>انقر للحصول على تفاصيل شهادة SSL</summary>

### ACME

لإدارة شهادات SSL باستخدام ACME:

1. تأكد من أن نطاقك موجه بشكل صحيح إلى الخادم.
2. قم بتشغيل الأمر `x-ui` في الطرفية، ثم اختر `إدارة شهادات SSL`.
3. ستظهر لك الخيارات التالية:

    - **الحصول على SSL:** للحصول على شهادات SSL.
    - **إلغاء:** لإلغاء شهادات SSL الحالية.
    - **تجديد إجباري:** لفرض تجديد شهادات SSL.
    - **عرض النطاقات الحالية:** لعرض جميع شهادات النطاقات المتاحة على الخادم.
    - **تعيين مسارات الشهادة للوحة:** لتحديد شهادة نطاقك التي ستستخدمها اللوحة.

### Certbot

لتثبيت واستخدام Certbot:

```sh
apt-get install certbot -y
certbot certonly --standalone --agree-tos --register-unsafely-without-email -d yourdomain.com
certbot renew --dry-run
```

### Cloudflare

يتضمن البرنامج النصي للإدارة تطبيقًا مدمجًا لشهادة SSL لـ Cloudflare. لاستخدام هذا البرنامج النصي للتقدم بطلب للحصول على
شهادة، تحتاج إلى ما يلي:

- البريد الإلكتروني المسجل في Cloudflare
- مفتاح API العالمي لـ Cloudflare
- يجب أن يتم توجيه اسم النطاق إلى الخادم الحالي من خلال Cloudflare

**كيفية الحصول على مفتاح API العالمي لـ Cloudflare:**

1. قم بتشغيل الأمر `x-ui` في الطرفية، ثم اختر `شهادة SSL من Cloudflare`.
2. قم بزيارة الرابط: [Cloudflare API Tokens](https://dash.cloudflare.com/profile/api-tokens).
3. انقر على "View Global API Key" (انظر لقطة الشاشة أدناه):
   ![](./media/APIKey1.PNG)
4. قد تحتاج إلى إعادة مصادقة حسابك. بعد ذلك، سيتم عرض مفتاح API (انظر لقطة الشاشة أدناه):
   ![](./media/APIKey2.png)

عند الاستخدام، ما عليك سوى إدخال `اسم النطاق` و`البريد الإلكتروني` و`مفتاح API`. الرسم التوضيحي كما يلي:
![](./media/DetailEnter.png)

</details>

## التثبيت والترقية اليدوي

<details>
  <summary>انقر للحصول على تفاصيل التثبيت اليدوي</summary>

#### الاستخدام

1. لتنزيل أحدث إصدار من الحزمة المضغوطة مباشرة إلى الخادم أو موجه OpenWrt الخاص بك، قم بتشغيل الأمر التالي:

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

# نصيحة: على موجهات OpenWrt ذات مساحة الفلاش المحدودة، انتقل إلى /tmp قبل التنزيل
wget https://github.com/Incognito-Coder/tx-ui/releases/latest/download/x-ui-linux-${XUI_ARCH}.tar.gz
```

2. بمجرد تنزيل الحزمة المضغوطة، قم بتنفيذ الأوامر التالية لتثبيت أو ترقية x-ui (يدعم كل من Linux `systemd` وOpenWrt `procd`):

```sh
# تأكد من تعيين XUI_ARCH كما في الخطوة 1، ثم نفذ داخل مجلد التنزيل:
rm -rf x-ui/ /usr/local/x-ui/ /usr/bin/x-ui
tar zxvf x-ui-linux-${XUI_ARCH}.tar.gz
chmod +x x-ui/x-ui x-ui/bin/* x-ui/x-ui.sh x-ui/x-ui.init 2>/dev/null || true
cp -f x-ui/x-ui.sh /usr/bin/x-ui
mkdir -p /usr/local /etc/x-ui

if [ -f /etc/openwrt_release ] || { [ -x /sbin/procd ] && ! command -v systemctl >/dev/null 2>&1; }; then
  # متطلبات OpenWrt (إن لم تكن مثبتة): opkg update && opkg install ca-bundle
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

## التثبيت باستخدام Docker

<details>
  <summary>انقر للحصول على تفاصيل Docker</summary>

#### الاستخدام

1. **تثبيت Docker:**

   ```bash
   bash <(curl -sSL https://get.docker.com)
   ```

2. **استنساخ مستودع المشروع:**

   ```bash
   git clone https://github.com/Incognito-Coder/tx-ui.git
   cd tx-ui
   ```

3. **بدء الخدمة:**

   ```bash
   docker compose up -d
   ```

أضف علامة `--pull always` لجعل Docker يعيد إنشاء الحاوية تلقائيًا إذا تم سحب صورة أحدث.
راجع https://docs.docker.com/reference/cli/docker/container/run/#pull لمزيد من المعلومات.

**أو**

   ```bash
   docker run -itd \
      -e XRAY_VMESS_AEAD_FORCED=false \
      -v $PWD/db/:/etc/x-ui/ \
      -v $PWD/cert/:/root/cert/ \
      --network=host \
      --restart=unless-stopped \
      --name tx-ui \
      ghcr.io/incognitocoder/tx-ui:latest
   ```

4. **التحديث إلى أحدث إصدار:**

   ```bash
   cd tx-ui
   docker compose down
   docker compose pull tx-ui
   docker compose up -d
   ```

5. **إزالة tx-ui من Docker:**

   ```bash
   docker stop tx-ui
   docker rm tx-ui
   cd --
   rm -r tx-ui
   ```

</details>

## إعدادات Nginx

<details>
  <summary>انقر لتكوين الوكيل العكسي (Reverse Proxy)</summary>

#### وكيل Nginx العكسي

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

#### مسار فرعي لـ Nginx

- تأكد من أن "مسار URI" في إعدادات لوحة `/sub` هو نفسه.
- يجب أن ينتهي `url` في إعدادات اللوحة بـ `/`.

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

## أنظمة التشغيل الموصى بها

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

## المعماريات والأجهزة المدعومة

<details>
  <summary>انقر للحصول على تفاصيل المعماريات والأجهزة المدعومة</summary>

توفر منصتنا التوافق مع مجموعة متنوعة من المعماريات والأجهزة، مما يضمن المرونة عبر بيئات الحوسبة المختلفة. فيما يلي المعماريات الرئيسية التي ندعمها:

- **amd64**: هذه المعمارية السائدة هي المعيار لأجهزة الكمبيوتر الشخصية والخوادم، وتستوعب معظم أنظمة التشغيل الحديثة بسلاسة.

- **x86 / i386**: معتمدة على نطاق واسع في أجهزة الكمبيوتر المكتبية والمحمولة، وتدعم أنظمة Windows و macOS و Linux و FreeBSD و OpenBSD.

- **armv8 / arm64 / aarch64**: مصممة للأجهزة المحمولة والمكتبية والمدمجة الحديثة (Apple Silicon M1/M2/M3/M4، Raspberry Pi 4/5، Orange Pi 3/5، إلخ).

- **armv7 / arm / arm32**: تعمل كمعمارية للأجهزة المحمولة والمدمجة مثل Orange Pi Zero LTS و Orange Pi PC Plus و Raspberry Pi 2/3 وغيرها.

- **armv6 / arm / arm32**: موجهة للأجهزة المدمجة منخفضة الطاقة (Raspberry Pi 1، Raspberry Pi Zero/Zero W).

- **armv5 / arm / arm32**: معمارية أقدم مرتبطة بالأنظمة المدمجة القديمة.

- **mips64 / mips64le / mips32 / mips32le**: معماريات MIPS لأجهزة التوجيه (الراوتر)، وأجهزة الشبكات (منصات OpenWrt/Linux المدمجة) وخوادم المؤسسات.

- **riscv64**: معمارية 64-bit RISC-V المفتوحة للأجهزة المدمجة الحديثة وأجهزة الكمبيوتر أحادية اللوحة (SiFive, Milk-V, StarFive).

- **ppc64 / ppc64le**: معمارية 64-bit PowerPC لخوادم المؤسسات (أنظمة IBM Power).

- **s390x**: تُستخدم هذه المعمارية بشكل شائع في أجهزة الكمبيوتر المركزية من IBM وتوفر أداءً وموثوقية عالية.

- **loong64**: معمارية 64-bit LoongArch لـ منصات Loongson.

</details>

## اللغات

- العربية
- الإنجليزية
- الفارسية
- الصينية التقليدية
- الصينية المبسطة
- اليابانية
- الروسية
- الفيتنامية
- الإسبانية
- الإندونيسية
- الأوكرانية
- التركية
- البرتغالية (البرازيل)

## الميزات

- **العقد البعيدة وعزل الخدمات حسب المنفذ (`/panel/nodes`)**: ربط خوادم خروج خارجية تعمل عبر وكيل `x-ui node` مع إبقاء بيانات العملاء والحصص والانتهاء والاشتراكات مركزية في اللوحة. دعم خدمات معزولة لكل منفذ (`x-ui-node-<port>`) ومجلدات بيانات وسجلات مستقلة (`/etc/x-ui/node-<port>`) لتشغيل عدة لوحات مستقلة على نفس خادم العقدة، ومراقبة أحادية الطلب، وعرض سجلات Xray الحية والمخزنة مؤقتاً للعقد داخل اللوحة.
- **التحكم بالعقد من الطرفية والترحيل الآمن بين SQLite و PostgreSQL**: أوامر CLI مخصصة لإدارة العقد (`x-ui node list|status|start|stop|restart|log|info|uninstall`، الخيار 29) عبر `systemd` و OpenWrt `procd` و Alpine `openrc`، مع التبديل والترحيل المعاملاتي الآمن عبر `x-ui migrate sqlite-to-pg` و `x-ui migrate pg-to-sqlite` و `x-ui migrate test-pg`.
- **محرر قوالب الاشتراك التفاعلي المباشر**: محرر كود متكامل مع معاينة فورية داخل iframe معزول (`/previewSubTemplate`)، وتلوين صيغ Go Template و HTML، والتحقق التلقائي من الأخطاء والتطبيق المباشر بدون الحاجة لإعادة تشغيل اللوحة.
- **دعم محرك قواعد بيانات PostgreSQL (GORM)**: دعم كامل لمحرك PostgreSQL جنباً إلى جنب مع SQLite، مع حوض اتصالات عالي الأداء، يمكن ضبطه عبر `XUI_DB_TYPE=postgres`، أو متغيرات البيئة، أو قائمة الأوامر التفاعلية (`x-ui database` / `x-ui migrate`).
- **نظام متقدم لإدارة صلاحيات الموظفين (RBAC)**: دعم أدوار `admin` و `staff` و `viewer` مع سياسة رفض افتراضية آمنة (fail-closed)، وتقييد الوصول لمنافذ محددة (`AllowedInbounds`)، وقوالب صلاحيات جاهزة، وتغيير كلمة المرور الذاتي (`/panel/setting/updateSelfPassword`)، وحماية آخر مدير، وصفحة خطأ 403 مخصصة.
- **الوصول المباشر لروابط التكوين ورموز QR للمشاهد (Viewer)**: نسخ مباشر لروابط الاتصال (`vless://`، `vmess://`، `trojan://`، `wg://` وغيرها) واستعراض رموز QR من جدول العملاء مباشرة.
- **محلل ملفات WireGuard المتقدم (`wireguard://` و `.conf`)**: رفع مباشر لملفات التكوين `.conf` في نافذة الخروج واستخراج جميع المعلمات تلقائياً.
- **إعادة ضبط المصنع بنقرة واحدة (Factory Reset)**: مسح وإعادة تهيئة قاعدة البيانات بالإعدادات الافتراضية عبر الأمر `x-ui reset` (الخيار 28) أو من إعدادات اللوحة مع إنهاء فوري لجميع الجلسات النشطة.
- **برنامج تشغيل Pure-Go لـ SQLite عند البناء بدون CGO**: معمارية قيادة ثنائية تلقائية (`glebarez/sqlite` في وضع `CGO_ENABLED=0`) لحل مشكلات التجميع المتبادل بدون الحاجة لمجمعات C.
- **واجهة مستخدم عصرية وتحسين التباين والحركات**: وضع فاتح مريح للعين (`#e8edf4`)، وضوح تام للأزرار المعطلة، بطاقات مربعات اختيار تفاعلية، وانتقالات حركية سلسة.
- **دعم بروتوكول AmneziaWG (AWG 3.1)**: تشغيل مدمج وتكامل مع النواة، معلمات تمويه متطورة ضد الفحص العميق للحزم DPI (`jc`, `jmin`, `jmax`, `s1`-`s4`, `h1`-`h4`)، توليد أزواج مفاتيح Curve25519 القياسية وفق RFC 7748، تنزيل ملف الإعدادات `.conf` بنقرة واحدة وروابط `vpn://` / `wireguard://`.
- **بروكسي MTProto مع FakeTLS**: إدارة جانبية مدمجة عبر `mtg` متعدد العملاء، توليد تلقائي لأسرار FakeTLS مع استتار النطاق (`ee...`/`dd...`)، روابط اتصال تلغرام مباشرة (`tg://proxy`, `t.me/proxy`) ورموز QR.
- **تطبيق نقاط النهاية External Proxy**: تطبيق نطاق ومنفذ البروكسي الخارجي مباشرة في ملفات `.conf` لـ WireGuard و AmneziaWG (`Endpoint = dest:port`) وروابط `vpn://` / `wireguard://` وروابط تلغرام `tg://proxy`.
- **توثيق REST API تفاعلي داخل اللوحة (`/panel/docs`)**: تصفح المسارات، والبحث، ونسخ نقاط النهاية مع نماذج أكواد حية (cURL، وبايثون، ونود) مباشرة داخل واجهة الويب.
- **استعادة تلقائية ويدوية لحالة التكوين**: فحص أولي للتحقق من صحة التكوين، واكتشاف فوري لانهيار النواة مع استعادة تلقائية إلى `config.json.last_working` لتفادي انقطاع الخدمة.
- **تحديث نواة Xray إلى v26.11.9**: دعم بصمة الإصبع الحديثة `hellochrome_155` وخيارات uTLS المتقدمة، وتوسيع حماية منع تسريب TUN عبر WFP (شاملة all، وallexceptlan، وicmp، والمنافذ، ونطاقات المنافذ، وبادئات CIDR)، وقواعد `finalRules` لخروج Freedom مع معلمات `delay` و`logLevel`، وتحسينات نقل XDRIVE لـ Google Drive مع حلقات مسخنة مسبقاً، ورفع حدود تزامن Mux الافتراضية (128 / 1024).
- **توليد وحفظ بيانات اعتماد معزولة لكل بروتوكول**: حقول ومولدات مخصصة لـ Trojan، وShadowsocks 2022 (توليد مفاتيح Base64 قياسية 16/32 بايت مع تصحيح تلقائي)، وMASQUE، وHysteria، وMTProto، وWireGuard/AmneziaWG.
- **إدارة الأجهزة المتصلة**: تتبع الأجهزة المتصلة لكل عميل (IP، نظام التشغيل، تطبيق العميل، وآخر ظهور) مع إمكانية مسح السجل.
- **صحة وصيانة قاعدة بيانات SQLite**: فحص سلامة مباشر في اللوحة، واقتطاع سجل WAL، وتحسين PRAGMA، وضغط المساحة عبر VACUUM، وتنظيف السجلات المعزولة.
- فرض تثبيت اللوحة عبر HTTPS
- مراقبة حالة النظام (استخدام المعالج، الذاكرة، القرص، اتصالات TCP/UDP، وحركة المرور المباشرة)
- البحث والتصفية داخل جميع الاتصالات الواردة والعملاء
- سمات المظهر: الداكن، والداكن الفائق (Ultra Dark)، والفاتح
- يدعم تعدد المستخدمين وتعدد البروتوكولات: VMess و VLESS و Trojan و Shadowsocks و WireGuard و AmneziaWG (AWG 3.1) و MTProto (FakeTLS) و MASQUE و Hysteria و Tunnel و Socks و HTTP
- يدعم بروتوكولات XTLS الأصلية: RPRX-Direct و Vision و REALITY
- إحصائيات حركة المرور، وحدود حركة المرور، وحدود وقت انتهاء الصلاحية
- قوالب تكوين Xray قابلة للتخصيص
- يدعم الوصول إلى اللوحة عبر HTTPS (اسم نطاق + شهادة SSL)
- يدعم طلب شهادة SSL بنقرة واحدة والتجديد التلقائي
- دعم كامل للتعريب والترجمة بنسبة 100% عبر 13 لغة
- يدعم تصدير/استيراد قاعدة البيانات من اللوحة
- محدث تطبيقات مدمج

## إعدادات اللوحة الافتراضية

<details>
  <summary>انقر للحصول على تفاصيل الإعدادات الافتراضية</summary>

### اسم المستخدم وكلمة المرور والمنفذ ومسار الويب الأساسي

إذا اخترت عدم تعديل هذه الإعدادات، فسيتم إنشاؤها بشكل عشوائي (لا ينطبق هذا على Docker).

**الإعدادات الافتراضية لـ Docker:**

- **اسم المستخدم:** admin
- **كلمة المرور:** admin
- **المنفذ:** 2053

### إدارة قاعدة البيانات:

يمكنك إجراء نسخ احتياطي واستعادة لقاعدة البيانات بسهولة مباشرة من اللوحة.

- **مسار قاعدة البيانات:**
    - `/etc/x-ui/x-ui.db`

### مسار الويب الأساسي

1. **إعادة تعيين مسار الويب الأساسي:**
    - افتح الطرفية الخاصة بك.
    - قم بتشغيل الأمر `x-ui`.
    - حدد خيار `إعادة تعيين مسار الويب الأساسي`.

2. **إنشاء أو تخصيص المسار:**
    - سيتم إنشاء المسار بشكل عشوائي، أو يمكنك إدخال مسار مخصص.

3. **عرض الإعدادات الحالية:**
    - لعرض إعداداتك الحالية، استخدم الأمر `x-ui settings` في الطرفية أو `عرض الإعدادات الحالية` في `x-ui`.

### توصية أمنية:

- لتعزيز الأمان، استخدم كلمة طويلة وعشوائية في بنية عنوان URL الخاص بك.

**أمثلة:**

- `http://ip:port/*webbasepath*/panel`
- `http://domain:port/*webbasepath*/panel`

</details>

## تقييد IP

<details>
  <summary>انقر للحصول على تفاصيل تقييد IP</summary>

#### الاستخدام

**ملاحظة:** لن يعمل تقييد IP بشكل صحيح عند استخدام نفق IP.

لتمكين وظيفة تقييد IP، تحتاج إلى تثبيت `fail2ban` والملفات المطلوبة باتباع الخطوات التالية:

1. قم بتشغيل الأمر `x-ui` في الطرفية، ثم اختر `إدارة تقييد IP`.
2. سترى الخيارات التالية:

    - **تغيير مدة الحظر:** ضبط مدة الحظر.
    - **رفع الحظر عن الجميع:** رفع جميع عمليات الحظر الحالية.
    - **التحقق من السجلات:** مراجعة السجلات.
    - **حالة Fail2ban:** التحقق من حالة `fail2ban`.
    - **إعادة تشغيل Fail2ban:** إعادة تشغيل خدمة `fail2ban`.
    - **إلغاء تثبيت Fail2ban:** إلغاء تثبيت Fail2ban مع التكوين.

3. أضف مسارًا لسجل الوصول على اللوحة عن طريق تعيين `تكوينات Xray/سجل/سجل الوصول` إلى `./access.log` ثم احفظ وأعد تشغيل
   xray.

</details>

## بوت تليجرام

<details>
  <summary>انقر للحصول على تفاصيل بوت تليجرام</summary>

#### الاستخدام

تدعم لوحة الويب حركة المرور اليومية، وتسجيل الدخول إلى اللوحة، والنسخ الاحتياطي لقاعدة البيانات، وحالة النظام، ومعلومات
العميل، وغيرها من الإشعارات والوظائف من خلال بوت تليجرام. لاستخدام البوت، تحتاج إلى تعيين المعلمات المتعلقة بالبوت في
اللوحة، بما في ذلك:

- توكن تليجرام
- معرف (معرفات) دردشة المسؤول
- وقت الإشعار (بصيغة cron)
- إشعار تاريخ انتهاء الصلاحية
- إشعار سقف حركة المرور
- النسخ الاحتياطي لقاعدة البيانات
- إشعار تحميل وحدة المعالجة المركزية

**صيغة مرجعية:**

- `30 * * * * *` - إشعار في الثانية 30 من كل دقيقة
- `0 */10 * * * *` - إشعار في الثانية الأولى من كل 10 دقائق
- `@hourly` - إشعار كل ساعة
- `@daily` - إشعار يومي (00:00 صباحًا)
- `@weekly` - إشعار أسبوعي
- `@every 8h` - إشعار كل 8 ساعات

### ميزات بوت تليجرام

- تقارير دورية
- إشعار تسجيل الدخول
- إشعار عتبة وحدة المعالجة المركزية
- عتبة لوقت انتهاء الصلاحية وحركة المرور للإبلاغ مسبقًا
- دعم قائمة تقارير العميل إذا تمت إضافة اسم مستخدم تليجرام الخاص بالعميل إلى تكوينات المستخدم
- دعم تقرير حركة مرور تليجرام الذي يتم البحث عنه باستخدام UUID (VMESS/VLESS) أو كلمة المرور (TROJAN) - بشكل مجهول
- بوت قائم على القائمة
- البحث عن عميل عن طريق البريد الإلكتروني (للمسؤول فقط)
- التحقق من جميع الاتصالات الواردة
- التحقق من حالة الخادم
- التحقق من المستخدمين المستنفدين
- تلقي نسخة احتياطية عند الطلب وفي التقارير الدورية
- بوت متعدد اللغات

### إعداد بوت تليجرام

- ابدأ [Botfather](https://t.me/BotFather) في حساب تليجرام الخاص بك:
  ![Botfather](./media/botfather.png)

- أنشئ بوتًا جديدًا باستخدام الأمر /newbot: سيطرح عليك سؤالين، اسم واسم مستخدم لبوتك. لاحظ أن اسم المستخدم يجب أن ينتهي
  بكلمة "bot".
  ![Create new bot](./media/newbot.png)

- ابدأ البوت الذي أنشأته للتو. يمكنك العثور على رابط البوت الخاص بك هنا.
  ![token](./media/token.png)

- أدخل لوحتك وقم بتكوين إعدادات بوت تليجرام كما هو موضح أدناه:
  ![Panel Config](./media/panel-bot-config.png)

أدخل توكن البوت الخاص بك في حقل الإدخال رقم 3.
أدخل معرف المستخدم في حقل الإدخال رقم 4. ستكون حسابات تليجرام التي تحمل هذا المعرف هي مسؤول البوت. (يمكنك إدخال أكثر من
واحد، فقط افصل بينها بـ ,)

- كيف تحصل على معرف مستخدم تليجرام؟ استخدم هذا [البوت](https://t.me/useridinfobot)، ابدأ البوت وسيعطيك معرف مستخدم
  تليجرام.
  ![User ID](./media/user-id.png)

</details>

## مسارات API

<details>
  <summary>انقر للحصول على تفاصيل مسارات API</summary>

#### التوثيق الكامل

- **توثيق تفاعلي داخل اللوحة:** متاح مباشرة عبر الرابط `/panel/docs` في واجهة لوحة تحكم TX-UI.
- **مواصفات API الكاملة وأمثلة التعليمات البرمجية:** راجع [API.md](API.md)
- [مجموعة Postman](https://www.postman.com/incognito-coder/tx-ui/collection/q1l5l0u/tx-ui)
- المصادقة: إرسال طلب `POST /login` ببيانات `{ "username": "admin", "password": "..." }` لتعيين ملف تعريف الارتباط للجلسة.

#### API العملاء (`/panel/api/clients`)

| الطريقة | المسار | الإجراء |
|:-------:|--------|---------|
| `GET` | `"/list"` | الحصول على جميع العملاء مع التفاصيل وروابط الاتصالات الواردة |
| `GET` | `"/get/:id"` | الحصول على بيانات عميل محدد بالمعرف |
| `POST` | `"/create"` | إنشاء عميل جديد ببيانات اعتماد البروتوكولات (`password`, `ssPassword`, `masquePass`, `auth`, `secret`, `privateKey`, `publicKey`, `preSharedKey`) |
| `POST` | `"/bulkCreate"` | إنشاء عملاء بشكل جماعي |
| `POST` | `"/update/:id"` | تحديث تكوين العميل |
| `POST` | `"/del/:id"` | حذف العميل |
| `POST` | `"/bulkDel"` | حذف جماعي للعملاء |
| `POST` | `"/:id/toggle"` | تمكين أو تعطيل العميل |
| `GET` | `"/:id/links"` | الحصول على الاتصالات الواردة المرتبطة بالعميل |
| `POST` | `"/:id/addLink"` | ربط العميل باتصال وارد |
| `POST` | `"/:id/setLinks"` | تعيين جميع الاتصالات الواردة المرتبطة بالعميل |
| `POST` | `"/:id/removeLink/:inboundId"` | إزالة الارتباط باتصال وارد محدد |
| `GET` | `"/:id/traffic"` | الحصول على إحصائيات حركة المرور في الوقت الفعلي |
| `POST` | `"/:id/resetTraffic"` | إعادة تعيين حركة مرور العميل |
| `POST` | `"/resetAllTraffics"` | إعادة تعيين حركة مرور جميع العملاء |
| `POST` | `"/delDepleted"` | حذف جميع العملاء المستنفدين أو منتهيي الصلاحية |
| `GET` | `"/:id/devices"` | سجل الأجهزة المتصلة (IP، تطبيق العميل، النظام) |
| `POST` | `"/:id/clearDevices"` | مسح سجل الأجهزة المتصلة |

#### API الاتصالات الواردة (`/panel/api/inbounds`)

| الطريقة | المسار | الإجراء |
|:-------:|--------|---------|
| `GET` | `"/list"` | الحصول على جميع الاتصالات الواردة |
| `GET` | `"/get/:id"` | الحصول على اتصال وارد بالمعرف |
| `GET` | `"/getClientTraffics/:email"` | الحصول على حركة مرور العميل بالبريد الإلكتروني |
| `GET` | `"/getClientTrafficsById/:id"` | الحصول على حركة مرور العميل بالمعرف |
| `POST` | `"/add"` | إضافة اتصال وارد جديد |
| `POST` | `"/del/:id"` | حذف اتصال وارد |
| `POST` | `"/update/:id"` | تحديث اتصال وارد |
| `POST` | `"/reorder"` | إعادة ترتيب الاتصالات الواردة |
| `POST` | `"/clientIps/:email"` | سجل عناوين IP للعميل |
| `POST` | `"/clearClientIps/:email"` | مسح سجل عناوين IP للعميل |
| `POST` | `"/updateClientTraffic/:email"` | تعديل حركة مرور العميل يدوياً (بالبايت) |
| `POST` | `"/:id/resetClientTraffic/:email"` | إعادة تعيين حركة مرور العميل في اتصال وارد |
| `POST` | `"/resetAllTraffics"` | إعادة تعيين حركة مرور جميع الاتصالات الواردة |
| `POST` | `"/resetAllClientTraffics/:id"` | إعادة تعيين حركة مرور جميع العملاء في اتصال وارد (-1: الكل) |
| `POST` | `"/delDepletedClients/:id"` | حذف العملاء المستنفدين في اتصال وارد (-1: الكل) |
| `POST` | `"/onlines"` | الحصول على قائمة ببريد المستخدمين المتصلين |
| `POST` | `"/depleted"` | الحصول على قائمة ببريد المستخدمين المستنفدين |
| `POST` | `"/disabled"` | الحصول على قائمة ببريد المستخدمين المعطلين |

#### API الخادم والنظام (`/panel/api/server`)

| الطريقة | المسار | الإجراء |
|:-------:|--------|---------|
| `GET` | `"/status"` | حالة المعالج، والذاكرة، والقرص، وحالة نواة Xray |
| `POST` | `"/restartXrayService"` | إعادة تشغيل خدمة نواة Xray |
| `POST` | `"/stopXrayService"` | إيقاف خدمة نواة Xray |
| `POST` | `"/rollbackXrayConfig"` | استعادة تكوين Xray لآخر حالة عمل سليمة |
| `GET` | `"/getRollbackStatus"` | حالة وسبب التراجع عن التكوين |
| `GET` | `"/getXrayVersion"` | إصدار نواة Xray المثبت |
| `GET` | `"/getConfigJson"` | الحصول على ملف config.json النشط |
| `GET` | `"/getDb"` | تنزيل نسخة احتياطية لقاعدة البيانات SQLite |
| `POST` | `"/importDB"` | استعادة قاعدة البيانات من ملف .db |
| `POST` | `"/logs/:count"` | عرض سجلات لوحة التحكم |
| `POST` | `"/xraylogs/:count"` | عرض سجلات نواة Xray |
| `GET` | `"/getNewUUID"` | توليد UUID v4 عشوائي |
| `GET` | `"/getNewX25519Cert"` | توليد زوج مفاتيح Reality X25519 |
| `POST` | `"/installPanel"` | تحديث أو تثبيت حزمة لوحة التحكم |

#### API الإعدادات وصيانة قاعدة البيانات (`/panel/setting`)

| الطريقة | المسار | الإجراء |
|:-------:|--------|---------|
| `POST` | `"/all"` | الحصول على جميع إعدادات اللوحة |
| `POST` | `"/update"` | حفظ وتحديث إعدادات اللوحة |
| `POST` | `"/restartPanel"` | إعادة تشغيل عملية الويب للوحة بأمان |
| `POST` | `"/dbStatus"` | فحص حجم قاعدة البيانات وسجل WAL وسلامتها |
| `POST` | `"/optimizeDatabase"` | تحسين قاعدة البيانات (اقتطاع WAL و PRAGMA optimize) |
| `POST` | `"/vacuumDatabase"` | استعادة مساحة القرص عبر تفريغ VACUUM |
| `POST` | `"/cleanDatabase"` | فحص وتنظيف الصفوف المعزولة أو التالفة |

#### API تكوين Xray المتقدم (`/panel/xray`)

| الطريقة | المسار | الإجراء |
|:-------:|--------|---------|
| `POST` | `"/"` | الحصول على تكوين قالب Xray JSON المتقدم |
| `POST` | `"/update"` | التحقق من صحة وحفظ التكوين المتقدم |
| `POST` | `"/rollback"` | التراجع إلى آخر تكوين صالح للعمل |
| `GET` | `"/getRollbackStatus"` | الحصول على مؤشر وسبب التراجع |
| `POST` | `"/testOutbound"` | اختبار اتصال وزمن استجابة المسارات الصادرة |
| `GET` | `"/getOutboundsTraffic"` | إجمالي حركة المرور لكل مسار صادر |
| `POST` | `"/resetOutboundsTraffic"` | إعادة تعيين عدادات حركة المرور الصادرة |

</details>

## متغيرات البيئة

<details>
  <summary>انقر للحصول على تفاصيل متغيرات البيئة</summary>

#### الاستخدام

| المتغير        |   النوع   | الافتراضي   |
|----------------|:---------:|:------------|
| XUI_LOG_LEVEL  |  "debug"  | "info"      | "warn" | "error" | "info"        |
| XUI_DEBUG      | `boolean` | `false`     |
| XUI_BIN_FOLDER | `string`  | "bin"       |
| XUI_DB_FOLDER  | `string`  | "/etc/x-ui" |
| XUI_LOG_FOLDER | `string`  | "/var/log"  |

مثال:

```sh
XUI_BIN_FOLDER="bin" XUI_DB_FOLDER="/etc/x-ui" go build main.go
```

</details>

## واجهة المستخدم للاشتراك

يمكنك استخدام هذا المستودع لإنشاء واجهة مستخدم للاشتراك
للوحتك [TX-UI Theming Hub](https://github.com/Incognito-Coder/TX-ThemeHub)

## إقرار

- [Iran v2ray rules](https://github.com/chocolate4u/Iran-v2ray-rules) (الترخيص: **GPL-3.0**): _قواعد توجيه محسنة لـ
  v2ray/xray وعملاء v2ray/xray مع نطاقات إيرانية مدمجة وتركيز على الأمان وحظر الإعلانات._
- [Russia v2ray rules](https://github.com/runetfreedom/russia-v2ray-rules-dat) (الترخيص: **GPL-3.0**): _يحتوي هذا
  المستودع على قواعد توجيه V2Ray محدثة تلقائيًا بناءً على بيانات النطاقات والعناوين المحظورة في روسيا._

## Star History

[![Star History Chart](https://api.star-history.com/chart?repos=incognito-coder/tx-ui&type=date&legend=bottom-right)](https://www.star-history.com/?repos=incognito-coder%2Ftx-ui&type=date&legend=bottom-right)
