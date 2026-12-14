"use strict";

const russian = {
  "Install Tailscale": "Скачать Tailscale",
  "Open an administrator PowerShell window on Windows.": "В Windows открой PowerShell от имени администратора.",
  "Computer with the models": "Компьютер с моделями",
  "Computer sending requests": "Компьютер, с которого отправляешь запросы",
  "On the computer with the models": "На компьютере с моделями",
  "Install AI Relay, start your local model server, then run this command to locate or create the device key.": "Установи AI Relay, запусти сервер моделей и выполни команду. Она покажет путь к существующему ключу или создаст новый.",
  "Tailscale Serve": "Tailscale Serve",
  "On the computer sending requests": "На компьютере, с которого отправляешь запросы",
  "For a new connection, transfer device.key to Downloads through a trusted channel. Run the command, then restart AI Relay.": "При первом подключении перенеси device.key в «Загрузки» через доверенный канал. Выполни команду и перезапусти AI Relay.",
  "Restart AI Relay and keep it open on this computer.": "Перезапусти AI Relay и оставь его открытым на этом компьютере.",
  "Open Ollama from the Start menu, then check again.": "Открой Ollama из меню «Пуск» и проверь снова.",
  "Updates": "Обновления",
  "Check for updates": "Проверить обновления",
  "Open release downloads": "Открыть загрузки релиза",
  "Checking for updates…": "Проверяем обновления…",
  "Version {version} is available.": "Доступна версия {version}.",
  "You have the latest version.": "У тебя установлена последняя версия.",
  "Could not check for updates. Try again later.": "Не удалось проверить обновления. Попробуй позже.",
  "Relay sends requests to a model on this computer or on a connected device.": "Relay отправляет запросы модели на этом компьютере или на подключённом устройстве.",
  "Download Ollama": "Скачать Ollama",
  "Check again": "Проверить снова",
  "Use another computer": "Подключить другой компьютер",
  "You can also try a model directly in Relay under Requests.": "Модель можно попробовать и прямо в Relay, во вкладке «Запросы».",
  "Download OpenCode": "Скачать OpenCode",
  "Use the exported JSON in ~/.config/opencode/opencode.json for all chats. If the file exists, add providers.relay and keep your other settings.": "Сохрани JSON в ~/.config/opencode/opencode.json для всех чатов. Если файл уже есть, добавь в него providers.relay и сохрани остальные настройки.",
  "In OpenCode, open /models and select an AI Relay model by its full name. Keep Relay running.": "В OpenCode открой /models и выбери модель AI Relay по полному имени. Оставь Relay запущенным.",
  "Try a model in Relay": "Попробовать модель в Relay",
  "Open Relay": "Перейти в Relay",
  "Ollama is running · {count} local models": "Ollama работает · локальных моделей: {count}",
  "Ollama is running. Download your first model.": "Ollama работает. Скачай первую модель.",
  "Ollama is installed. Start it, then check again.": "Ollama найдена. Запусти её и проверь снова.",
  "Local Ollama did not respond. Install it if needed.": "Локальная Ollama не ответила. Установи её, если она ещё не установлена.",
  "Run this in Terminal, wait for the model to download, then check again.": "Выполни команду в терминале, дождись загрузки модели и проверь снова.",
  "Open Ollama from Applications, then check again.": "Открой Ollama из папки «Программы» или запусти её командой ниже, затем проверь снова.",
  "Start Ollama in a terminal, leave it running, then check again.": "Запусти Ollama в терминале, оставь его открытым и проверь снова.",
  "You can continue with {count} models on connected devices.": "Можно продолжить с моделями подключённых устройств: {count}.",
  "For now, use Relay": "Пока пользоваться Relay",
  "Copy OpenCode configuration": "Скопировать конфигурацию OpenCode",
  "OpenCode configuration": "Конфигурация OpenCode",
  "Copy JSON": "Скопировать JSON",
  "Back": "Назад",
  "Next": "Далее",
  "Done": "Готово",
  "Connect both devices to the same Tailscale network. Keep Ollama on localhost.": "Подключи оба устройства к одной сети Tailscale. Оставь Ollama доступной только на localhost.",
  "Fedora · after installing AI Relay": "Fedora · после установки AI Relay",
  "The Relay service runs in the background. You can close the terminal.": "Служба Relay работает в фоне. Терминал можно закрыть.",
  "Fedora · Tailscale Serve": "Fedora · Tailscale Serve",
  "If prompted, enable HTTPS and leave Funnel off. Copy the HTTPS address from Serve.": "Если Tailscale попросит, включи HTTPS. Оставь Funnel выключенным. Скопируй HTTPS-адрес из вывода Serve.",
  "Mac · Finder and Terminal": "Mac · Finder и Терминал",
  "For a new connection, transfer device.key to Downloads on the Mac through a trusted channel. Put AI Relay.app in Applications and quit AI Relay before running this command.": "При первом подключении безопасно перенеси device.key в «Загрузки» на Mac. Помести AI Relay.app в «Программы» и выйди из AI Relay перед запуском команды.",
  "HTTPS address from Serve": "HTTPS-адрес из вывода Serve",
  "In Overview, select home and check that its models appear. Send a test request to a home:: model.": "В «Обзоре» выбери home и проверь список моделей. Отправь пробный запрос модели с префиксом home::.",
  "In Connection, copy the OpenCode configuration. On Mac, use ~/.config/opencode/opencode.json for all chats. If the file exists, add providers.relay to it and keep your other settings. Reopen the model picker and search by the full model name.": "В «Подключении» скопируй конфигурацию OpenCode. На Mac для всех чатов используй ~/.config/opencode/opencode.json. Если файл уже есть, добавь в него providers.relay и сохрани остальные настройки. Открой список моделей заново и найди модель по полному имени.",
  "Press Command+C or Ctrl+C to copy.": "Для копирования нажми Command+C или Ctrl+C.",
  "Services": "Сервисы",
  "Select LM Studio in Settings → Services and startup.": "Выбери LM Studio в «Настройки → Сервисы и автозапуск».",
  "Service settings": "Настроить сервисы",
  "General": "Основные",
  "Services and startup": "Сервисы и автозапуск",
  "Local model engine": "Локальный движок моделей",
  "Provider on this device": "Провайдер на этом устройстве",
  "Startup": "Автозапуск",
  "Interface scale": "Масштаб интерфейса",
  "Reset scale": "Сбросить",
  "Start Relay automatically when you sign in on this computer.": "Запускай Relay автоматически при входе в систему на этом компьютере.",
  "Start Relay at login": "Запускать Relay при входе",
  "Open the model engine and Tailscale with Relay": "Открывать движок моделей и Tailscale вместе с Relay",
  "Keep Tailscale signed in. For LM Studio, also enable its own server at login.": "Оставь Tailscale подключённым. Для LM Studio также включи запуск сервера при входе в её настройках.",
  "Fedora system services can start before login. Run the command on this computer as an administrator.": "Системные службы Fedora могут запускаться до входа. Выполни команду на этом компьютере с правами администратора.",
  "For LM Studio, configure the llmster system service before enabling it.": "Для LM Studio сначала настрой системную службу llmster.",
  "LM Studio startup guide": "Инструкция по автозапуску LM Studio",
  "Running": "Работает",
  "Local model server": "Локальный сервер моделей",
  "Checking…": "Проверяем…",
  "Private network": "Приватная сеть",
  "Secure peer reachable": "Защищённое устройство доступно",
  "System service running": "Системная служба запущена",
  "No active system service detected": "Активная системная служба не обнаружена",
  "Tailscale connected": "Tailscale подключён",
  "Tailscale disconnected": "Tailscale отключён",
  "Check the Tailscale app": "Проверь приложение Tailscale",
  "Device sharing": "Доступ с других устройств",
  "Private listener running": "Закрытый порт работает",
  "Changes apply to new requests on this device.": "Выбор действует для новых запросов на этом устройстве.",
  "The engine is set by the launch command.": "Движок задан командой запуска.",
  "Allow AI Relay in System Settings → General → Login Items.": "Разреши AI Relay в «Системные настройки → Основные → Объекты входа».",
  "Startup control is available in the installed desktop app.": "Управление автозапуском доступно в установленном приложении.",
  "Service settings unavailable.": "Настройки сервисов недоступны.",
  "Could not change the model engine.": "Не удалось сменить движок моделей.",
  "Could not change startup settings.": "Не удалось изменить автозапуск.",
  "Appearance": "Оформление",
  "Interface theme": "Тема интерфейса",
  "Dark": "Тёмная",
  "Light": "Светлая",
  "System": "Как в системе",
  "Where to download models": "Где скачать модели",
  "Choose a local model and copy its tag into ollama pull.": "Выбери локальную модель и выполни ollama pull с её тегом.",
  "Browse GGUF models. Check the publisher, license, and file size before downloading.": "Каталог моделей GGUF. Перед скачиванием проверь автора, лицензию и размер файла.",
  "LM Studio download guide": "Как скачать модель в LM Studio",
  "Use Discover in LM Studio to search by name or paste a Hugging Face model link.": "В разделе Discover в LM Studio найди модель по имени или вставь ссылку с Hugging Face.",
  "Download the model on the computer that will run it. Then check again or refresh Models in Relay.": "Скачай модель на компьютер, который будет её запускать. Затем проверь сервер снова или обнови список моделей в Relay.",
  "Host power": "Питание хоста",
  "Host mode": "Режим работы",
  "Normal computer operation": "Обычная работа ПК",
  "Screen off, computer awake": "Монитор гаснет, ПК не засыпает",
  "Screen off and locked, computer awake": "Монитор гаснет, ПК блокируется и не засыпает",
  "Screen on and locked, computer awake": "Монитор включён, ПК блокируется и не засыпает",
  "Previous stay-awake setting": "Предыдущая настройка сна",
  "Turn off display after inactivity (seconds)": "Гасить экран после простоя (секунды)",
  "Lock after inactivity (seconds)": "Блокировать после простоя (секунды)",
  "Lock after the display turns off (seconds)": "Блокировать после гашения экрана (секунды)",
  "Display and lock timers are available in a local GNOME session.": "Таймеры экрана и блокировки доступны в локальном сеансе GNOME.",
  "Relay is keeping this host awake.": "Relay удерживает компьютер от сна.",
  "Sleep follows your system settings.": "Сон управляется настройками системы.",
  "The system did not grant the sleep inhibitor.": "Система не разрешила Relay удерживать компьютер от сна.",
  "Apply host mode": "Применить режим",
  "Host mode applied.": "Режим применён.",
  "Could not apply the host mode.": "Не удалось применить режим.",
  "This mode disables automatic locking. You can still lock the session manually.": "Этот режим отключает автоблокировку. Сеанс можно заблокировать вручную.",
  "Normal mode restores the display settings changed by Relay.": "Обычный режим возвращает настройки экрана, изменённые Relay.",
  "The screen locks immediately when this timer expires.": "Экран блокируется сразу по истечении таймера.",
  "Enable Unblank Lock Screen and set its display timeout to Never.": "Включи Unblank Lock Screen и установи в нём таймер гашения в «Никогда».",
  "Turn off Unblank Lock Screen so the monitor can turn off when locked.": "Выключи Unblank Lock Screen, чтобы монитор гас при блокировке.",
  "Unblank Lock Screen extension": "Расширение Unblank Lock Screen",
  "Caffeine can pause the idle display and lock timers. Relay keeps only the computer awake.": "Caffeine может приостанавливать таймеры экрана и блокировки. Relay отдельно удерживает компьютер от сна.",
  "Quick start": "Быстрый старт",
  "Close": "Закрыть",
  "Model server": "Сервер моделей",
  "Choose a client": "Выбери клиент",
  "Client": "Клиент",
  "Other OpenAI-compatible client": "Другой OpenAI-совместимый клиент",
  "Checking the local model server…": "Проверяем локальный сервер моделей…",
  "Start a model server or connect another device to see models here.": "Запусти сервер моделей или подключи другое устройство, чтобы увидеть здесь модели.",
  "API base URL: {id}": "Базовый адрес API: {id}",
  "Use LM Studio": "Использовать LM Studio",
  "Download LM Studio": "Скачать LM Studio",
  "Download a model in LM Studio and start its local server on port 1234. Keep the server on this computer only.": "Скачай модель в LM Studio. Во вкладке Developer запусти локальный сервер на порту 1234. Оставь его доступным только на этом компьютере.",
  "LM Studio is running · {count} local models": "LM Studio работает · локальных моделей: {count}",
  "LM Studio is running. Download your first model in LM Studio.": "LM Studio работает. Скачай в ней первую модель.",
  "LM Studio did not respond. Start its local server, then check again.": "LM Studio не ответила. Запусти её локальный сервер и проверь снова.",
  "Run openclaw onboard and choose Custom Provider.": "Выполни openclaw onboard и выбери Custom Provider.",
  "Paste the API base URL, select OpenAI compatibility and enter the full model ID.": "Вставь базовый адрес API, выбери совместимость OpenAI и введи полный ID модели.",
  "Run hermes model and choose Custom endpoint.": "Выполни hermes model и выбери Custom endpoint.",
  "Enter the API base URL and the full model ID. Use Chat Completions if asked for an API mode.": "Введи базовый адрес API и полный ID модели. Если появится выбор режима API, укажи Chat Completions.",
  "Open Settings → Models → Add model provider → Custom model API.": "Открой Settings → Models → Add model provider → Custom model API.",
  "Set Provider ID to ai-relay and select OpenAI Chat Completions. Paste the API base URL, then fetch models or enter the full model ID.": "Укажи ai-relay как Provider ID и выбери OpenAI Chat Completions. Вставь базовый адрес API, затем загрузи список моделей или введи полный ID вручную.",
  "In Cline settings, choose OpenAI Compatible as the API provider.": "В настройках Cline выбери OpenAI Compatible в поле API Provider.",
  "Set Base URL and Model ID to the values above. Save and select the model.": "Вставь значения выше в Base URL и Model ID. Сохрани настройки и выбери модель.",
  "Set OPENAI_API_BASE to the URL above and OPENAI_API_KEY to local-relay in the terminal where you run Aider.": "В терминале для Aider задай OPENAI_API_BASE равным адресу выше и OPENAI_API_KEY равным local-relay.",
  "Run aider --model openai/<model-id>, replacing <model-id> with the full ID above.": "Выполни aider --model openai/<model-id>, подставив полный ID модели из списка выше.",
  "Select a custom OpenAI-compatible provider that uses Chat Completions.": "Выбери пользовательский OpenAI-совместимый провайдер с режимом Chat Completions.",
  "Paste the API base URL and the full model ID, then send a test message.": "Вставь базовый адрес API и полный ID модели, затем отправь пробное сообщение.",
  "If the client requires an API key, enter local-relay as a placeholder. Run the client and Relay on the same computer.": "Если поле API Key обязательное, укажи local-relay. Клиент и Relay должны работать на одном компьютере.",
  "Clients": "Клиенты",
  "Add a device": "Добавить устройство",
  "Request priorities": "Приоритеты запросов",
  "Higher priority requests move ahead in the queue. Active responses keep running.": "Запросы с высоким приоритетом идут раньше. Уже начатые ответы продолжаются.",
  "Parallel generations": "Параллельные генерации",
  "Interactive clients": "Интерактивные клиенты",
  "Standard clients": "Обычные клиенты",
  "Background agents": "Фоновые агенты",
  "Save priorities": "Сохранить приоритеты",
  "Configure a client": "Настроить клиента",
  "Open Devices in this guide to connect a Linux or Mac with Ollama.": "Открой раздел «Устройства» в этой инструкции, чтобы подключить Linux или Mac с Ollama.",
  "Check the device and its models in Overview, then send a test message in Requests.": "Проверь устройство и модели в «Обзоре», затем отправь пробное сообщение в «Запросах».",
  "Open Connection to copy the API address and model ID into your client.": "В разделе «Подключение» скопируй адрес API и ID модели в свой клиент.",
  "Join the same private Tailscale network on both devices. Keep Ollama on loopback.": "Подключи оба устройства к одной приватной сети Tailscale. Оставь Ollama доступной только на localhost.",
  "On the compute device, generate a device key, start Relay with -share-port 8788, then run Tailscale Serve.": "На вычислительном устройстве создай ключ, запусти Relay с -share-port 8788 и включи Tailscale Serve.",
  "Copy the key securely to the client device, name it home.key in the peers directory, and restart Relay with the Serve URL.": "Безопасно перенеси ключ на клиентское устройство, сохрани его как home.key в папке peers и перезапусти Relay с адресом Serve.",
  "Replace the example URL with the address shown by Tailscale Serve.": "Замени адрес из примера на адрес, который покажет Tailscale Serve.",
  "Use the local Relay API address and a model ID from Connection. For OpenCode, add the following field to the Relay provider.": "Укажи локальный адрес API и ID модели из раздела «Подключение». В конфигурации OpenCode добавь это поле провайдеру Relay.",
  "Background agents can send X-Relay-Client: background. Clients without a header use the standard priority.": "Для фоновых агентов передавай X-Relay-Client: background. Клиенты без заголовка получают обычный приоритет.",
  "Set the priorities on the device receiving the requests. Agent schedules are configured in the agent itself.": "Задай приоритеты на устройстве, которое принимает запросы. Расписание настраивается в самом агенте.",
  "Low": "Низкий",
  "Normal": "Обычный",
  "High": "Высокий",
  "{running} running · {waiting} queued": "В работе: {running} · В очереди: {waiting}",
  "Priorities saved.": "Приоритеты сохранены.",
  "Could not save priorities.": "Не удалось сохранить приоритеты.",
  "The generation queue is busy. Try again shortly.": "Очередь генерации занята. Попробуй чуть позже.",
  "Model routing": "Маршрутизация моделей",
  "Use relay-auto in your client to follow this profile.": "Выберите relay-auto в клиенте, чтобы использовать этот профиль.",
  "Primary model": "Основная модель",
  "Fallback model": "Запасная модель",
  "Save routing": "Сохранить",
  "Routing saved.": "Маршрут сохранён.",
  "Could not save routing. Choose two different models or leave the fallback empty.": "Не удалось сохранить маршрут. Выберите разные модели или оставьте запасную пустой.",
  "Automatic routing disabled": "Автоматический маршрут выключен",
  "No fallback": "Без запасной модели",
  "Routed to {target}": "Выбранная модель: {target}",
  "Load over time": "Нагрузка во времени",
  "Chart range": "Период графика",
  "Hardware utilization over time": "Загрузка оборудования во времени",
  "1 minute": "1 минута",
  "5 minutes": "5 минут",
  "15 minutes": "15 минут",
  "{minutes} min ago": "−{minutes} мин",
  "Now": "Сейчас",
  "Monitoring": "Мониторинг",
  "Refresh interval": "Частота обновления",
  "1 second": "1 секунда",
  "2 seconds": "2 секунды",
  "5 seconds": "5 секунд",
  "Panel transparency": "Прозрачность панелей",
  "Device connections": "Подключения устройств",
  "Remote devices can use HTTPS with a device key through Tailscale Serve.": "Удалённые устройства можно подключить через Tailscale Serve по HTTPS с ключом.",
  "This device": "Это устройство",
  "HTTPS with device key": "HTTPS с ключом устройства",
  "Trusted network endpoint": "Адрес в доверенной сети",
  "Devices": "Устройства",
  "Endpoint unavailable": "Сервис недоступен",
  "Device status unavailable.": "Статус устройств недоступен.",
  "GPU activity": "Загрузка GPU",
  "Last 30 samples": "Последние 30 замеров",
  "Input: {input} tokens · Output: {output} tokens": "Вход: {input} токенов · Выход: {output} токенов",
  "Average request speed: {rate} tok/s": "Средняя скорость запроса: {rate} ток/с",
  "Average request speed unavailable": "Средняя скорость запроса недоступна",
  "Session history": "История сеанса",
  "Clear history": "Очистить историю",
  "Only prompts sent from this window appear here.": "Здесь только запросы, отправленные из этого окна.",
  "Waiting for the first text…": "Ожидаем начало ответа…",
  "Receiving answer…": "Получаем ответ…",
  "GPU memory": "Видеопамять",
  "Checking Relay": "Подключение к Relay…",
  "Overview": "Обзор",
  "Requests": "Запросы",
  "Connection": "Подключение",
  "Settings": "Настройки",
  "Hardware load": "Нагрузка устройства",
  "Local": "Локально",
  "Reading hardware…": "Получение показателей…",
  "Models": "Модели",
  "Refresh": "Обновить",
  "Loading models…": "Загрузка моделей…",
  "Try a prompt": "Пробный запрос",
  "Model": "Модель",
  "Select a model": "Выберите модель",
  "Prompt": "Запрос",
  "Generate": "Запустить",
  "Stop": "Остановить",
  "Active generations": "Активные генерации",
  "API endpoint": "Адрес API",
  "Use this base URL in an OpenAI-compatible client.": "Укажите этот базовый адрес в клиенте с поддержкой OpenAI API.",
  "Copy URL": "Скопировать адрес",
  "Client model ID": "ID модели для клиента",
  "Choose the model to configure in OpenCode": "Выберите модель для настройки OpenCode",
  "Copy model ID": "Скопировать ID модели",
  "Language": "Язык",
  "Interface language": "Язык интерфейса",
  "Workspace": "Рабочее пространство",
  "Compute device": "Устройство для вычислений",
  "Model response": "Ответ модели",
  "API base URL": "Базовый адрес API",
  "Ask your model something…": "Введите запрос к модели…",
  "Relay online": "Relay работает",
  "Relay unavailable": "Relay недоступен",
  "{count} available": "Доступно моделей: {count}",
  "No models available.": "Нет доступных моделей.",
  "Could not load models.": "Не удалось загрузить список моделей.",
  "Request failed (HTTP {status}).": "Ошибка запроса (HTTP {status}).",
  "The stream ended before generation finished.": "Поток оборвался до завершения генерации.",
  "The model returned an error.": "Модель вернула ошибку.",
  "Generating…": "Генерация…",
  "No text returned.": "Модель не вернула текст.",
  "Complete": "Готово",
  "Stopped": "Остановлено",
  "Generation failed.": "Ошибка генерации.",
  "Copied": "Скопировано",
  "URL selected. Copy it manually.": "Адрес выделен. Скопируйте его вручную.",
  "{count} running": "Запущено: {count}",
  "No active generations.": "Нет активных генераций.",
  "Could not stop generation.": "Не удалось остановить генерацию.",
  "Could not load active generations.": "Не удалось загрузить активные генерации.",
  "Hardware readings unavailable.": "Показатели недоступны.",
  "Unavailable": "Недоступно",
  "CPU": "Процессор",
  "RAM": "Оперативная память",
  "GiB": "ГиБ",
  "MiB VRAM": "МиБ видеопамяти",
  "Updated {time}": "Обновлено в {time}",
  "GPU readings unavailable": "Данные о видеокарте недоступны",
  "Hardware readings unavailable. Check the selected Relay node.": "Показатели недоступны. Проверьте подключение выбранного узла.",
  "Model ID: {id}": "ID модели: {id}",
  "The model server is unavailable. Check the Relay connection.": "Сервер моделей недоступен. Проверь подключение Relay.",
  "The model server timed out.": "Сервер моделей не ответил вовремя.",
  "The selected model or device was not found.": "Выбранная модель или устройство не найдены.",
  "Generation was stopped in Relay.": "Генерация остановлена в Relay."
};

