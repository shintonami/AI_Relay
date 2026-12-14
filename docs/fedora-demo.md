# Mac → Fedora smoke test

## Русский

1. Подключи Fedora и Mac по [инструкции Tailscale Serve](secure-connection.md#русский).
2. В «Обзоре» на Mac выбери домашний узел и проверь список моделей и доступные метрики.
3. Отправь пробный запрос к модели `home::…`. Проверь потоковый ответ, счётчик токенов, скорость и график. Попробуй остановить длинный ответ.
4. В OpenCode добавь тот же ID и укажи API Mac. Выбери модель через `/models` и отправь короткий запрос.
5. Если настроен резерв, останови домашний Relay и отправь **новый** запрос с моделью `relay-auto`. Проверь, что ответила резервная модель.
6. На домашнем узле задай одну параллельную генерацию. Поставь в очередь фоновый запрос, затем интерактивный, пока выполняется предыдущая генерация. После её окончания следующим должен пойти интерактивный запрос.

## English

1. Connect Fedora and Mac following the [Tailscale Serve guide](secure-connection.md#english).
2. Select the home device in Overview on the Mac and check its models and available metrics.
3. Send a test request to a `home::…` model. Check streaming, token counts, speed, and the hardware chart. Try canceling a long response.
4. Configure the Mac Relay URL and the same model ID in OpenCode. Select it with `/models` and send a short request.
5. If you have configured a fallback, stop the home Relay and send a **new** request to `relay-auto`. Check that the fallback model answered.
6. Set the home device to one concurrent generation. Queue a background request followed by an interactive request while another generation is running. After it completes, the interactive request should run next.
