<div align="center">
  <img src="docs/assets/ai-relay-icon.svg" width="104" alt="AI Relay">
  <h1>AI Relay</h1>
  <p>Run AI models on your own computers. Use them from one app.</p>
  <a href="#русский">Русский</a> · <a href="#english">English</a> · <a href="https://github.com/shintonami/AI_Relay/releases/latest">Downloads</a>
</div>

## Русский

AI Relay — настольное приложение для доступа к моделям Ollama и LM Studio на своих компьютерах. Запусти модель на домашнем ПК с видеокартой, а запросы отправляй с ноутбука из AI Relay или OpenCode. Вычисления выполняются там, где запущена модель.

### Установка

Выбери пакет в [GitHub Releases](https://github.com/shintonami/AI_Relay/releases/latest) и открой [пошаговую инструкцию](docs/install.md#русский).

| Система | Пакет |
| --- | --- |
| Fedora, Ubuntu, Debian, Arch Linux | Общий Linux-архив для `amd64` или `arm64`. Для Arch предназначен `amd64`. |
| macOS на Apple Silicon | ZIP с `AI Relay.app` |
| Windows x64 | Графический установщик `Setup.exe` |

### Первый запуск

1. Запусти **Ollama** или локальный сервер **LM Studio** на компьютере с моделями. Проверь модель через **Запросы**.
2. Если работаешь с другого компьютера, подключи оба устройства к одной сети Tailscale. В мастере **Быстрый старт → Устройства** подготовь хост. На клиенте открой **Подключение → Добавить устройство** и укажи имя, адрес Serve и файл ключа. Для домашней Fedora и Mac есть [отдельный пример](docs/secure-connection.md#русский).
3. В **Подключение** скопируй локальный адрес API и конфигурацию OpenCode. Проверь удалённую модель по полному ID, например `fedora::qwen3-coder:30b`. В списке устройств можно переименовать подпись, сохранив прежние ID моделей для OpenCode.

### Возможности

- Список моделей и состояние доступных устройств.
- Потоковые ответы, отмена генерации, история мини-чата за текущий сеанс и скорость в токенах в секунду.
- Графики доступных показателей CPU, RAM, GPU и видеопамяти, приоритеты интерактивных и фоновых запросов.
- Выбор основной и резервной модели через `relay-auto`, если включена маршрутизация.
- Русский и английский интерфейс, темы и масштаб, настройки питания хоста в Linux GNOME, macOS и Windows.

### Подключение и обновления

Локальный API и управление доступны на localhost. Удалённый доступ к генерации требует приватной сети Tailscale, HTTPS через Serve и ключ устройства. Храни файл ключа у владельца устройства. В OpenCode используется адрес локального Relay, ключ устройства хранит сам Relay. [Как устроено соединение](docs/secure-connection.md#русский)

Relay показывает уведомление, когда в GitHub появляется новая версия. В **Настройки → Обновления** можно отключить автоматическую проверку или проверить версию вручную. В установленном Relay для Linux доступна установка обновления из приложения, если для релиза есть проверяемый пакет. Для ручного обновления запусти скачанный установщик или замени приложение в «Программах». В релизе есть файл контрольных сумм `SHA256SUMS.txt`.

## English

AI Relay is a desktop app for accessing Ollama and LM Studio models across your own computers. Run a model on a home machine with a GPU and send prompts from a laptop using AI Relay or OpenCode. The model runs on the computer that hosts it.

### Install

Choose a package from [GitHub Releases](https://github.com/shintonami/AI_Relay/releases/latest) and follow the [installation guide](docs/install.md#english).

| System | Package |
| --- | --- |
| Fedora, Ubuntu, Debian, Arch Linux | Shared Linux archive for `amd64` or `arm64`. Use `amd64` on Arch. |
| macOS on Apple Silicon | ZIP containing `AI Relay.app` |
| Windows x64 | Graphical `Setup.exe` installer |

### First run

1. Start **Ollama** or the **LM Studio** local server on the computer with the models. Try a model in **Requests**.
2. To use it from another computer, connect both devices to the same Tailscale network. Prepare the host in **Quick start → Devices**. On the client, open **Connection → Add a device** and enter its name, Serve address, and key file. See the [Fedora host and Mac client example](docs/secure-connection.md#english).
3. In **Connection**, copy the local API address and the OpenCode configuration. Select the full model ID, such as `fedora::qwen3-coder:30b`. Rename a device in Connection to change its display name while keeping its model IDs stable.

### Features

- Model inventory and device availability.
- Streaming, cancellation, session chat history, and generation speed in tokens per second.
- Available CPU, RAM, GPU, and VRAM charts, and priorities for interactive and background requests.
- Primary and fallback model routing via `relay-auto` when configured.
- English and Russian interfaces, themes, scaling, and host power settings on Linux GNOME, macOS, and Windows.

### Connections and updates

The local API and management interface listen on localhost. Remote inference uses your private Tailscale network, HTTPS via Serve, and a device key. OpenCode connects to the local Relay, which stores the device key. [Connection details](docs/secure-connection.md#english)

Relay shows a notice when a new release is available. Use **Settings → Updates** to turn off automatic checks or check manually. Installed Linux builds can install updates in the app when a verified release package is available. For manual updates, run the downloaded installer or replace the macOS app. Releases include `SHA256SUMS.txt`.

## Сборка / Build

Go 1.25+. Для Mac нужны Xcode Command Line Tools. Windows requires the .NET 10 SDK and Inno Setup 6.

```sh
go test ./...
go test -race ./...
sh desktop/linux/build.sh amd64
sh desktop/linux/build.sh arm64
sh desktop/macos/build.sh
```

```powershell
./desktop/windows/build.ps1
```

[MIT License](LICENSE) · [Project roadmap / Дорожная карта](PROJECT.md)
