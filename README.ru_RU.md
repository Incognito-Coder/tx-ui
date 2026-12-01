[English](/README.md) | [中文](/README.zh_CN.md) | [Español](/README.es_ES.md) | [Русский](/README.ru_RU.md) | [فارسی](/README.fa_IR.md) | [العربية](/README.ar_EG.md)

<p align="center">
  <picture>
    <img alt="tx-ui" src="./media/tx-ui-dark.png" style="width:512px;height:512px;">
  </picture>
</p>

**Продвинутая веб-панель • Построена на основе Xray Core** \n**Этот проект является ответвлением панели 3x-ui.**

[![](https://img.shields.io/github/v/release/Incognito-Coder/tx-ui.svg)](https://github.com/Incognito-Coder/tx-ui/releases)
[![](https://img.shields.io/github/actions/workflow/status/Incognito-Coder/tx-ui/release.yml.svg)](#)
[![GO Version](https://img.shields.io/github/go-mod/go-version/Incognito-Coder/tx-ui.svg)](#)
[![Downloads](https://img.shields.io/github/downloads/Incognito-Coder/tx-ui/total.svg)](#)
[![License](https://img.shields.io/badge/license-GPL%20V3-blue.svg?longCache=true)](https://www.gnu.org/licenses/gpl-3.0.en.html)

> **Отказ от ответственности:** Этот проект предназначен только для личного обучения и общения. Пожалуйста, не
> используйте его в незаконных целях и не применяйте в производственной среде.

**Если этот проект оказался полезным для вас, вы можете оценить его, поставив звёздочку** :star2:

**USDT(TON):** ```UQD6dwK0jcZuJfH-xMPu4HcnXru9xMKVIzTy_2oZZm-HZzCl```

## Установка и обновление

```sh
bash <(curl -Ls https://raw.githubusercontent.com/Incognito-Coder/tx-ui/master/install.sh)
```

Для роутеров OpenWrt / POSIX `sh` (musl libc, BusyBox `ash`, без необходимости `bash`):

```sh
wget -qO- https://raw.githubusercontent.com/Incognito-Coder/tx-ui/master/install.sh | sh
# или через curl:
curl -Ls https://raw.githubusercontent.com/Incognito-Coder/tx-ui/master/install.sh | sh
```

## SSL Сертификат

<details>
  <summary>Нажмите для получения информации об SSL сертификате</summary>

### ACME

Для управления SSL сертификатами с помощью ACME:

1. Убедитесь, что ваш домен правильно настроен и указывает на сервер.
2. Выполните команду `x-ui` в терминале, затем выберите `SSL Certificate Management`.
3. Вам будут предложены следующие опции:

    - **Get SSL:** Получить SSL сертификаты.
    - **Revoke:** Отозвать существующие SSL сертификаты.
    - **Force Renew:** Принудительно перевыпустить SSL сертификаты.
    - **Show Existing Domains:** Отобразить все сертификаты доменов, доступные на сервере.
    - **Set Certificate Paths for the Panel:** Укажите сертификат для вашего домена, который будет использоваться
      панелью.

### Certbot

Для установки и использования Certbot:

```sh
apt-get install certbot -y
certbot certonly --standalone --agree-tos --register-unsafely-without-email -d вашдомен.com
certbot renew --dry-run
```

### Cloudflare

Скрипт управления включает встроенное приложение для получения SSL сертификата через Cloudflare. Чтобы использовать этот
скрипт для запроса сертификата, вам потребуется следующее:

- Email, зарегистрированный в Cloudflare
- Глобальный API-ключ Cloudflare
- Доменное имя должно указывать на текущий сервер через Cloudflare

**Как получить глобальный API-ключ Cloudflare:**

1. Выполните команду `x-ui` в терминале, затем выберите `Cloudflare SSL Certificate`.
2. Перейдите по ссылке: [Cloudflare API Tokens](https://dash.cloudflare.com/profile/api-tokens).
3. Нажмите на "View Global API Key" (см. скриншот ниже):
   ![](media/APIKey1.PNG)
4. Возможно, вам потребуется повторно пройти аутентификацию. После этого ключ API будет отображён (см. скриншот ниже):
   ![](media/APIKey2.png)

При использовании просто введите ваше `доменное имя`, `email` и `API-ключ`. Схема приведена ниже:
![](media/DetailEnter.png)

</details>

## Ручная установка и обновление

<details>
  <summary>Нажмите для получения информации о ручной установке</summary>

#### Использование

1. Чтобы скачать последнюю версию архива напрямую на ваш сервер или роутер OpenWrt, выполните следующую команду:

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

# Совет: на роутерах OpenWrt с малой флеш-памятью перед скачиванием выполните cd /tmp
wget https://github.com/Incognito-Coder/tx-ui/releases/latest/download/x-ui-linux-${XUI_ARCH}.tar.gz
```

2. После загрузки архива выполните следующие команды для установки или обновления x-ui (поддерживается Linux `systemd` и OpenWrt `procd`):

```sh
# Убедитесь, что переменная XUI_ARCH задана как в шаге 1, и выполните в каталоге с архивом:
rm -rf x-ui/ /usr/local/x-ui/ /usr/bin/x-ui
tar zxvf x-ui-linux-${XUI_ARCH}.tar.gz
chmod +x x-ui/x-ui x-ui/bin/* x-ui/x-ui.sh x-ui/x-ui.init 2>/dev/null || true
cp -f x-ui/x-ui.sh /usr/bin/x-ui
mkdir -p /usr/local /etc/x-ui

if [ -f /etc/openwrt_release ] || { [ -x /sbin/procd ] && ! command -v systemctl >/dev/null 2>&1; }; then
  # Зависимость OpenWrt (если отсутствует): opkg update && opkg install ca-bundle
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

## Установка с помощью Docker

<details>
  <summary>Нажмите для получения информации о Docker</summary>

#### Использование

1. **Установите Docker:**

   ```sh
   bash <(curl -sSL https://get.docker.com)
   ```

2. **Склонируйте репозиторий проекта:**

   ```sh
   git clone https://github.com/Incognito-Coder/tx-ui.git
   cd tx-ui
   ```

3. **Запустите сервис:**

   ```sh
   docker compose up -d
   ```

Добавьте параметр ```--pull always``` для автоматического обновления контейнера, когда публикуется новый образ.
Подробности: https://docs.docker.com/reference/cli/docker/container/run/#pull

**ИЛИ**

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

4. **Обновление до последней версии:**

   ```sh
   cd tx-ui
   docker compose down
   docker compose pull tx-ui
   docker compose up -d
   ```

5. **Удаление tx-ui из Docker:**

   ```sh
   docker stop tx-ui
   docker rm tx-ui
   cd --
   rm -r tx-ui
   ```

</details>

## Настройки Nginx

<details>
  <summary>Нажмите чтобы просмотреть конфигурацию обратного прокси-сервера</summary>

#### Обратный прокси-сервер Nginx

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

- Убедитесь, что "корневой путь URL адреса панели" в настройках панели и `/sub` совпадают.
- В настройках панели `url` должен заканчиваться на `/`.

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

## Рекомендуемые ОС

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

## Поддерживаемые архитектуры и устройства

<details>
  <summary>Нажмите для получения информации о поддерживаемых архитектурах и устройствах</summary>

Наша платформа поддерживает разнообразные архитектуры и устройства, обеспечивая гибкость в различных вычислительных средах. Вот основные архитектуры, которые мы поддерживаем:

- **amd64**: Эта распространенная архитектура является стандартом для персональных компьютеров и серверов, обеспечивая беспроблемную работу большинства современных операционных систем.

- **x86 / i386**: Широко используется в настольных и портативных компьютерах. Эта архитектура поддерживается множеством операционных систем, включая Windows, macOS, Linux, FreeBSD и OpenBSD.

- **armv8 / arm64 / aarch64**: Предназначена для современных мобильных, настольных и встроенных устройств (Apple Silicon M1/M2/M3/M4, Raspberry Pi 4/5, Orange Pi 3/5 и др.).

- **armv7 / arm / arm32**: Служит архитектурой для мобильных и встроенных устройств, таких как Orange Pi Zero LTS, Orange Pi PC Plus, Raspberry Pi 2/3 и других.

- **armv6 / arm / arm32**: Ориентирована на маломощные встроенные устройства (Raspberry Pi 1, Raspberry Pi Zero/Zero W).

- **armv5 / arm / arm32**: Более старая архитектура, ассоциируемая с ранними встроенными системами.

- **mips64 / mips64le / mips32 / mips32le**: Архитектуры MIPS для маршрутизаторов, сетевого оборудования (встроенные платформы OpenWrt/Linux) и корпоративных систем.

- **riscv64**: 64-битная открытая архитектура RISC-V для современного встроенного оборудования и одноплатных компьютеров (SiFive, Milk-V, StarFive).

- **ppc64 / ppc64le**: 64-битная архитектура PowerPC для корпоративных серверов (системы IBM Power).

- **s390x**: Эта архитектура обычно используется в мейнфреймах IBM и обеспечивает высокую производительность и надежность.

- **loong64**: 64-битная архитектура LoongArch для платформ Loongson.

</details>

## Языки

- Arabic (арабский)
- English (английский)
- Persian (персидский)
- Traditional Chinese (традиционный китайский)
- Simplified Chinese (упрощенный китайский)
- Japanese (японский)
- Russian (русский)
- Vietnamese (вьетнамский)
- Spanish (испанский)
- Indonesian (индонезийский)
- Ukrainian (украинский)
- Turkish (турецкий)
- Português (Brazil) (португальский (Бразилия))

## Возможности

- **Удалённые узлы (Nodes) и изоляция сервисов по портам (`/panel/nodes`)**: Подключайте внешние серверы с агентом `x-ui node`, сохраняя централизованное управление клиентами, квотами, сроками и подписками в панели. Поддержка изолированных сервисов по портам (`x-ui-node-<port>`) и отдельных каталогов (`/etc/x-ui/node-<port>`) для совместного использования одного узла несколькими панелями, однозапросная телеметрия, пакетный учёт трафика и просмотр логов Xray удалённых узлов в панели.
- **Управление узлами через CLI и безопасная миграция SQLite ↔ PostgreSQL**: Управление узлами из терминала (`x-ui node list|status|start|stop|restart|log|info|uninstall`, пункт меню 29) для `systemd`, OpenWrt `procd` и Alpine `openrc`, а также транзакционная миграция и проверка соединения через `x-ui migrate sqlite-to-pg`, `x-ui migrate pg-to-sqlite` и `x-ui migrate test-pg`.
- **Встроенный интерактивный редактор шаблонов подписки**: Редактор CodeMirror с живым предпросмотром в изолированном iframe (`/previewSubTemplate`), подсветкой синтаксиса Go Template и HTML, проверкой синтаксиса и мгновенным применением без перезапуска.
- **Поддержка СУБД PostgreSQL (GORM)**: Полноценная поддержка PostgreSQL наряду с SQLite, высокопроизводительный пул соединений, переключение через `XUI_DB_TYPE=postgres`, переменные среды или интерактивное меню CLI (`x-ui database` / `x-ui migrate`).
- **Усиленное разграничение доступа (RBAC)**: Роли `admin`, `staff` и `viewer` с fail-closed проверками, быстрыми пресетами прав, множественным выбором `AllowedInbounds`, самостоятельной сменой пароля (`/panel/setting/updateSelfPassword`), защитой последнего администратора и изолированной страницей 403 Forbidden.
- **Быстрый доступ к конфигурациям и QR-кодам для роли Viewer**: Прямое копирование URI подключений (`vless://`, `vmess://`, `trojan://`, `wg://` и др.) и вызов модальных окон QR-кодов прямо из списка клиентов.
- **Парсинг конфигураций WireGuard (`wireguard://` и `.conf`)**: Загрузка файлов `.conf` прямо в модальном окне исходящих подключений с автоматическим заполнением параметров.
- **Сброс до заводских настроек в CLI и веб-панели**: Быстрая очистка и переинициализация базы данных с учетными данными по умолчанию через `x-ui reset` (пункт 28) или в веб-интерфейсе с немедленным аннулированием сессий.
- **Драйвер Pure-Go SQLite при сборке с CGO_ENABLED=0**: Двойная архитектура драйверов (`glebarez/sqlite` без CGO), исключающая ошибки компилятора C при кросс-компиляции.
- **Современный интерфейс и оптимизация контраста**: Мягкий светлый фон (`#e8edf4`), высокая контрастность неактивных кнопок, блочные карточки прав доступа и плавные анимации.
- **Поддержка протокола AmneziaWG (AWG 3.1)**: Нативная интеграция с ядром, настраиваемые параметры обфускации для обхода DPI (`jc`, `jmin`, `jmax`, `s1`-`s4`, `h1`-`h4`), генерация криптографических пар ключей Curve25519 по стандарту RFC 7748, скачивание файла конфигурации `.conf` в один клик и ссылки `vpn://` / `wireguard://`.
- **MTProto прокси с FakeTLS**: Нативный многопользовательский sidecar-раннер `mtg`, автоматическая генерация FakeTLS секретов с маскировкой под домен (`ee...`/`dd...`), прямые ссылки для Telegram (`tg://proxy`, `t.me/proxy`) и QR-коды.
- **Поддержка External Proxy для конфигураций и ссылок**: Применение внешнего адреса и порта прокси непосредственно в файлах `.conf` для WireGuard и AmneziaWG (`Endpoint = dest:port`), ссылках `vpn://` / `wireguard://` и прокси-ссылках Telegram `tg://proxy`.
- **Интерактивная документация REST API в панели (`/panel/docs`)**: Просмотр, поиск, копирование путей и живые примеры вызовов cURL, Python и Node.js прямо в веб-интерфейсе.
- **Автоматический и ручной откат состояния конфигурации**: Предварительная проверка конфигурации, мгновенное обнаружение сбоев запуска ядра и автоматический откат к `config.json.last_working` для предотвращения простоя сервиса.
- **Обновленное ядро Xray-core (v26.11.9)**: Поддержка нового современного фингерпринта `hellochrome_155` и uTLS, расширенная защита от утечек TUN WFP (`all`, `allexceptlan`, `icmp`, порты, диапазоны портов, префиксы CIDR), правила `finalRules` для Freedom с настройкой `delay` и `logLevel`, оптимизация XDRIVE Google Drive с пулом предварительно подготовленных колец и увеличение стандартных лимитов Mux (128 / 1024).
- **Изолированная генерация и сохранение учетных данных по протоколам**: Отдельные поля и генераторы ключей для Trojan, Shadowsocks 2022 (строгая автогенерация 16/32-байтовых Base64 ключей и автоисправление), MASQUE, Hysteria, MTProto и WireGuard/AmneziaWG.
- **Управление подключенными устройствами**: Отслеживание активных подключенных устройств (IP, ОС, клиентское приложение, время последней активности) с возможностью очистки истории.
- **Диагностика и оптимизация базы данных SQLite**: Проверка целостности прямо в панели, усечение журнала WAL, оптимизация PRAGMA, сжатие VACUUM и очистка потерянных записей.
- Принудительная установка панели через HTTPS
- Мониторинг состояния системы (нагрузка на процессор, память, диск, активные сокеты TCP/UDP)
- Поиск и фильтрация по всем входящим подключениям и клиентам
- Тёмная, Ultra Dark и светлая темы оформления
- Поддержка нескольких пользователей и протоколов: VMess, VLESS, Trojan, Shadowsocks, WireGuard, AmneziaWG (AWG 3.1), MTProto (FakeTLS), MASQUE, Hysteria, Tunnel, Socks, HTTP
- Поддержка протоколов XTLS: RPRX-Direct, Vision, REALITY
- Статистика трафика, ограничение трафика, ограничение по времени истечения
- Настраиваемые шаблоны конфигурации Xray
- Поддержка HTTPS доступа к панели (ваше доменное имя + SSL сертификат)
- Поддержка установки SSL-сертификата в один клик и автоматического перевыпуска
- Полная 100% локализация на 13 языках
- Поддержка экспорта/импорта базы данных из панели
- Встроенное обновление приложения

## Настройки панели по умолчанию

<details>
  <summary>Нажмите для получения информации о настройках по умолчанию</summary>

### Имя пользователя, Пароль, Порт и Web Base Path

Если вы не измените эти настройки, они будут сгенерированы случайным образом (это не относится к Docker).

**Настройки по умолчанию для Docker:**

- **Имя пользователя:** admin
- **Пароль:** admin
- **Порт:** 2053

### Управление базой данных:

Вы можете удобно выполнять резервное копирование и восстановление базы данных прямо из панели.

- **Путь к базе данных:**
    - `/etc/x-ui/x-ui.db`

### Webbasepath

1. **Сбросить webbasepath:**
    - Откройте терминал.
    - Выполните команду `x-ui`.
    - Выберите опцию `Reset Web Base Path`.

2. **Генерация или настройка пути:**
    - Путь будет сгенерирован случайным образом, или вы можете ввести собственный путь.

3. **Просмотр текущих настроек:**
    - Чтобы просмотреть текущие настройки, используйте команду `x-ui settings` в терминале или опцию
      `View Current Settings` в `x-ui`.

### Рекомендации по безопасности:

- Для повышения безопасности используйте длинное случайное слово в структуре вашего URL.

**Примеры:**

- `http://ip_адрес:порт/*webbasepath*/panel`
- `http://домен:порт/*webbasepath*/panel`

</details>

## Настройка WARP

<details>
  <summary>Нажмите для получения информации о настройке WARP</summary>

#### Использование

**Для версий `v2.1.0` и новее:**

WARP встроен, и дополнительная установка не требуется. Просто включите необходимую конфигурацию в панели.

</details>

## Ограничение IP

<details>
  <summary>Нажмите для получения информации об ограничении IP</summary>

#### Использование

**Примечание:** Ограничение IP не будет работать корректно при использовании IP Tunnel.

- **Для версий до `v1.6.1`:**
    - Ограничение IP встроено в панель.

**Для версий `v1.7.0` и новее:**

Чтобы включить функциональность ограничения IP, вам нужно установить `fail2ban` и его необходимые файлы, выполнив
следующие шаги:

1. Выполните команду `x-ui` в терминале, затем выберите `IP Limit Management`.
2. Вам будут предложены следующие опции:

    - **Change Ban Duration:** Отрегулировать длительность блокировок.
    - **Unban Everyone:** Снять все текущие блокировки.
    - **Check Logs:** Просмотреть логи.
    - **Fail2ban Status:** Проверить статус `fail2ban`.
    - **Restart Fail2ban:** Перезапустить службу `fail2ban`.
    - **Uninstall Fail2ban:** Удалить Fail2ban с его конфигурацией.

3. Добавьте путь к логам доступа в панели, установив `Xray Configs/log/Access log` в `./access.log`, затем сохраните и
   перезапустите xray.

- **Для версий до `v2.1.3`:**
    - Вам нужно вручную установить путь к логам доступа в вашей конфигурации Xray:

      ```sh
      "log": {
        "access": "./access.log",
        "dnsLog": false,
        "loglevel": "warning"
      },
      ```

- **Для версий `v2.1.3` и новее:**
    - Есть возможность настройки `access.log` непосредственно из панели.

</details>

## Телеграм-бот

<details>
  <summary>Нажмите для получения информации о телеграм-боте</summary>

#### Использование

Веб-панель поддерживает уведомления и функции, такие как ежедневный трафик, вход в панель, резервное копирование базы
данных, состояние системы, информация о клиентах и другие, через телеграм-бота. Чтобы использовать бота, вам нужно
настроить параметры, связанные с ботом, в панели, включая:

- Токен Telegram
- ID чата админа(-ов)
- Время уведомлений (в синтаксисе cron)
- Уведомления о дате истечения
- Уведомления о лимите трафика
- Резервное копирование базы данных
- Уведомления о загрузке CPU

**Примеры синтаксиса:**

- `30 * * * * *` - Уведомлять на 30-й секунде каждого часа
- `0 */10 * * * *` - Уведомлять на первой секунде каждых 10 минут
- `@hourly` - Ежечасное уведомление
- `@daily` - Ежедневное уведомление (в 00:00)
- `@weekly` - Еженедельное уведомление
- `@every 8h` - Уведомлять каждые 8 часов

### Возможности телеграм-бота

- Периодические отчеты
- Уведомления о входе
- Уведомления о пороге загруженности процессора
- Уведомления о времени истечения и трафике заранее
- Поддерживает меню отчетов клиента, если имя пользователя телеграм клиента добавлено в конфигурации пользователя
- Поддержка отчета о трафике через Telegram, поиск по UUID (VMESS/VLESS) или паролю (TROJAN) - анонимно
- Бот, основанный на меню
- Поиск клиента по email (только администратор)
- Проверка всех входящих соединений
- Проверка состояния сервера
- Проверка истекших пользователей
- Получение резервных копий по запросу и в периодических отчётах
- Многоязычный бот

### Настройка телеграм-бота

- Запустите [Botfather](https://t.me/BotFather) в вашем аккаунте Telegram:
  ![Botfather](./media/botfather.png)

- Создайте нового бота с помощью команды /newbot: у вас спросят 2 вопроса: отображаемое имя и имя пользователя для
  вашего бота. Обратите внимание, что имя пользователя должно заканчиваться на слово "bot".
  ![Создать нового бота](./media/newbot.png)

- Запустите созданного бота. Ссылку на вашего бота можно найти здесь.
  ![токен](./media/token.png)

- Перейдите в панель и настройте параметры телеграм-бота следующим образом:
  ![Настройки панели](./media/panel-bot-config.png)

Введите токен вашего бота в поле ввода номер 3.
Введите ID пользователя в поле ввода номер 4. Telegram-аккаунты с этим ID будут администраторами бота. (Вы можете ввести
несколько ID, разделяя их запятой)

- Как получить ID пользователя Telegram? Используйте этот [бот](https://t.me/useridinfobot). Запустите бота, и он
  отобразит ваш ID пользователя Telegram.
  ![ID пользователя](./media/user-id.png)

</details>

## Маршруты API

<details>
  <summary>Нажмите для получения информации о маршрутах API</summary>

#### Полная документация

- **Интерактивная документация в веб-панели:** Доступна непосредственно по адресу `/panel/docs` в панели управления TX-UI.
- **Полная спецификация API и примеры кода:** См. [API.md](API.md)
- [Коллекция Postman](https://www.postman.com/incognito-coder/tx-ui/collection/q1l5l0u/tx-ui)
- Аутентификация: `POST /login` с параметрами `{ "username": "admin", "password": "..." }` устанавливает сессионный cookie.

#### API клиентов (`/panel/api/clients`)

| Метод | Путь | Действие |
|:-----:|------|----------|
| `GET` | `"/list"` | Получить всех клиентов с данными об использовании и связях |
| `GET` | `"/get/:id"` | Получить клиента по ID |
| `POST` | `"/create"` | Создать нового клиента с учетными данными протоколов (`password`, `ssPassword`, `masquePass`, `auth`, `secret`, `privateKey`, `publicKey`, `preSharedKey`) |
| `POST` | `"/bulkCreate"` | Массовое создание клиентов |
| `POST` | `"/update/:id"` | Обновить настройки клиента |
| `POST` | `"/del/:id"` | Удалить клиента |
| `POST` | `"/bulkDel"` | Массовое удаление клиентов |
| `POST` | `"/:id/toggle"` | Включить или отключить клиента |
| `GET` | `"/:id/links"` | Получить список связанных входящих соединений |
| `POST` | `"/:id/addLink"` | Привязать клиента к входящему соединению |
| `POST` | `"/:id/setLinks"` | Установить список всех связанных входящих соединений |
| `POST` | `"/:id/removeLink/:inboundId"` | Удалить связь с входящим соединением |
| `GET` | `"/:id/traffic"` | Получить статистику трафика в реальном времени |
| `POST` | `"/:id/resetTraffic"` | Сбросить счетчики трафика клиента |
| `POST` | `"/resetAllTraffics"` | Сбросить трафик всех клиентов |
| `POST` | `"/delDepleted"` | Удалить всех истекших и исчерпавших лимит клиентов |
| `GET` | `"/:id/devices"` | История подключенных устройств (IP, приложение, ОС) |
| `POST` | `"/:id/clearDevices"` | Очистить историю подключенных устройств |

#### API входящих соединений (`/panel/api/inbounds`)

| Метод | Путь | Действие |
|:-----:|------|----------|
| `GET` | `"/list"` | Получить все входящие соединения |
| `GET` | `"/get/:id"` | Получить конфигурацию соединения по ID |
| `GET` | `"/getClientTraffics/:email"` | Получить трафик клиента по email |
| `GET` | `"/getClientTrafficsById/:id"` | Получить трафик клиента по ID |
| `POST` | `"/add"` | Добавить входящее соединение |
| `POST` | `"/del/:id"` | Удалить входящее соединение |
| `POST` | `"/update/:id"` | Обновить параметры входящего соединения |
| `POST` | `"/reorder"` | Изменить порядок отображения соединений |
| `POST` | `"/clientIps/:email"` | Просмотреть журнал IP-адресов клиента |
| `POST` | `"/clearClientIps/:email"` | Очистить журнал IP-адресов клиента |
| `POST` | `"/updateClientTraffic/:email"` | Изменить трафик клиента вручную (в байтах) |
| `POST` | `"/:id/resetClientTraffic/:email"` | Сбросить трафик клиента в соединении |
| `POST` | `"/resetAllTraffics"` | Сбросить общий трафик всех входящих соединений |
| `POST` | `"/resetAllClientTraffics/:id"` | Сбросить трафик клиентов в соединении (-1: всех) |
| `POST` | `"/delDepletedClients/:id"` | Удалить истекших клиентов (-1: всех) |
| `POST` | `"/onlines"` | Список email адресов пользователей онлайн |
| `POST` | `"/depleted"` | Список email адресов исчерпавших лимит пользователей |
| `POST` | `"/disabled"` | Список email адресов отключенных пользователей |

#### API сервера и системы (`/panel/api/server`)

| Метод | Путь | Действие |
|:-----:|------|----------|
| `GET` | `"/status"` | Получить метрики CPU, памяти, диска и статус ядра Xray |
| `POST` | `"/restartXrayService"` | Перезапустить службу ядра Xray |
| `POST` | `"/stopXrayService"` | Остановить службу ядра Xray |
| `POST` | `"/rollbackXrayConfig"` | Откатить конфигурацию Xray к последней рабочей |
| `GET` | `"/getRollbackStatus"` | Получить статус отката и причину сбоя |
| `GET` | `"/getXrayVersion"` | Установленная версия ядра Xray |
| `GET` | `"/getConfigJson"` | Получить активный исполняемый config.json |
| `GET` | `"/getDb"` | Скачать файл резервной копии базы данных |
| `POST` | `"/importDB"` | Восстановить базу данных из файла .db |
| `POST` | `"/logs/:count"` | Просмотреть строки логов веб-панели |
| `POST` | `"/xraylogs/:count"` | Просмотреть строки логов ядра Xray |
| `GET` | `"/getNewUUID"` | Сгенерировать новый случайный UUID v4 |
| `GET` | `"/getNewX25519Cert"` | Сгенерировать ключевую пару Reality X25519 |
| `POST` | `"/installPanel"` | Обновить или переустановить пакет панели |

#### API настроек и базы данных (`/panel/setting`)

| Метод | Путь | Действие |
|:-----:|------|----------|
| `POST` | `"/all"` | Получить все параметры настроек панели |
| `POST` | `"/update"` | Сохранить и обновить настройки |
| `POST` | `"/restartPanel"` | Корректно перезапустить процесс панели |
| `POST` | `"/dbStatus"` | Диагностика базы данных SQLite, размер WAL и целостность |
| `POST` | `"/optimizeDatabase"` | Оптимизировать БД (срез WAL, PRAGMA optimize) |
| `POST` | `"/vacuumDatabase"` | Освободить место на диске с помощью VACUUM |
| `POST` | `"/cleanDatabase"` | Очистить потерянные и поврежденные строки |

#### API расширенной конфигурации Xray (`/panel/xray`)

| Метод | Путь | Действие |
|:-----:|------|----------|
| `POST` | `"/"` | Получить полную расширенную конфигурацию шаблона |
| `POST` | `"/update"` | Проверить и сохранить расширенную конфигурацию |
| `POST` | `"/rollback"` | Выполнить откат к последней рабочей конфигурации |
| `GET` | `"/getRollbackStatus"` | Получить статус и причину отката |
| `POST` | `"/testOutbound"` | Проверить подключение и пинг исходящих соединений |
| `GET` | `"/getOutboundsTraffic"` | Статистика трафика по исходящим тегам |
| `POST` | `"/resetOutboundsTraffic"` | Сбросить счетчики исходящего трафика |

</details>

## Переменные среды

<details>
  <summary>Нажмите для получения информации о переменных среды</summary>

#### Использование

| Переменная     |                  Тип                   | Значение по умолчанию |
|----------------|:--------------------------------------:|:----------------------|
| XUI_LOG_LEVEL  | "debug" \| "info" \| "warn" \| "error" | "info"                |
| XUI_DEBUG      |               `boolean`                | `false`               |
| XUI_BIN_FOLDER |                `string`                | "bin"                 |
| XUI_DB_FOLDER  |                `string`                | "/etc/x-ui"           |
| XUI_LOG_FOLDER |                `string`                | "/var/log"            |

Пример:

```sh
XUI_BIN_FOLDER="bin" XUI_DB_FOLDER="/etc/x-ui" go build main.go
```

</details>

## Интерфейс подписки

Вы можете использовать этот репозиторий для создания интерфейса подписки для вашей
панели [TX-UI Theming Hub](https://github.com/Incognito-Coder/TX-ThemeHub)

## Благодарности

- [Iran v2ray rules](https://github.com/chocolate4u/Iran-v2ray-rules) (License: **GPL-3.0**): _Enhanced v2ray/xray and
  v2ray/xray-clients routing rules with built-in Iranian domains and a focus on security and adblocking._
- [Russia v2ray rules](https://github.com/runetfreedom/russia-v2ray-rules-dat) (License: **GPL-3.0**): _Этот репозиторий
  содержит автоматически обновляемые правила маршрутизации V2Ray на основе данных о заблокированных доменах и адресах в
  России._

## Star History

[![Star History Chart](https://api.star-history.com/chart?repos=incognito-coder/tx-ui&type=date&legend=bottom-right)](https://www.star-history.com/?repos=incognito-coder%2Ftx-ui&type=date&legend=bottom-right)
