# AI Relay 1.0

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
tar -xzf ai-relay-linux-amd64-v1.0.0.tar.gz
cd ai-relay-linux-amd64
sh install.sh
```

Если старый Relay ещё работает из терминала, останови его через **Ctrl+C** перед открытием нового окна. На вопрос установщика ответь **y** для запуска при входе в систему. Найди **AI Relay** в меню приложений.

### Подключение двух компьютеров

1. Установи [Tailscale](https://tailscale.com/download) на оба компьютера и подключи их к одной частной сети. На компьютере с моделями оставь Ollama или LM Studio на localhost.
2. На любом из устройств открой **Быстрый старт → Устройства**, выбери систему компьютера с моделями и систему клиента. Мастер покажет команды для ключа, HTTPS через Tailscale Serve и сохранения узла.
3. После перезапуска клиента отправь короткий запрос к модели с префиксом `home::`. В OpenCode укажи адрес из **Подключение** на клиентском компьютере и тот же ID модели.

Для Linux системная служба Relay работает в рамках пользовательского сеанса. На Mac и Windows оставь AI Relay запущенным. Установка Tailscale и подключение к tailnet сохраняются между обновлениями Relay.

### Обновления

Нажми **Настройки → Обновления → Проверить обновления**. Приложение запрашивает публичные метаданные GitHub и показывает ссылку на пакет. Для установки скачай релиз, при желании сверь SHA-256 по `SHA256SUMS.txt`, затем запусти новый установщик или замени приложение в «Программах». На Linux повторный запуск `install.sh` заменяет программу и перезапускает активную службу. Ключи и настройки находятся в пользовательском каталоге конфигурации.

## English

Download your package from [Releases](https://github.com/shintonami/AI_Relay/releases). Use `amd64` for Intel and AMD, or `arm64` for ARM.

- **Fedora 44, Ubuntu 24.04+, Debian 13+, Arch x86-64.** Install your platform's dependencies using the commands above. Extract your Linux archive, run `sh install.sh` from the extracted directory as your desktop user, and open AI Relay from the application menu. Select **y** to start it at sign-in.
- **macOS 13+ on Apple Silicon.** Extract the ZIP and move **AI Relay.app** to Applications. This build uses an ad-hoc signature and may require macOS approval.
- **Windows 10 22H2 / Windows 11 x64.** Run **Setup.exe**, then open AI Relay from Start. Install [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/) if needed.

To connect two machines, join the same private Tailscale network and choose both platforms in **Quick start → Devices**. Keep the model server on localhost. Use the generated commands on the corresponding devices, restart Relay and send a prompt to a `home::` model. Set OpenCode to the client computer's API address shown in **Connection**.

Use **Settings → Updates → Check for updates** to find the newest package. Verify the SHA-256 in `SHA256SUMS.txt` if desired, then run the installer or replace the macOS app. Linux installation replaces the executable and restarts the running service. Device keys and settings are stored in the user's configuration directory.
