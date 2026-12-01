[فارسی](/README.fa_IR.md) | [انگلیسی](/README.md) | [چینی](/README.zh_CN.md) | [اسپانیایی](/README.es_ES.md) | [روسی](/README.ru_RU.md)

<p align="center">
  <picture>
    <img alt="tx-ui" src="./media/tx-ui-dark.png" style="width:512px;height:512px;">
  </picture>
</p>

**یک پنل وب پیشرفته • ساخته شده بر روی هسته Xray**
**این پروژه یک فورک از پنل 3x-ui است.**

[![](https://img.shields.io/github/v/release/Incognito-Coder/tx-ui.svg)](https://github.com/Incognito-Coder/tx-ui/releases)
[![](https://img.shields.io/github/actions/workflow/status/Incognito-Coder/tx-ui/release.yml.svg)](#)
[![GO Version](https://img.shields.io/github/go-mod/go-version/Incognito-Coder/tx-ui.svg)](#)
[![Downloads](https://img.shields.io/github/downloads/Incognito-Coder/tx-ui/total.svg)](#)
[![License](https://img.shields.io/badge/license-GPL%20V3-blue.svg?longCache=true)](https://www.gnu.org/licenses/gpl-3.0.en.html)

> **سلب مسئولیت:** این پروژه فقط برای یادگیری و ارتباطات شخصی است، لطفاً از آن برای مقاصد غیرقانونی استفاده نکنید، لطفاً
> از آن در محیط عملیاتی (production) استفاده نکنید.

**اگر این پروژه برای شما مفید بود، ممکن است بخواهید به آن یک ستاره بدهید**:star2:

**USDT(TON):** ```UQD6dwK0jcZuJfH-xMPu4HcnXru9xMKVIzTy_2oZZm-HZzCl```

## نصب و ارتقا

```sh
bash <(curl -Ls https://raw.githubusercontent.com/Incognito-Coder/tx-ui/master/install.sh)
```

برای روترهای OpenWrt و شل POSIX `sh` (مبتنی بر musl libc، بدون نیاز به `bash`):

```sh
wget -qO- https://raw.githubusercontent.com/Incognito-Coder/tx-ui/master/install.sh | sh
# یا با curl:
curl -Ls https://raw.githubusercontent.com/Incognito-Coder/tx-ui/master/install.sh | sh
```

## گواهی SSL

<details>
  <summary>برای جزئیات گواهی SSL کلیک کنید</summary>

### ACME

برای مدیریت گواهی‌های SSL با استفاده از ACME:

1. اطمینان حاصل کنید که دامنه شما به درستی به سرور متصل شده است.
2. دستور `x-ui` را در ترمینال اجرا کنید، سپس `مدیریت گواهی SSL` را انتخاب کنید.
3. گزینه‌های زیر به شما نمایش داده می‌شود:

    - **دریافت SSL:** دریافت گواهی‌های SSL.
    - **لغو:** لغو گواهی‌های SSL موجود.
    - **تمدید اجباری:** تمدید اجباری گواهی‌های SSL.
    - **نمایش دامنه‌های موجود:** نمایش تمام گواهی‌های دامنه موجود در سرور.
    - **تنظیم مسیرهای گواهی برای پنل:** مشخص کردن گواهی دامنه شما برای استفاده توسط پنل.

### Certbot

برای نصب و استفاده از Certbot:

```sh
apt-get install certbot -y
certbot certonly --standalone --agree-tos --register-unsafely-without-email -d yourdomain.com
certbot renew --dry-run
```

### Cloudflare

اسکریپت مدیریت شامل یک برنامه داخلی برای درخواست گواهی SSL از Cloudflare است. برای استفاده از این اسکریپت جهت درخواست
گواهی، به موارد زیر نیاز دارید:

- ایمیل ثبت‌شده در Cloudflare
- کلید API سراسری (Global API Key) Cloudflare
- نام دامنه باید از طریق Cloudflare به سرور فعلی متصل شده باشد

**چگونه کلید API سراسری Cloudflare را دریافت کنیم:**

1. دستور `x-ui` را در ترمینال اجرا کنید، سپس `گواهی SSL کلودفلر` را انتخاب کنید.
2. از این لینک بازدید کنید: [توکن‌های API کلودفلر](https://dash.cloudflare.com/profile/api-tokens).
3. روی "View Global API Key" کلیک کنید (تصویر زیر را ببینید):
   ![](media/APIKey1.PNG)
4. ممکن است نیاز به احراز هویت مجدد حساب خود داشته باشید. پس از آن، کلید API نمایش داده خواهد شد (تصویر زیر را ببینید):
   ![](media/APIKey2.png)

هنگام استفاده، فقط `نام دامنه`، `ایمیل`، و `کلید API` خود را وارد کنید. نمودار به شرح زیر است:
![](media/DetailEnter.png)


</details>

## نصب و ارتقا دستی

<details>
  <summary>برای جزئیات نصب دستی کلیک کنید</summary>

#### نحوه استفاده

1. برای دانلود آخرین نسخه بسته فشرده به طور مستقیم روی سرور یا روتر OpenWrt خود، دستور زیر را اجرا کنید:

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

# نکته: در روترهای OpenWrt با حافظه فلش محدود، قبل از دانلود دستور cd /tmp را اجرا کنید
wget https://github.com/Incognito-Coder/tx-ui/releases/latest/download/x-ui-linux-${XUI_ARCH}.tar.gz
```

2. پس از دانلود بسته فشرده، دستورات زیر را برای نصب یا ارتقا x-ui اجرا کنید (پشتیبانی از لینوکس `systemd` و روتر OpenWrt `procd`):

```sh
# با فرض تنظیم بودن XUI_ARCH از مرحله 1، در مسیر فایل دانلود شده اجرا کنید:
rm -rf x-ui/ /usr/local/x-ui/ /usr/bin/x-ui
tar zxvf x-ui-linux-${XUI_ARCH}.tar.gz
chmod +x x-ui/x-ui x-ui/bin/* x-ui/x-ui.sh x-ui/x-ui.init 2>/dev/null || true
cp -f x-ui/x-ui.sh /usr/bin/x-ui
mkdir -p /usr/local /etc/x-ui

if [ -f /etc/openwrt_release ] || { [ -x /sbin/procd ] && ! command -v systemctl >/dev/null 2>&1; }; then
  # پیش‌نیاز OpenWrt (در صورت نبود): opkg update && opkg install ca-bundle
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

## نصب با Docker

<details>
  <summary>برای جزئیات Docker کلیک کنید</summary>

#### نحوه استفاده

1. **نصب Docker:**

   ```sh
   bash <(curl -sSL https://get.docker.com)
   ```

2. **کلون کردن ریپازیتوری پروژه:**

   ```sh
   git clone https://github.com/Incognito-Coder/tx-ui.git
   cd tx-ui
   ```

3. **شروع سرویس:**

   ```sh
   docker compose up -d
   ```

فلگ `--pull always` را اضافه کنید تا داکر در صورت کشیده شدن یک ایمیج جدیدتر، کانتینر را به طور خودکار بازسازی کند.
برای اطلاعات بیشتر به https://docs.docker.com/reference/cli/docker/container/run/#pull مراجعه کنید.

**یا**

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

4. **به‌روزرسانی به آخرین نسخه:**

   ```sh
   cd tx-ui
   docker compose down
   docker compose pull tx-ui
   docker compose up -d
   ```

5. **حذف tx-ui از Docker:**

   ```sh
   docker stop tx-ui
   docker rm tx-ui
   cd --
   rm -r tx-ui
   ```

</details>

## تنظیمات Nginx

<details>
  <summary>برای تنظیمات پراکسی معکوس کلیک کنید</summary>

#### پراکسی معکوس Nginx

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

#### زیرمسیر Nginx

- اطمینان حاصل کنید که "مسیر URI" در تنظیمات پنل `/sub` یکسان باشد.
- `url` در تنظیمات پنل باید با `/` خاتمه یابد.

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

## سیستم‌عامل‌های پیشنهادی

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

## معماری‌ها و دستگاه‌های پشتیبانی شده

<details>
  <summary>برای جزئیات معماری‌ها و دستگاه‌های پشتیبانی شده کلیک کنید</summary>

پلتفرم ما با طیف متنوعی از معماری‌ها و دستگاه‌ها سازگاری دارد و انعطاف‌پذیری را در محیط‌های مختلف محاسباتی تضمین می‌کند.
معماری‌های کلیدی که ما پشتیبانی می‌کنیم به شرح زیر است:

- **amd64**: این معماری رایج، استاندارد کامپیوترهای شخصی و سرورها است و اکثر سیستم‌عامل‌های مدرن را به راحتی پشتیبانی می‌کند.

- **x86 / i386**: این معماری که به طور گسترده در کامپیوترهای رومیزی و لپ‌تاپ‌ها استفاده می‌شود، از پشتیبانی وسیع سیستم‌عامل‌ها و برنامه‌های کاربردی از جمله ویندوز، macOS، لینوکس، FreeBSD و OpenBSD برخوردار است.

- **armv8 / arm64 / aarch64**: این معماری برای دستگاه‌های مدرن موبایل، دسکتاپ و توکار (Apple Silicon M1/M2/M3/M4، Raspberry Pi 4/5، Orange Pi 3/5 و غیره) طراحی شده است.

- **armv7 / arm / arm32**: این معماری برای دستگاه‌های موبایل و توکار مانند Orange Pi Zero LTS، Orange Pi PC Plus، Raspberry Pi 2/3 و غیره کاربرد دارد.

- **armv6 / arm / arm32**: برای دستگاه‌های توکار کم‌مصرف (Raspberry Pi 1، Raspberry Pi Zero/Zero W).

- **armv5 / arm / arm32**: یک معماری قدیمی‌تر که عمدتاً با سیستم‌های توکار اولیه مرتبط است.

- **mips64 / mips64le / mips32 / mips32le**: معماری‌های MIPS برای روترها، تجهیزات شبکه (پلتفرم‌های OpenWrt/لینوکس توکار) و سرورها.

- **riscv64**: معماری ۶۴ بیتی متن‌باز RISC-V برای سخت‌افزارهای مدرن توکار و کامپیوترهای تک‌بردی (SiFive، Milk-V، StarFive).

- **ppc64 / ppc64le**: معماری ۶۴ بیتی PowerPC برای سرورهای سازمانی (سیستم‌های IBM Power).

- **s390x**: این معماری معمولاً در کامپیوترهای مین‌فریم IBM استفاده می‌شود و عملکرد و قابلیت اطمینان بالایی را ارائه می‌دهد.

- **loong64**: معماری ۶۴ بیتی LoongArch برای پلتفرم‌های Loongson.

</details>

## زبان‌ها

- عربی
- انگلیسی
- فارسی
- چینی سنتی
- چینی ساده‌شده
- ژاپنی
- روسی
- ویتنامی
- اسپانیایی
- اندونزیایی
- اوکراینی
- ترکی
- پرتغالی (برزیل)

## ویژگی‌ها

- **نودهای راه دور و پشتیبانی از چند پنل روی یک سرور (`/panel/nodes`)**: اتصال سرورهای خروجی خارجی با اجرای ایجنت سبک `x-ui node` در حالی که مدیریت کاربران، سهمیه ترافیک، زمان انقضا، محدودیت آنلاین و سابسکریپشن‌ها به صورت متمرکز روی پنل اصلی انجام می‌شود. پشتیبانی از نام سرویس مبتنی بر پورت (`x-ui-node-<port>`) و جداسازی کامل مسیر داده، پیکربندی و لاگ (`/etc/x-ui/node-<port>`) برای اجرای هم‌زمان چند پنل مستقل روی یک سرور نود، تله‌متری تک‌رفت‌وبرگشتی و ثبت دسته‌ای ترافیک، و نمایش لحظه‌ای لاگ‌های Xray نود داخل پنل.
- **کنترل کامل نود از ترمینال و مهاجرت ایمن SQLite ↔ PostgreSQL**: مدیریت نودهای تک‌پورت و چندپورت از طریق ترمینال (`x-ui node list|status|start|stop|restart|enable|disable|log|info|uninstall` و گزینه ۲۹ منو) روی systemd، OpenWrt `procd` و Alpine `openrc`. انتقال ایمن داده‌ها و جابه‌جایی بین دیتابیس‌ها با دستورات `x-ui migrate sqlite-to-pg`، `x-ui migrate pg-to-sqlite` و `x-ui migrate test-pg` همراه با تست اتصال پیش از تغییر فایل `.env` و حفظ دقیق مقادیر بولین.
- **ویرایشگر زنده قالب سابسکریپشن درون پنل**: ویرایشگر پیشرفته با قابلیت آپلود فایل قالب (`sub.html`/`.tpl`)، پیش‌نمایش زنده در لحظه (`/previewSubTemplate`)، هایلایت کدهای HTML و تگ‌های Go Template، اعتبارسنجی سینتکس و ذخیره و اعمال آنی بدون نیاز به ریستارت پنل.
- **پشتیبانی از دیتابیس PostgreSQL (GORM)**: پشتیبانی کامل از دیتابیس پستگرس در کنار اس‌کیولایت با استخر اتصالات با کارایی بالا، قابل تنظیم از طریق `XUI_DB_TYPE=postgres`، متغیرهای محیطی یا منوی CLI (`x-ui database` / `x-ui migrate`).
- **مدیریت پیشرفته نقش‌ها و دسترسی‌های پرسنل (RBAC)**: سیستم کنترل دسترسی با نقش‌های `admin`، `staff` و `viewer` با سیاست پیش‌فرض بسته (fail-closed)، پیش‌تنظیمات سریع مجوزها، انتخاب چندگانه ورودی‌های مجاز (`AllowedInbounds`)، مجوزهای تفکیک‌شده (لاگ‌ها، بکاپ/ریستور، کنترل Xray، آپدیت Geo، ریست ترافیک، مشاهده لینک‌ها)، تغییر رمز عبور شخصی (`/panel/setting/updateSelfPassword`)، محافظت از آخرین ادمین و صفحه اختصاصی خطای ۴۰۳.
- **دسترسی مستقیم بیننده (Viewer) به لینک‌های اتصال و QR**: کپی سریع URIهای کانفیگ (`vless://`، `vmess://`، `trojan://`، `wg://` و...) و مشاهده کدهای QR ورودی‌های متصل مستقیم از جدول کلاینت‌ها.
- **پارس خودکار کانفیگ وایرگارد (`wireguard://` و `.conf`)**: امکان آپلود مستقیم فایل `.conf` در مودال خروجی‌ها (Outbounds) و استخراج و جایگذاری خودکار تمامی فیلدهای وایرگارد.
- **بازنشانی به تنظیمات کارخانه (Factory Reset) با یک کلیک**: پاکسازی و ایجاد مجدد پایگاه‌داده با ادمین پیش‌فرض در CLI (`x-ui reset` / گزینه ۲۸) و تنظیمات پنل تحت بخش نگهداری پایگاه داده، همراه با نابودی فوری سشن و نشست‌های فعال.
- **درایور Pure-Go برای SQLite در کامپایل با CGO_ENABLED=0**: معماری دو درایوره خودکار بر اساس تگ‌های کامپایل (`glebarez/sqlite` در حالت بدون CGO)، رفع کامل ارورهای مربوط به نبود کامپایلر C در کراس‌کامپایل.
- **رابط کاربری روان و بهینه‌شده**: زمینه ملایم خاکستری در حالت روشن (`#e8edf4`) جهت جلوگیری از خستگی چشم، وضوح بالای دکمه‌های غیرفعال در تم روشن، چک‌باکس‌های کارتی، حذف افکت‌های blur سنگین روی کارت‌ها و تایمرهای هوشمند بدون بار اضافه روی مرورگر، و هماهنگی کامل ابزارک‌های موبایل در صفحات نودها، ورودی‌ها و کاربران.
- **پشتیبانی از پروتکل امنزیا (AmneziaWG AWG 3.1)**: اجرای بومی و یکپارچه‌سازی با هسته، پارامترهای مبهم‌سازی پیشرفته ضد فیلترینگ (`jc`, `jmin`, `jmax`, `s1`-`s4`, `h1`-`h4`)، تولید جفت‌کلید Curve25519 استاندارد RFC 7748، دانلود فایل کانفیگ `.conf` با یک کلیک و لینک‌های موبایل (`vpn://`, `wireguard://`).
- **پروکسی MTProto با FakeTLS**: رانر جانبی چندکاربره بومی `mtg`، تولید خودکار سکرت‌های FakeTLS با دامنه استتار (`ee...`/`dd...`)، لینک‌های اتصال مستقیم تلگرام (`tg://proxy`, `t.me/proxy`) و کدهای QR.
- **اعمال آدرس و پورت External Proxy**: اعمال خودکار آدرس و پورت پروکسی خارجی در کانفیگ‌های WireGuard و AmneziaWG، لینک‌های `vpn://` / `wireguard://` و لینک‌های تلگرام `tg://proxy`.
- **مستندات تعاملی API درون پنل (`/panel/docs`)**: بررسی، جستجو، کپی نقاط پایانی و مشاهده نمونه کدهای زنده cURL، پایتون و نود در خود رابط وب.
- **بازگردانی خودکار و دستی وضعیت پیکربندی**: اعتبارسنجی پیش‌پرواز، تشخیص فوری خروج هسته و بازگشت خودکار به `config.json.last_working` جهت جلوگیری از قطعی سرویس.
- **هسته به‌روز Xray (نسخه v26.11.9)**: پشتیبانی از فینگرپرینت جدید `hellochrome_155` و گزینه‌های مدرن uTLS، گسترش قوانین محافظت از نشت در TUN WFP (شامل all، allexceptlan، icmp، پورت‌ها و پیشوندهای CIDR)، ارتقای قوانین نهایی خروجی Freedom با `delay` و `logLevel`، بهینه‌سازی ترنسپورت XDRIVE برای گوگل درایو با استخرهای از پیش آماده و افزایش پیش‌فرض‌های همزمانی مالتی‌پلکس Mux (۱۲۸ / ۱۰۲۴).
- **جداسازی کامل گذرواژه‌ها بر اساس پروتکل**: تولید و ذخیره اختصاصی برای تروجان، شادوساکس ۲۰۲۲ (کلید Base64 استاندارد ۱۶/۳۲ بایتی و اصلاح خودکار)، مسک (MASQUE)، هیستریا، ام‌تی‌پروتو و وایرگارد/امنزیا.
- **مدیریت دستگاه‌های متصل**: ردیابی دستگاه‌های متصل هر کاربر (IP، برنامه، سیستم‌عامل و آخرین اتصال) با قابلیت پاکسازی تاریخچه.
- **سلامت و نگهداری دیتابیس**: عیب‌یابی مستقیم پایگاه داده، کاهش حجم WAL، بهینه‌سازی PRAGMA، فشرده‌سازی VACUUM و پاکسازی رکوردهای یتیم.
- **نصب پنل با Force HTTPS**
- **نظارت بر وضعیت سیستم** (بار CPU، حافظه RAM، دیسک، اتصالات TCP/UDP و ترافیک زنده)
- **جستجو و فیلتر** در میان تمام ورودی‌ها و کاربران
- **پشتیبانی از تم‌های تیره، اولترا دارک و روشن**
- **پشتیبانی از چند کاربر و چند پروتکل**: VMess، VLESS، Trojan، Shadowsocks، WireGuard، AmneziaWG (AWG 3.1)، MTProto (FakeTLS)، MASQUE، Hysteria، Tunnel، Socks، HTTP
- **پشتیبانی از پروتکل‌های بومی XTLS**: شامل RPRX-Direct، Vision، REALITY
- **آمار ترافیک، محدودیت ترافیک، محدودیت زمان انقضا**
- **قالب‌های قابل تنظیم پیکربندی Xray**
- **پشتیبانی از دسترسی به پنل با HTTPS** (دامنه و گواهی SSL)
- **درخواست گواهی SSL با یک کلیک و تمدید خودکار**
- **بومی‌سازی و ترجمه ۱۰۰٪ کامل** در تمامی ۱۳ زبان
- **صادرات/واردات پایگاه داده از پنل**
- **به‌روزرسان داخلی برنامه**

## تنظیمات پیش‌فرض پنل

<details>
  <summary>برای جزئیات تنظیمات پیش‌فرض کلیک کنید</summary>

### نام کاربری، رمز عبور، پورت و مسیر پایه وب

اگر این تنظیمات را تغییر ندهید، به صورت تصادفی ایجاد خواهند شد (این مورد برای Docker صدق نمی‌کند).

**تنظیمات پیش‌فرض برای Docker:**

- **نام کاربری:** admin
- **رمز عبور:** admin
- **پورت:** 2053

### مدیریت پایگاه داده و نودها از ترمینال:

شما می‌توانید به راحتی پشتیبان‌گیری، بازیابی، انتقال پایگاه داده و کنترل نودها را از پنل یا ترمینال انجام دهید.

- **موتورهای پشتیبانی‌شده:**
  - **SQLite (پیش‌فرض):** `/etc/x-ui/x-ui.db`
  - **PostgreSQL:** قابل تنظیم از طریق `x-ui database` یا متغیرهای محیطی
- **مهاجرت و جابه‌جایی دیتابیس در CLI:** اجرای `x-ui database` (گزینه ۲۷ در اسکریپت `x-ui.sh`)، `x-ui postgres` برای نصب و راه‌اندازی خودکار PostgreSQL محلی، یا اجرای مستقیم `x-ui migrate sqlite-to-pg`، `x-ui migrate pg-to-sqlite` و `x-ui migrate test-pg`.
- **مدیریت نودها در CLI:** اجرای `x-ui node <list|status|start|stop|restart|enable|disable|log|info|uninstall>` (یا گزینه ۲۹ منوی تعاملی) جهت مدیریت سرویس‌های `x-ui-node-<port>` و نودهای قدیمی از ترمینال.
- **بازنشانی کارخانه:** اجرای `x-ui reset` (گزینه ۲۸) یا استفاده از گزینه Factory Reset در تنظیمات پنل.

### مسیر پایه وب

1. **بازنشانی مسیر پایه وب:**
    - ترمینال خود را باز کنید.
    - دستور `x-ui` را اجرا کنید.
    - گزینه `بازنشانی مسیر پایه وب` را انتخاب کنید.

2. **ایجاد یا سفارشی‌سازی مسیر:**
    - مسیر به صورت تصادفی ایجاد می‌شود، یا می‌توانید یک مسیر سفارشی وارد کنید.

3. **مشاهده تنظیمات فعلی:**
    - برای مشاهده تنظیمات فعلی خود، از دستور `x-ui settings` در ترمینال یا `مشاهده تنظیمات فعلی` در `x-ui` استفاده کنید.

### توصیه امنیتی:

- برای امنیت بیشتر، از یک کلمه طولانی و تصادفی در ساختار URL خود استفاده کنید.

**مثال‌ها:**

- `http://ip:port/*webbasepath*/panel`
- `http://domain:port/*webbasepath*/panel`

</details>

## محدودیت IP

<details>
  <summary>برای جزئیات محدودیت IP کلیک کنید</summary>

#### نحوه استفاده

**توجه:** محدودیت IP هنگام استفاده از تونل IP به درستی کار نخواهد کرد.

برای فعال کردن قابلیت محدودیت IP، باید `fail2ban` و فایل‌های مورد نیاز آن را با دنبال کردن این مراحل نصب کنید:

1. دستور `x-ui` را در ترمینال اجرا کنید، سپس `مدیریت محدودیت IP` را انتخاب کنید.
2. گزینه‌های زیر را مشاهده خواهید کرد:

    - **تغییر مدت زمان مسدودیت:** تنظیم مدت زمان مسدودیت‌ها.
    - **رفع مسدودیت همه:** لغو تمام مسدودیت‌های فعلی.
    - **بررسی لاگ‌ها:** بازبینی لاگ‌ها.
    - **وضعیت Fail2ban:** بررسی وضعیت `fail2ban`.
    - **راه‌اندازی مجدد Fail2ban:** راه‌اندازی مجدد سرویس `fail2ban`.
    - **حذف Fail2ban:** حذف Fail2ban به همراه تنظیمات.

3. یک مسیر برای لاگ دسترسی در پنل با تنظیم `Xray Configs/log/Access log` به `./access.log` اضافه کنید، سپس ذخیره کرده و
   xray را مجدداً راه‌اندازی کنید.

</details>

## ربات تلگرام

<details>
  <summary>برای جزئیات ربات تلگرام کلیک کنید</summary>

#### نحوه استفاده

پنل وب از طریق ربات تلگرام از گزارش ترافیک روزانه، ورود به پنل، پشتیبان‌گیری از پایگاه داده، وضعیت سیستم، اطلاعات کاربر
و سایر اعلان‌ها و عملکردها پشتیبانی می‌کند. برای استفاده از ربات، باید پارامترهای مربوط به ربات را در پنل تنظیم کنید، از
جمله:

- توکن تلگرام
- شناسه چت ادمین(ها)
- زمان اعلان (با سینتکس cron)
- اعلان تاریخ انقضا
- اعلان سقف ترافیک
- پشتیبان‌گیری از پایگاه داده
- اعلان بار CPU

**سینتکس مرجع:**

- `30 * * * * *` - اعلان در ثانیه ۳۰ هر دقیقه
- `0 */10 * * * *` - اعلان در ثانیه اول هر ۱۰ دقیقه
- `@hourly` - اعلان ساعتی
- `@daily` - اعلان روزانه (ساعت ۰۰:۰۰ بامداد)
- `@weekly` - اعلان هفتگی
- `@every 8h` - اعلان هر ۸ ساعت

### ویژگی‌های ربات تلگرام

- گزارش دوره‌ای
- اعلان ورود
- اعلان آستانه CPU
- آستانه برای زمان انقضا و ترافیک برای گزارش پیشاپیش
- پشتیبانی از منوی گزارش کلاینت در صورتی که نام کاربری تلگرام کلاینت به تنظیمات کاربر اضافه شده باشد
- پشتیبانی از گزارش ترافیک تلگرام با جستجوی UUID (VMESS/VLESS) یا رمز عبور (TROJAN) - به صورت ناشناس
- ربات مبتنی بر منو
- جستجوی کلاینت با ایمیل (فقط ادمین)
- بررسی تمام ورودی‌ها
- بررسی وضعیت سرور
- بررسی کاربران منقضی شده
- دریافت پشتیبان بر اساس درخواست و در گزارش‌های دوره‌ای
- ربات چند زبانه

### راه‌اندازی ربات تلگرام

- [Botfather](https://t.me/BotFather) را در حساب تلگرام خود شروع کنید:
  ![Botfather](./media/botfather.png)

- یک ربات جدید با استفاده از دستور /newbot ایجاد کنید: از شما ۲ سوال پرسیده می‌شود، یک نام و یک نام کاربری برای ربات
  شما. توجه داشته باشید که نام کاربری باید با کلمه "bot" خاتمه یابد.
  ![Create new bot](./media/newbot.png)

- رباتی را که تازه ایجاد کرده‌اید، شروع کنید. می‌توانید لینک ربات خود را اینجا پیدا کنید.
  ![token](./media/token.png)

- وارد پنل خود شوید و تنظیمات ربات تلگرام را مانند زیر پیکربندی کنید:
  ![Panel Config](./media/panel-bot-config.png)

توکن ربات خود را در فیلد ورودی شماره ۳ وارد کنید.
شناسه کاربری را در فیلد ورودی شماره ۴ وارد کنید. حساب‌های تلگرامی با این شناسه، ادمین ربات خواهند بود. (می‌توانید بیش از
یک شناسه وارد کنید، فقط آنها را با , جدا کنید)

- چگونه شناسه کاربری تلگرام را دریافت کنیم؟ از این [ربات](https://t.me/useridinfobot) استفاده کنید، ربات را شروع کنید و
  شناسه کاربری تلگرام را به شما خواهد داد.
  ![User ID](./media/user-id.png)

</details>

## مسیرهای API

<details>
  <summary>برای جزئیات مسیرهای API کلیک کنید</summary>

#### مستندات کامل

- **مستندات تعاملی درون پنل:** مستقیماً در مسیر `/panel/docs` در رابط وب پنل TX-UI در دسترس است.
- **مشخصات کامل API و نمونه کدها:** مشاهده [API.md](API.md)
- [مجموعه پست‌من (Postman)](https://www.postman.com/incognito-coder/tx-ui/collection/q1l5l0u/tx-ui)
- احراز هویت: ارسال `POST /login` با `{ "username": "admin", "password": "..." }` کوکی سشن را تنظیم می‌کند.

#### API کاربران (`/panel/api/clients`)

| متد | مسیر | عمل |
|:---:|------|-----|
| `GET` | `"/list"` | دریافت تمام کاربران با جزئیات و لینک‌های ورودی |
| `GET` | `"/get/:id"` | دریافت اطلاعات یک کاربر با شناسه |
| `POST` | `"/create"` | ایجاد کاربر جدید با گذرواژه‌های اختصاصی پروتکل‌ها (`password`, `ssPassword`, `masquePass`, `auth`, `secret`, `privateKey`, `publicKey`, `preSharedKey`) |
| `POST` | `"/bulkCreate"` | ایجاد گروهی کاربران |
| `POST` | `"/update/:id"` | به‌روزرسانی تنظیمات کاربر |
| `POST` | `"/del/:id"` | حذف کاربر |
| `POST` | `"/bulkDel"` | حذف گروهی کاربران |
| `POST` | `"/:id/toggle"` | فعال یا غیرفعال کردن کاربر |
| `GET` | `"/:id/links"` | دریافت ورودی‌های متصل به کاربر |
| `POST` | `"/:id/addLink"` | اتصال کاربر به ورودی |
| `POST` | `"/:id/setLinks"` | تنظیم تمام ورودی‌های متصل به کاربر |
| `POST` | `"/:id/removeLink/:inboundId"` | حذف اتصال به ورودی مشخص |
| `GET` | `"/:id/traffic"` | دریافت آمار لحظه‌ای ترافیک |
| `POST` | `"/:id/resetTraffic"` | بازنشانی ترافیک کاربر |
| `POST` | `"/resetAllTraffics"` | بازنشانی ترافیک تمام کاربران |
| `POST` | `"/delDepleted"` | حذف تمام کاربران منقضی شده یا تمام شده |
| `GET` | `"/:id/devices"` | دریافت سابقه دستگاه‌های متصل (IP، سیستم‌عامل، برنامه) |
| `POST` | `"/:id/clearDevices"` | پاکسازی تاریخچه دستگاه‌های متصل |

#### API نودها (`/panel/api/nodes`)

| متد | مسیر | عمل |
|:---:|------|-----|
| `GET` | `"/summaries"` | دریافت خلاصه وضعیت نودها (با اعمال سطح دسترسی) |
| `GET` | `"/list"` | فهرست کامل نودهای راه دور همراه با وضعیت و تله‌متری |
| `GET` | `"/get/:id"` | دریافت جزئیات یک نود |
| `GET` | `"/defaultTemplate"` | دریافت قالب JSON پیش‌فرض Xray برای نودها |
| `POST` | `"/add"` | ثبت نود جدید و تولید گواهی TLS اختصاصی |
| `POST` | `"/update/:id"` | ویرایش تنظیمات، ضریب مصرف یا قالب Xray نود |
| `POST` | `"/del/:id"` | حذف نود |
| `POST` | `"/:id/test"` | تست اتصال و دریافت وضعیت ایجنت نود |
| `POST` | `"/:id/sync"` | همگام‌سازی فوری پیکربندی Xray روی نود |
| `POST` | `"/syncAll"` | همگام‌سازی هم‌زمان تمامی نودهای فعال |
| `POST` | `"/:id/stop"` | توقف هسته Xray روی نود راه دور |
| `POST` | `"/:id/regenerateCert"` | بازتولید گواهی TLS و توکن احراز هویت نود |
| `POST` | `"/:id/resetTraffic"` | بازنشانی آمار ترافیک نود |
| `GET` | `"/:id/install"` | تولید اسکریپت نصب مبتنی بر پورت (`x-ui-node-<port>`) |
| `GET` | `"/:id/logs"` | مشاهده خطوط انتهایی لاگ هسته Xray نود (`?count=` / `?limit=`) |

#### API ورودی‌ها (`/panel/api/inbounds`)

| متد | مسیر | عمل |
|:---:|------|-----|
| `GET` | `"/list"` | دریافت تمام ورودی‌ها |
| `GET` | `"/get/:id"` | دریافت ورودی با شناسه inbound.id |
| `GET` | `"/getClientTraffics/:email"` | دریافت ترافیک کاربر بر اساس ایمیل |
| `GET` | `"/getClientTrafficsById/:id"` | دریافت ترافیک کاربر با شناسه |
| `POST` | `"/add"` | افزودن ورودی جدید |
| `POST` | `"/del/:id"` | حذف ورودی |
| `POST` | `"/update/:id"` | به‌روزرسانی تنظیمات ورودی |
| `POST` | `"/reorder"` | مرتب‌سازی مجدد ورودی‌ها |
| `POST` | `"/clientIps/:email"` | لاگ آدرس‌های IP کاربر |
| `POST` | `"/clearClientIps/:email"` | پاکسازی لاگ آدرس‌های IP کاربر |
| `POST` | `"/updateClientTraffic/:email"` | ویرایش دستی ترافیک کاربر (بایت) |
| `POST` | `"/:id/resetClientTraffic/:email"` | بازنشانی ترافیک کاربر در یک ورودی |
| `POST` | `"/resetAllTraffics"` | بازنشانی ترافیک تمام ورودی‌ها |
| `POST` | `"/resetAllClientTraffics/:id"` | بازنشانی ترافیک کاربران در ورودی (-1: همه) |
| `POST` | `"/delDepletedClients/:id"` | حذف کاربران منقضی در ورودی (-1: همه) |
| `POST` | `"/onlines"` | دریافت لیست ایمیل کاربران آنلاین |
| `POST` | `"/depleted"` | دریافت لیست ایمیل کاربران تمام شده |
| `POST` | `"/disabled"` | دریافت لیست ایمیل کاربران غیرفعال |

#### API سرور و سیستم (`/panel/api/server`)

| متد | مسیر | عمل |
|:---:|------|-----|
| `GET` | `"/status"` | دریافت وضعیت CPU، حافظه، دیسک و هسته Xray |
| `POST` | `"/restartXrayService"` | راه‌اندازی مجدد هسته Xray |
| `POST` | `"/stopXrayService"` | متوقف کردن هسته Xray |
| `POST` | `"/rollbackXrayConfig"` | بازگردانی پیکربندی Xray به آخرین وضعیت کارکرد |
| `GET` | `"/getRollbackStatus"` | وضعیت و علت بازگردانی پیکربندی |
| `GET` | `"/getXrayVersion"` | نسخه نصب شده هسته Xray |
| `GET` | `"/getConfigJson"` | دریافت فایل config.json فعال |
| `GET` | `"/getDb"` | دانلود فایل پشتیبان دیتابیس SQLite |
| `POST` | `"/importDB"` | بازگردانی دیتابیس از فایل پشتیبان |
| `POST` | `"/logs/:count"` | مشاهده لاگ‌های وب‌پنل |
| `POST` | `"/xraylogs/:count"` | مشاهده لاگ‌های هسته Xray |
| `GET` | `"/getNewUUID"` | تولید یک UUID v4 تصادفی |
| `GET` | `"/getNewX25519Cert"` | تولید جفت‌کلید Reality X25519 |
| `POST` | `"/installPanel"` | نصب یا ارتقای پکیج پنل |

#### API تنظیمات و نگهداری دیتابیس (`/panel/setting`)

| متد | مسیر | عمل |
|:---:|------|-----|
| `POST` | `"/all"` | دریافت تمامی تنظیمات پنل |
| `POST` | `"/update"` | ذخیره و به‌روزرسانی تنظیمات |
| `POST` | `"/updateSelfPassword"` | تغییر رمز عبور کاربر وارد شده (برای تمامی نقش‌ها) |
| `POST` | `"/restartPanel"` | راه‌اندازی مجدد پردازه وب پنل |
| `POST` | `"/dbStatus"` | وضعیت سلامت، حجم دیتابیس و لاگ WAL |
| `POST` | `"/optimizeDatabase"` | بهینه‌سازی دیتابیس (WAL truncate و PRAGMA optimize) |
| `POST` | `"/vacuumDatabase"` | فشرده‌سازی و آزادسازی فضای دیسک با VACUUM |
| `POST` | `"/cleanDatabase"` | شناسایی و پاکسازی ردیف‌های یتیم یا خراب |

#### API پیکربندی پیشرفته Xray (`/panel/xray`)

| متد | مسیر | عمل |
|:---:|------|-----|
| `POST` | `"/"` | دریافت تنظیمات پیشرفته قالب Xray JSON |
| `POST` | `"/update"` | اعتبارسنجی و ذخیره تنظیمات پیشرفته |
| `POST` | `"/rollback"` | بازگردانی به آخرین پیکربندی کارآمد |
| `GET` | `"/getRollbackStatus"` | دریافت پرچم وضعیت و دلیل بازگردانی |
| `POST` | `"/testOutbound"` | تست اتصال و پینگ خروجی‌ها |
| `GET` | `"/getOutboundsTraffic"` | آمار تجمیعی ترافیک خروجی‌ها |
| `POST` | `"/resetOutboundsTraffic"` | بازنشانی شمارنده ترافیک خروجی‌ها |

</details>

## متغیرهای محیطی

<details>
  <summary>برای جزئیات متغیرهای محیطی کلیک کنید</summary>

#### نحوه استفاده

| متغیر          |                  نوع                   | پیش‌فرض     |
|----------------|:--------------------------------------:|:------------|
| XUI_LOG_LEVEL  | "debug" \| "info" \| "warn" \| "error" | "info"      |
| XUI_DEBUG      |               `boolean`                | `false`     |
| XUI_BIN_FOLDER |                `string`                | "bin"       |
| XUI_DB_FOLDER  |                `string`                | "/etc/x-ui" |
| XUI_LOG_FOLDER |                `string`                | "/var/log"  |

مثال:

```sh
XUI_BIN_FOLDER="bin" XUI_DB_FOLDER="/etc/x-ui" go build main.go
```

</details>

## رابط کاربری اشتراک

می‌توانید از این ریپازیتوری برای ایجاد یک رابط کاربری اشتراک برای پنل خود استفاده
کنید [TX-UI Theming Hub](https://github.com/Incognito-Coder/TX-ThemeHub)

## سپاس‌گزاری

- [Iran v2ray rules](https://github.com/chocolate4u/Iran-v2ray-rules) (مجوز: **GPL-3.0**): _قوانین مسیریابی پیشرفته
  v2ray/xray و v2ray/xray-clients با دامنه‌های ایرانی داخلی و تمرکز بر امنیت و مسدود کردن تبلیغات._
- [Russia v2ray rules](https://github.com/runetfreedom/russia-v2ray-rules-dat) (مجوز: **GPL-3.0**): _این ریپازیتوری شامل
  قوانین مسیریابی V2Ray است که به طور خودکار بر اساس داده‌های دامنه‌ها و آدرس‌های مسدود شده در روسیه به‌روز می‌شود._

## Star History

[![Star History Chart](https://api.star-history.com/chart?repos=incognito-coder/tx-ui&type=date&legend=bottom-right)](https://www.star-history.com/?repos=incognito-coder%2Ftx-ui&type=date&legend=bottom-right)
