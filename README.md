<div align="center">
  <img src="docs/assets/ai-relay-icon.svg" width="104" height="104" alt="AI Relay logo">
  <h1>AI Relay</h1>
  <p>Твои модели. Твои компьютеры. Одно приложение.<br>Run AI models on your own computers and use them from one desktop app.</p>
  <p>
    <a href="#русский"><img src="https://img.shields.io/badge/Русский-Документация-247cc1?style=for-the-badge" alt="Читать по-русски"></a>
    <a href="#english"><img src="https://img.shields.io/badge/English-Documentation-247cc1?style=for-the-badge" alt="Read in English"></a>
    <a href="https://github.com/shintonami/AI_Relay/releases/latest"><img src="https://img.shields.io/github/v/release/shintonami/AI_Relay?style=for-the-badge&amp;label=Download&amp;color=1f6feb" alt="Download the latest release"></a>
  </p>
  <p>
    <a href="docs/install.md#русский"><img src="https://img.shields.io/badge/Linux-amd64%20%7C%20arm64-2563eb?style=flat-square&amp;logo=linux" alt="Linux amd64 and arm64"></a>
    <a href="docs/install.md#русский"><img src="https://img.shields.io/badge/macOS-Apple%20Silicon-2563eb?style=flat-square&amp;logo=apple" alt="macOS Apple Silicon"></a>
    <a href="docs/install.md#русский"><img src="https://img.shields.io/badge/Windows-x64-2563eb?style=flat-square" alt="Windows x64"></a>
    <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.25%2B-087ea4?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.25 or newer"></a>
    <img src="https://img.shields.io/badge/UI-RU%20%7C%20EN-465780?style=flat-square" alt="Russian and English interface">
    <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-247e70?style=flat-square" alt="MIT License"></a>
    <a href="https://github.com/shintonami/AI_Relay/actions/workflows/release.yml"><img src="https://github.com/shintonami/AI_Relay/actions/workflows/release.yml/badge.svg" alt="Build and release status"></a>
  </p>
</div>

![AI Relay overview in the Midnight Blue theme with example telemetry](docs/assets/overview.png)

<p align="center"><a href="#скриншоты--screenshots">Скриншоты · Screenshots</a></p>

## Русский

AI Relay связывает **Ollama** и **LM Studio** на твоих компьютерах. Пусть домашний ПК считает на своей видеокарте, а ты отправляешь запросы с ноутбука через AI Relay, OpenCode или другой клиент с поддержкой OpenAI API. Для работы на одном компьютере достаточно локального сервера моделей.

