# Mac → Linux via Tailscale Serve

## Русский

Оба устройства должны состоять в одной сети Tailscale. Правила доступа
tailnet должны разрешать Mac подключаться к Linux на TCP 443.
Если нужен доступ только с одного Mac, ограничь это правило его IP
в Tailscale и портом 443 Fedora. Убери широкие правила, которые уже
разрешают доступ к Fedora. Добавление узкого правила само по себе
не отменяет широкие. Для новых устройств можно включить подтверждение
в админке Tailscale. [Правила доступа](https://tailscale.com/docs/features/access-control)
· [Подтверждение устройств](https://tailscale.com/docs/features/access-control/device-management/device-approval). В этом
примере узел называется `home`. Подставь имя и адрес своего устройства.

## Домашний Linux

Проверь, что Ollama работает на `127.0.0.1:11434`. Если раньше ты
настраивал `OLLAMA_HOST=0.0.0.0:11434` или пробрасывал порт Ollama на
роутере, отключи этот внешний доступ перед переходом на Serve.
Для установленной как системная служба Ollama на Fedora:

```sh
sudo systemctl edit --drop-in=zz-ai-relay-local.conf --stdin ollama.service <<'EOF'
[Service]
Environment="OLLAMA_HOST=127.0.0.1:11434"
EOF
sudo systemctl enable --now ollama.service
sudo systemctl restart ollama.service
ss -ltn '( sport = :11434 )'
```

В выводе ожидается `127.0.0.1:11434`. Затем проверь
`sudo firewall-cmd --permanent --list-all-zones`. Если в какой-то зоне
ещё разрешён `11434/tcp`, убери его командой
`sudo firewall-cmd --permanent --zone=ИМЯ_ЗОНЫ --remove-port=11434/tcp`
и выполни `sudo firewall-cmd --reload`.

Установи [графическое приложение Fedora](fedora-desktop.md#русский).
Затем в терминале Fedora выполни:

```sh
keyfile="${XDG_CONFIG_HOME:-$HOME/.config}/ai-relay/device.key"
(test -f "$keyfile" || "$HOME/.local/lib/ai-relay/relay" keygen "$keyfile") &&
  systemctl --user restart ai-relay.service
```

Relay использует прежний ключ, если он есть. Включи системную службу
Tailscale и проверь существующий маршрут:

```sh
sudo systemctl enable --now tailscaled
tailscale serve status
```

Добавь маршрут [Tailscale Serve](https://tailscale.com/docs/reference/tailscale-cli/serve),
если ещё нет строки `proxy http://127.0.0.1:8788` с пометкой `tailnet only`.
Если Tailscale предложит включить HTTPS для tailnet, выполни его подсказку.

```sh
sudo tailscale serve --bg --https=443 http://127.0.0.1:8788
tailscale serve status
```

Serve должен показывать доступ внутри tailnet. Запомни выданный адрес
`https://<имя>.<tailnet>.ts.net`. На порт 8788 направляются только
проверка доступности, список локальных моделей, чат, аппаратные метрики
и выгрузка моделей из памяти. Панель, системные настройки и управление
устройствами доступны на локальном порту 8080.
Вычислительный вход требует одновременно ключ Relay и идентификатор
пользователя, который добавляет Tailscale Serve. У публичного Funnel
такого идентификатора нет. Подключайся с обычного устройства,
вошедшего в Tailscale под пользователем. Tailscale не передаёт этот
идентификатор для устройств с тегами.

Если на Linux уже настроен Tailscale Funnel или переадресация на роутере,
убери публичный маршрут для Relay и Ollama. Проверь действующую конфигурацию
командами `tailscale serve status` и `tailscale funnel status`.
Служба Tailscale работает в фоне. Для автоматического запуска Relay после
входа в Fedora выбери автозапуск при установке или в настройках Relay.
Блокировка экрана позволяет оставить сеанс активным. Для удалённых запросов
хост должен оставаться включённым и бодрствовать.

## Mac

Если этот узел уже подключался, используй сохранённый `home.key`.
При первом подключении передай файл `device.key` на Mac через доверенный
канал и помести его в папку ключей. В примере файл лежит в Downloads.

```sh
peer_dir="$HOME/Library/Application Support/ai-relay/peers"
mkdir -p -m 700 "$peer_dir"
test -f "$peer_dir/home.key" || install -m 600 "$HOME/Downloads/device.key" "$peer_dir/home.key"
```

Закрой старое окно Relay и запусти новый `.app`, подставив адрес из Serve.
Команда ниже предполагает, что приложение лежит в Applications.

```sh
open -a "/Applications/AI Relay.app" --args -secure-node home=https://YOUR-NODE.YOUR-TAILNET.ts.net
```

Открой **Подключение** и проверь, что у `home` указан режим HTTPS с ключом,
а на **Обзоре** загружаются модели и метрики. Выбери модель `home::...`
в мини-чате и отправь пробный запрос. Для OpenCode используй
`http://127.0.0.1:8787/v1` и ID модели с префиксом `home::`.
Чтобы проверить доступ вне дома, переведи Mac на мобильную точку доступа,
оставив Tailscale включённым, и повтори запрос.

Ключ лежит в файле с правами владельца и применяется только между Relay.
Для отзыва создай новый файл командой `keygen`, перезапусти домашний Relay
с `-share-key-file` для нового файла и обнови копию ключа на Mac.
`keygen` отказывается перезаписывать существующий файл.


## Проверка границы доступа на Linux

`ss -ltn '( sport = :8080 or sport = :8788 or sport = :11434 )'` должен
показать loopback-адреса для Relay и Ollama. Проверь правила firewalld
командой `sudo firewall-cmd --list-all`, особенно если порт 11434 ранее
открывали. Проверь также порт 1234, если используешь LM Studio, и порт 22,
если когда-либо включал SSH. С Mac в tailnet запрос к HTTPS-адресу узла на `/v1/models`
без ключа должен вернуть 401, а `/` и `/api/routing` — 404. Затем проверь
запрос через локальный Relay с настроенным ключом. Для проверки внешнего
доступа повтори запрос к HTTPS-адресу с отключённым Tailscale из другой сети.

Локальный API Mac доступен процессам на этом Mac. Ключ устройства
ограничивает удалённый вычислительный вход. У каждого узла пока один
ключ, общий для его клиентов. Разрешай доступ к узлу только доверенным
устройствам в политике Tailscale.


## English

Join the same private Tailscale network on both devices. Allow the Mac to
reach the Linux device on TCP 443 in the tailnet policy. Keep Ollama on
`127.0.0.1:11434` and point Tailscale Serve to the authenticated share port
`127.0.0.1:8788`. Install the [Fedora desktop app](fedora-desktop.md#english)
and use the Linux commands above to reuse or generate the device key and
restart the Relay user service. Keep `tailscaled` running on Fedora and
Tailscale connected on Mac. The Tailscale window can be closed.

Reuse the previous key or securely copy a newly generated key to the Mac as `home.key` in
`~/Library/Application Support/ai-relay/peers/` with mode 600.
Launch AI Relay with `-secure-node home=https://DEVICE.TAILNET.ts.net`
using the HTTPS address shown by Tailscale Serve. On macOS, pass the
arguments through `open -a "/Applications/AI Relay.app" --args`.

Check that the Connection tab lists the device and that Overview shows
its models and available hardware readings. A request to the remote
`/v1/models` without a key should return 401. The remote endpoints `/`
and `/api/routing` should return 404. Repeat the check from a mobile hotspot
with Tailscale connected, then verify the remote endpoint is unreachable
with Tailscale disconnected. Check `tailscale serve status` and
`tailscale funnel status` and keep public forwarding disabled for Relay
and Ollama.

The compute endpoint requires both the Relay device key and a user
identity forwarded by Tailscale Serve. Funnel traffic and tagged clients
do not carry the required identity. Use a user-signed-in client.
The same access checks apply when a client unloads models from memory on
the host. The dashboard, system settings, and device management stay on localhost.
To restrict access to a single Mac, allow only its Tailscale IP to reach
Fedora on TCP 443 and remove any overlapping broad rules.

To revoke the device key, generate a new file, restart the compute Relay with
`-share-key-file` pointing to it, and replace the client's copy. Keep the
share key separate from provider configuration and source control.