const nativeLanguage = window.webkit?.messageHandlers?.relayLanguage;
function getLanguage() {
  if (nativeLanguage) return window.relaySavedLanguage;
  try { return localStorage.getItem("relay-language"); } catch { return null; }
}

const savedLanguage = getLanguage();
let language = savedLanguage === "ru" ? "ru" : "en";

function t(key, values = {}) {
  const pattern = language === "ru" ? (russian[key] ?? key) : key;
  return pattern.replace(/\{(\w+)\}/g, (match, name) => values[name] ?? match);
}

const messages = new Map();
function say(element, key, values) {
  messages.set(element, { key, values });
  element.textContent = t(key, values);
}

function translate() {
  document.documentElement.lang = language;
  for (const element of document.querySelectorAll("[data-i18n]")) {
    element.textContent = t(element.dataset.i18n);
  }
  for (const [attribute, data] of [["aria-label", "i18nLabel"], ["placeholder", "i18nPlaceholder"]]) {
    const selector = attribute === "aria-label" ? "[data-i18n-label]" : "[data-i18n-placeholder]";
    for (const element of document.querySelectorAll(selector)) {
      element.setAttribute(attribute, t(element.dataset[data]));
    }
  }
  for (const [element, { key, values }] of messages) {
    element.textContent = t(key, values);
  }
}

function setupLanguage(onChange) {
  const chooser = document.getElementById("welcome");
  const select = document.getElementById("interface-language");
  select.value = language;
  const choose = (value) => {
    language = value;
    select.value = value;
    if (nativeLanguage) nativeLanguage.postMessage(value);
    else {
      try { localStorage.setItem("relay-language", value); } catch { /* Session-only when storage is disabled. */ }
    }
    translate();
    onChange();
    if (chooser.open) chooser.close();
  };
  select.addEventListener("change", () => choose(select.value));
  for (const button of chooser.querySelectorAll("[data-language]")) {
    button.addEventListener("click", () => choose(button.dataset.language));
  }
  chooser.addEventListener("cancel", (event) => event.preventDefault());
  translate();
  if (savedLanguage !== "en" && savedLanguage !== "ru") chooser.showModal();
}

function localizedOption(key, value) {
  const option = new Option(t(key), value);
  option.dataset.i18n = key;
  return option;
}

function messageError(key) {
  return Object.assign(new Error(t(key)), { messageKey: key });
}