[Скачать](https://github.com/shintonami/AI_Relay/releases/latest) · [Установка и обновления](docs/install.md#русский) · [Fedora + Mac](docs/secure-connection.md#русский) · [Что нового](https://github.com/shintonami/AI_Relay/releases/latest)

### Скачать для своей системы

| Система | Какой файл выбрать | Первый запуск |
| --- | --- | --- |
| **Fedora, Ubuntu, Debian, Arch** | `ai-relay-linux-amd64-v*.tar.gz` для Intel/AMD или `ai-relay-linux-arm64-v*.tar.gz` для ARM. Для Arch используй `amd64`. | Поставь GTK 4, WebKitGTK и PyGObject для своего дистрибутива, распакуй архив и запусти `sh install.sh` от своего пользователя. |
| **macOS 13+** | `AI-Relay-macOS-arm64-v*.zip` для Apple Silicon. | Распакуй ZIP, перенеси **AI Relay.app** в **Программы** и открой. |
| **Windows 10 22H2 / 11** | `AI-Relay-Windows-amd64-v*-Setup.exe` для x64. | Запусти установщик и открой AI Relay из меню «Пуск». Нужен **Microsoft Edge WebView2 Runtime**. |

Команды для каждого дистрибутива, проверка SHA-256 и обновление существующей установки описаны в [гайде установки](docs/install.md#русский).

### От установки до первого запроса

1. **Запусти движок.** Запусти Ollama или локальный сервер LM Studio на ПК с моделями. В **Настройки → Сервисы и автозапуск** выбери этот движок.
2. **Проверь модель.** Открой **Обзор → Модели**, выбери модель и отправь короткий запрос. На **Обзоре** рядом видна нагрузка выбранного устройства.
3. **Подключи второй компьютер.** Войди в одну частную сеть Tailscale на обоих устройствах. На хосте открой **Быстрый старт → Устройства** и настрой Tailscale Serve и ключ устройства. На клиенте выбери **Подключение → Добавить устройство**, укажи имя, HTTPS-адрес Serve и файл ключа.
4. **Настрой OpenCode.** На компьютере, где открыт OpenCode, зайди в **Подключение**, выбери модель и нажми **Копировать конфигурацию OpenCode**. Добавь экспортированный провайдер в свой конфиг OpenCode, сохранив остальные настройки. Для удалённой модели используй полный ID, например `fedora::qwen3-coder:30b`.

[Подробный пример с домашней Fedora и Mac](docs/secure-connection.md#русский)

### Что можно делать

| Раздел | Возможности |
| --- | --- |
| **Обзор** | Устройства онлайн и офлайн, установленные модели, доступные метрики CPU, RAM, GPU и видеопамяти. |
| **Запросы** | Потоковые ответы, отмена генерации, история текущего сеанса и скорость в токенах в секунду. |
| **Подключение** | Локальный адрес API, добавление и переименование устройств, экспорт настроек OpenCode. |
| **Настройки** | Приоритеты запросов, основная и резервная модель для `relay-auto`, темы, масштаб, питание хоста и обновления. |

**Освободить видеопамять.** После задачи выбери ПК в **Обзоре** и нажми **Освободить видеопамять**. Relay выгрузит модели Ollama или LM Studio с API v1 из памяти выбранного устройства. Файлы останутся на диске. Если через Relay ещё идёт запрос, дождись его окончания. Следующий запрос может снова загрузить модель. Для выгрузки с другого компьютера обнови и клиент, и хост.

### Доступ и обновления

- Локальная панель и клиентский API слушают localhost. Для удалённых запросов Relay использует частный Tailscale Serve по HTTPS и ключ устройства. Храни `device.key` в секрете. Для этого сценария достаточно Serve внутри tailnet. [Настройка доступа](docs/secure-connection.md#русский)
- На Linux открой **Настройки → Основные → Обновления → Проверить обновления**. Если доступен поддерживаемый пакет, выбери **Установить обновление**. Relay проверит пакет и перезапустится. На Mac и Windows скачай новый пакет со страницы релиза. [Подробности](docs/install.md#обновления)

[↑ К выбору языка](#ai-relay)

## English

AI Relay connects **Ollama** and **LM Studio** across your computers. Let your home GPU run inference while you send requests from a laptop using AI Relay, OpenCode, or another OpenAI-compatible client. For single-computer use, start a local model server.

[Download](https://github.com/shintonami/AI_Relay/releases/latest) · [Install and update](docs/install.md#english) · [Fedora and Mac example](docs/secure-connection.md#english) · [What's new](https://github.com/shintonami/AI_Relay/releases/latest)

### Download for your system

| System | Release asset | First launch |
| --- | --- | --- |
| **Fedora, Ubuntu, Debian, Arch** | `ai-relay-linux-amd64-v*.tar.gz` for Intel/AMD or `ai-relay-linux-arm64-v*.tar.gz` for ARM. Use `amd64` on Arch. | Install GTK 4, WebKitGTK, and PyGObject for your distribution. Extract the archive and run `sh install.sh` as your desktop user. |
| **macOS 13+** | `AI-Relay-macOS-arm64-v*.zip` for Apple Silicon. | Extract the ZIP, move **AI Relay.app** to **Applications**, and open it. |
| **Windows 10 22H2 / 11** | `AI-Relay-Windows-amd64-v*-Setup.exe` for x64. | Run Setup and open AI Relay from Start. **Microsoft Edge WebView2 Runtime** is required. |

The [installation guide](docs/install.md#english) has distribution commands, checksum verification, and upgrade steps.

### From installation to your first request

1. **Start the engine.** Run Ollama or the LM Studio local server on the computer with the models. Select that engine in **Settings → Services and startup**.
2. **Try a model.** Open **Overview → Models**, select a model, and send a short prompt. Overview also shows resource usage for the selected device.
3. **Connect a second computer.** Sign both devices into the same private Tailscale network. On the host, use **Quick start → Devices** to set up Tailscale Serve and the device key. On the client, use **Connection → Add a device** with a name, Serve HTTPS address, and key file.
4. **Configure OpenCode.** On the computer running OpenCode, choose a model under **Connection** and click **Copy OpenCode configuration**. Merge the exported provider into your existing OpenCode configuration. Use the full remote model ID, for example `fedora::qwen3-coder:30b`.

[Walk through a Fedora host and Mac client](docs/secure-connection.md#english)

### What you can do

| Tab | Features |
| --- | --- |
| **Overview** | Online and offline devices, installed models, and available CPU, RAM, GPU, and VRAM metrics. |
| **Requests** | Streaming replies, cancellation, session history, and tokens per second. |
| **Connection** | Local API address, device setup and renaming, and OpenCode configuration export. |
| **Settings** | Request priorities, primary and fallback models for `relay-auto`, themes, scaling, host power, and updates. |

**Free GPU memory.** After a task, select a computer in **Overview** and click **Free GPU memory**. Relay unloads that device's Ollama or LM Studio API v1 models while keeping their files on disk. Wait for any active Relay request on the device to finish. A later request can load a model again. Update both the client and host to use this action remotely.

### Access and updates

- The local dashboard and client API listen on localhost. Remote requests use private Tailscale Serve over HTTPS and a device key. Keep `device.key` private. [Connection guide](docs/secure-connection.md#english)
- On Linux, open **Settings → General → Updates → Check for updates**. Choose **Install update** if a supported package is available. Relay verifies the package and restarts. On macOS and Windows, download the new package from Releases. [Update guide](docs/install.md#english)

[↑ Back to language selection](#ai-relay)

## Скриншоты / Screenshots

Интерфейс AI Relay с демонстрационными данными. · AI Relay with demo data.

| Запросы / Requests | Подключение / Connection |
| --- | --- |
| [![Requests with a streamed model response](docs/assets/requests.png)](docs/assets/requests.png) | [![Device connections and local API settings](docs/assets/connection.png)](docs/assets/connection.png) |

| Настройки и светлая тема / Settings and light theme | Выгрузка моделей / Model unloading |
| --- | --- |
| [![Settings in the Light theme](docs/assets/settings.png)](docs/assets/settings.png) | [![Confirmation dialog for unloading models](docs/assets/unload.png)](docs/assets/unload.png) |

[↑ К выбору языка / Back to language selection](#ai-relay)

## Build from source / Сборка из исходников

Go 1.25+. macOS builds use Xcode Command Line Tools. Windows builds use the .NET 10 SDK and Inno Setup 6.

```sh
go test -race ./...
sh desktop/linux/build.sh amd64
sh desktop/linux/build.sh arm64
sh desktop/macos/build.sh
```

```powershell
./desktop/windows/build.ps1
```

[MIT License](LICENSE) · [Release history](https://github.com/shintonami/AI_Relay/releases) · [Project roadmap](PROJECT.md) · [Report an issue](https://github.com/shintonami/AI_Relay/issues/new)
