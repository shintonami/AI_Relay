# AI Relay for Fedora

## Русский

Скопируй на Fedora архив `ai-relay-linux-amd64-v1.0.2.tar.gz` и открой терминал в папке с архивом. Для ARM64 используй архив с суффиксом `arm64`.

```sh
sudo dnf install gtk4 webkitgtk6.0 python3-gobject gobject-introspection
tar -xzf ai-relay-linux-amd64-v1.0.2.tar.gz
cd ai-relay-linux-amd64
sh install.sh
```

Если Relay уже запущен из терминала, останови его через **Ctrl+C** в той вкладке. Затем найди **AI Relay** в меню приложений и открой его.

Установщик предлагает включить автозапуск пользовательской службы `ai-relay.service`. Enter сохраняет текущую настройку. Параметр доступен и в «Настройки → Сервисы и автозапуск». Окно запускает службу сразу. Если автозапуск включён, служба стартует при входе в Fedora. После закрытия окна служба продолжает работать. Чтобы Mac продолжал получать ответы, оставь Fedora включённой, без сна и с активным сеансом пользователя. Сеанс можно заблокировать. Ollama и Tailscale должны работать. При наличии прежнего `device.key` служба поднимает защищённый порт `127.0.0.1:8788`, который использует существующий Tailscale Serve.

Статус службы: `systemctl --user status ai-relay.service`. Последние сообщения: `journalctl --user -u ai-relay.service -n 30 --no-pager`. Остановить сервер вручную можно через `systemctl --user stop ai-relay.service`.

### Питание хоста

В **Настройки → Сервисы и автозапуск → Питание хоста** независимо
настраиваются сон компьютера и экран.

- **Сон компьютера.** Использовать настройки GNOME, держать ПК доступным
  пока работает служба Relay или задать таймеры от сети и от батареи.
  Ноль выключает автоматический сон для выбранного источника питания.
- **Экран и блокировка.** Использовать настройки GNOME, гасить монитор
  без автоблокировки, гасить и блокировать с выбранной задержкой или
  блокировать с включённым экраном. Для последнего варианта нужно
  расширение [Unblank Lock Screen](https://extensions.gnome.org/extension/1414/unblank/)
  с таймером гашения «Никогда». Выключи расширение перед возвратом к
  режимам с погашенным экраном.
- **Обычная работа ПК.** Снимает запрет сна Relay и восстанавливает
  параметры питания, изменённые Relay. Более поздние изменения в
  настройках GNOME сохраняются.

Таймеры доступны в локальном сеансе GNOME. Caffeine может приостановить
системные таймеры простоя. Запрет автоматического сна Relay действует
отдельно, пока запущена его служба.

Если раньше работал собственный таймер `lock-after-idle.timer`,
останови его через `systemctl --user disable --now lock-after-idle.timer`.
Для поиска других старых переопределений запусти `sh diagnose-power.sh`
из распакованного архива в терминале Fedora. Скрипт только читает настройки.

## English

Copy `ai-relay-linux-amd64-v1.0.2.tar.gz` to Fedora and open a terminal in its folder. Use the archive ending in `arm64` on ARM64. Install the dependencies, extract the archive and run `sh install.sh` as shown above. Stop any manually started Relay with **Ctrl+C** in its terminal, then open **AI Relay** from the applications menu.

The installer asks whether to start the `ai-relay.service` user service at sign-in. Enter keeps the current setting. You can also change it in Settings → Services and startup. Opening the app starts the server immediately. The service continues after the window closes. Keep Fedora awake and logged in with Ollama and Tailscale running for remote access. When the existing `device.key` is present, the service enables the authenticated loopback port `8788` for the existing Tailscale Serve configuration.

From the repository, run `sh desktop/linux/build.sh amd64` or `sh desktop/linux/build.sh arm64` to create an archive.


### Host power

Under **Settings → Services and startup → Host power**, set sleep and
screen behavior independently. Choose system sleep settings, keep the
computer awake while the Relay service is running, or set separate AC
and battery sleep timers. Zero disables automatic sleep for that source.

On local GNOME sessions, choose when the display turns off and whether
and when the session locks. Keeping the display on at the lock screen
requires the [Unblank Lock Screen extension](https://extensions.gnome.org/extension/1414/unblank/)
with its display timeout set to Never.

**Normal computer operation** releases Relay's sleep inhibitor and
restores power settings it changed, preserving later changes made in
GNOME. Caffeine can still pause the desktop idle timers. Run
`sh diagnose-power.sh` from the extracted archive to find older overrides.
