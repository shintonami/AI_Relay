"""Install a confirmed Linux update from the official AI Relay release."""

import fcntl
import hashlib
import http.client
import json
import os
import platform
import re
import shutil
import subprocess
import tarfile
import tempfile
import time
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path

API = "https://api.github.com/repos/shintonami/AI_Relay/releases/latest"
DOWNLOADS = "https://github.com/shintonami/AI_Relay/releases/download"
VERSION = re.compile(r"v(0|[1-9][0-9]{0,9})\.(0|[1-9][0-9]{0,9})\.(0|[1-9][0-9]{0,9})")
ARCH = {"x86_64": "amd64", "aarch64": "arm64"}.get(platform.machine())
MAX_ARCHIVE = 64 * 1024 * 1024
INSTALL_FILES = (
    "relay", "desktop.py", "start-relay", "relay_update.py", "ai-relay.service",
    "ai-relay.desktop", "dev.ai_relay.desktop.svg",
)
DOWNLOAD_HOSTS = {"release-assets.githubusercontent.com", "objects.githubusercontent.com"}


class ReleaseRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, message, headers, new_url):
        target = urllib.parse.urlsplit(new_url)
        if (req.full_url.startswith(DOWNLOADS + "/")
                and target.scheme == "https" and target.netloc in DOWNLOAD_HOSTS):
            return super().redirect_request(req, fp, code, message, headers, new_url)
        raise urllib.error.HTTPError(req.full_url, code, "Unexpected release redirect", headers, fp)


def version_parts(tag):
    match = VERSION.fullmatch(tag)
    if not match:
        raise ValueError("Invalid release version")
    return tuple(map(int, match.groups()))


def installed_version():
    connection = http.client.HTTPConnection("127.0.0.1", 8080, timeout=1)
    try:
        connection.request("GET", "/api/version", headers={"X-Relay-Control": "1"})
        response = connection.getresponse()
        if response.status != 200:
            raise RuntimeError("The local Relay service did not report its version")
        return json.loads(response.read(4096))["version"]
    finally:
        connection.close()


def release_package(tag, archive):
    name = f"ai-relay-linux-{ARCH}-{tag}.tar.gz"
    opener = urllib.request.build_opener(ReleaseRedirect())
    request = urllib.request.Request(API, headers={"Accept": "application/vnd.github+json", "User-Agent": "AI-Relay"})
    with opener.open(request, timeout=12) as result:
        release = json.loads(result.read(1024 * 1024))
    if release["tag_name"] != tag or release["draft"] or release["prerelease"]:
        raise ValueError("The latest stable release changed")
    asset = next((item for item in release["assets"] if item["name"] == name), None)
    if not asset or not re.fullmatch(r"sha256:[0-9a-f]{64}", asset.get("digest") or ""):
        raise ValueError("No verified package for this system")
    size = asset["size"]
    if not isinstance(size, int) or not 0 < size <= MAX_ARCHIVE:
        raise ValueError("Invalid update package size")
    digest = hashlib.sha256()
    count = 0
    deadline = time.monotonic() + 120
    with opener.open(f"{DOWNLOADS}/{tag}/{name}", timeout=15) as result, archive.open("wb") as output:
        while chunk := result.read(128 * 1024):
            count += len(chunk)
            if count > size or time.monotonic() > deadline:
                raise ValueError("Update download exceeded its limits")
            digest.update(chunk)
            output.write(chunk)
    if count != size or asset["digest"] != "sha256:" + digest.hexdigest():
        raise ValueError("Update integrity check failed")


def unpack_installer(archive, staging):
    allowed = set(INSTALL_FILES) | {"install.sh"}
    prefix = f"ai-relay-linux-{ARCH}"
    written = set()
    total = 0
    with tarfile.open(archive, "r|gz") as contents:
        for member in contents:
            if member.isdir() and member.name == prefix:
                continue
            folder, _, name = member.name.partition("/")
            if folder != prefix or not member.isfile() or not name or "/" in name or name in written:
                raise ValueError("Unexpected archive entry")
            total += member.size
            if total > MAX_ARCHIVE:
                raise ValueError("Unpacked update is too large")
            # Only copy the fixed installer paths and leave the rest in the archive.
            written.add(name)
            if name in allowed:
                with contents.extractfile(member) as source, (staging / name).open("xb") as output:
                    shutil.copyfileobj(source, output)
                (staging / name).chmod(0o700 if name == "relay" else 0o600)
    if not allowed <= written:
        raise ValueError("Update package is incomplete")


def install_targets(app):
    data = Path(os.environ.get("XDG_DATA_HOME") or Path.home() / ".local/share")
    config = Path(os.environ.get("XDG_CONFIG_HOME") or Path.home() / ".config")
    return (
        *(app / name for name in ("relay", "desktop.py", "start-relay", "relay_update.py")),
        config / "systemd/user/ai-relay.service",
        data / "applications/dev.ai_relay.desktop",
        data / "icons/hicolor/scalable/apps/dev.ai_relay.desktop.svg",
    )


def restore_installation(backups):
    failures = []
    for target, backup in backups:
        try:
            if backup is None:
                target.unlink(missing_ok=True)
                continue
            with tempfile.NamedTemporaryFile(dir=target.parent, prefix=".relay-restore-", delete=False) as temp:
                replacement = Path(temp.name)
            try:
                shutil.copy2(backup, replacement)
                replacement.replace(target)
            finally:
                replacement.unlink(missing_ok=True)
        except OSError as error:
            failures.append(error)
    for command in (("daemon-reload",), ("restart", "ai-relay.service")):
        try:
            subprocess.run(("/usr/bin/systemctl", "--user", *command), check=True, timeout=20)
        except (OSError, subprocess.SubprocessError) as error:
            failures.append(error)
    if failures:
        raise RuntimeError("The previous installation could not be fully restored") from failures[0]


def wait_for_version(version):
    for _ in range(25):
        try:
            if installed_version() == version:
                return
        except (OSError, ValueError, RuntimeError, http.client.HTTPException):
            pass
        time.sleep(0.2)
    raise RuntimeError("The updated Relay service did not respond")


def install_update(app, tag, installing):
    expected_app = Path.home() / ".local/lib/ai-relay"
    if not ARCH or app != expected_app:
        raise RuntimeError("In-app updates require the installed Linux application")
    with (app / ".update.lock").open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        apply_release(app, tag, installing)


def apply_release(app, tag, installing):
    current = installed_version()
    if version_parts(tag) <= version_parts("v" + current):
        raise ValueError("Only newer releases can be installed")
    with tempfile.TemporaryDirectory(prefix="ai-relay-update-") as temp:
        staging = Path(temp)
        archive = staging / "package.tar.gz"
        release_package(tag, archive)
        unpack_installer(archive, staging)
        build_version = subprocess.check_output((staging / "relay", "--version"), text=True, timeout=10).strip()
        if build_version != "AI Relay " + tag.removeprefix("v"):
            raise ValueError("Update binary has an unexpected version")
        if installed_version() != current:
            raise RuntimeError("The running Relay version changed during download")
        backups = []
        for index, target in enumerate(install_targets(app)):
            backup = staging / f"previous-{index}" if target.exists() else None
            if backup is not None:
                shutil.copy2(target, backup)
            backups.append((target, backup))
        installing()
        try:
            subprocess.run(("/usr/bin/sh", staging / "install.sh"), stdin=subprocess.DEVNULL, check=True, timeout=75)
            wait_for_version(tag[1:])
        except (OSError, subprocess.SubprocessError, RuntimeError):
            restore_installation(backups)
            wait_for_version(current)
            raise
