# Install AI Relay / Установка AI Relay

[Русский](#русский) · [English](#english)

## Русский

Скачай пакет со страницы [релизов](https://github.com/shintonami/AI_Relay/releases). Выбирай `amd64` для процессоров Intel и AMD, `arm64` для ARM.

| Система | Установка |
| --- | --- |
| Fedora 44 и совместимые версии | Установи зависимости Fedora ниже. |
| Ubuntu 24.04+ и Debian 13+ | Установи зависимости Ubuntu / Debian ниже. |
| Arch Linux x86-64 | Установи зависимости Arch ниже. |
| macOS 13+ на Apple Silicon | Распакуй ZIP и перенеси **AI Relay.app** в **Программы**. Сборка имеет локальную подпись и может потребовать отдельного подтверждения в macOS. |
| Windows 10 22H2 / Windows 11 x64 | Запусти **Setup.exe** и открой AI Relay из меню «Пуск». Нужен [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/). |

Для Linux открой терминал в папке с архивом и используй **одну** команду для своей системы.

```sh
# Fedora
sudo dnf install gtk4 webkitgtk6.0 python3-gobject gobject-introspection

# Ubuntu / Debian
sudo apt update
sudo apt install python3-gi gir1.2-gtk-4.0 gir1.2-webkit-6.0

# Arch Linux
sudo pacman -Syu --needed gtk4 webkitgtk-6.0 python-gobject
```

Распакуй архив и запусти установщик от своего пользователя. Пример для x86-64.

```sh
tar -xzf ai-relay-linux-amd64-v1.0.3.tar.gz
cd ai-relay-linux-amd64
sh install.sh
```

Если старый Relay ещё работает из терминала, останови его через **Ctrl+C** перед открытием нового окна. На вопрос установщика ответь **y** для запуска при входе в систему. Найди **AI Relay** в меню приложений.

### Подключение двух компьютеров

1. Установи [Tailscale](https://tailscale.com/download) на оба компьютера и подключи их к одной частной сети. На компьютере с моделями оставь Ollama или LM Studio на localhost.
2. В **Быстрый старт → Устройства** выбери ОС компьютера с моделями. Мастер покажет, как получить ключ и включить HTTPS через Tailscale Serve. На клиенте выбери **Подключение → Добавить устройство**, введи имя и адрес и выбери файл ключа.
3. Отправь короткий запрос к модели с префиксом ID устройства, например `fedora::qwen3-coder:30b`. Переименование устройства сохраняет этот ID. В OpenCode укажи адрес из **Подключение** на клиентском компьютере и тот же ID модели.

Для Linux системная служба Relay работает в рамках пользовательского сеанса. На Mac и Windows оставь AI Relay запущенным. Установка Tailscale и подключение к tailnet сохраняются между обновлениями Relay.

### Питание хоста

В **Настройки → Сервисы и автозапуск → Питание хоста** выбери обычную работу ПК, запрет автоматического сна на время работы Relay или таймеры сна от сети и батареи. Настройки экрана находятся рядом. Все таймеры показываются в минутах. Кнопка **Обычная работа ПК** возвращает параметры, которые менял Relay.

- **Linux с GNOME.** Таймеры сна и экрана, автоблокировка. На других Linux с systemd доступен запрет сна, если его разрешает система.
- **macOS.** Таймеры сна и экрана в минутах. Изменение системных таймеров требует подтверждения администратора. Правила запроса пароля задаёт macOS.
- **Windows.** Таймеры сна и экрана в текущей схеме питания. Правила запроса пароля задаёт Windows.

### Обновления

При запуске Relay проверяет публичный релиз GitHub и повторяет проверку примерно раз в сутки, пока окно открыто. Если доступна новая версия, появится уведомление с кнопками **Скачать обновление** и **Позже**. **Позже** откладывает напоминание об этой версии на сутки. В **Настройки → Обновления** можно отключить автоматическую проверку или запустить её вручную. В установленном Relay для Linux нажми **Установить обновление**, если эта кнопка доступна. Relay проверит пакет GitHub, установит его и сам откроется снова. Во время перезапуска текущие запросы к моделям прервутся. Для ручной установки скачай релиз, при желании сверь SHA-256 по `SHA256SUMS.txt`, затем запусти новый установщик или замени приложение в «Программах». На Linux повторный запуск `install.sh` заменяет программу и перезапускает активную службу. Ключи и настройки находятся в пользовательском каталоге конфигурации.

## English

Download your package from [Releases](https://github.com/shintonami/AI_Relay/releases). Use `amd64` for Intel and AMD, or `arm64` for ARM.

- **Fedora 44, Ubuntu 24.04+, Debian 13+, Arch x86-64.** Install your platform's dependencies using the commands above. Extract your Linux archive, run `sh install.sh` from the extracted directory as your desktop user, and open AI Relay from the application menu. Select **y** to start it at sign-in.
- **macOS 13+ on Apple Silicon.** Extract the ZIP and move **AI Relay.app** to Applications. This build uses an ad-hoc signature and may require macOS approval.
- **Windows 10 22H2 / Windows 11 x64.** Run **Setup.exe**, then open AI Relay from Start. Install [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/) if needed.

To connect two machines, join the same private Tailscale network and prepare the host in **Quick start → Devices**. Keep the model server on localhost. On the client, use **Connection → Add a device** with a name, Serve address, and key file. Send a prompt to a device model such as `fedora::qwen3-coder:30b`. Renaming the device preserves its ID. Set OpenCode to the client computer's API address shown in **Connection**.

Relay checks GitHub at startup and roughly once a day while the window is open. If a new version is available, choose **Download update** or **Later**. **Later** snoozes the notice for that version for a day. Use **Settings → Updates** to turn automatic checks off or check manually. On installed Linux builds, **Install update** verifies the GitHub package, installs it, and reopens Relay. The restart interrupts active model requests. For manual installation, verify the SHA-256 in `SHA256SUMS.txt` if desired, then run the installer or replace the macOS app. Linux installation replaces the executable and restarts the running service. Device keys and settings are stored in the user's configuration directory.

### Host power

In **Settings → Services and startup → Host power**, follow system sleep settings, prevent automatic sleep while Relay is running, or set AC and battery sleep timers. Display settings are in the same section. All timers are shown in minutes. **Normal computer operation** restores the settings Relay changed.

- **Linux with GNOME.** Sleep, display, and lock timers. On other systemd-based desktops, sleep prevention is available when permitted by the system.
- **macOS.** Sleep and display timers in minutes. macOS prompts for administrator approval before changing system timers. macOS manages lock screen password settings.
- **Windows.** Sleep and display timers in the active power plan. Windows manages lock screen password settings.
