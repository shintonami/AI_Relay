#!/usr/bin/python3

import http.client
import re
import subprocess
import threading
import time
from pathlib import Path

import gi

gi.require_version("Gdk", "4.0")
gi.require_version("Gtk", "4.0")
gi.require_version("WebKit", "6.0")
from gi.repository import Gdk, Gio, GLib, Gtk, WebKit

from relay_update import ARCH, VERSION, install_update

ORIGIN = "http://127.0.0.1:8080"
SERVICE = "ai-relay.service"
APP_ID = "dev.ai_relay"
ICON_NAME = "dev.ai_relay.desktop"

WINDOW_STYLE = """
window.relay-window {
    background-color: #080d17;
    color: #edf5ff;
}
window.relay-window headerbar {
    background: #0c1422;
    color: #edf5ff;
    border-bottom: 1px solid #25344d;
    box-shadow: none;
}
window.relay-window headerbar windowcontrols button {
    color: #edf5ff;
}
window.relay-window.graphite headerbar {
    background: #15161a;
    border-bottom-color: #363943;
}
window.relay-window.light {
    background-color: #f1f5fb;
    color: #13243b;
}
window.relay-window.light headerbar {
    background: #f8faff;
    color: #13243b;
    border-bottom-color: #d3deed;
}
window.relay-window.light headerbar windowcontrols button {
    color: #13243b;
}
"""

EXTERNAL_LINKS = {
    "https://ollama.com/download",
    "https://tailscale.com/download",
    "https://opencode.ai/download",
    "https://lmstudio.ai/download",
    "https://ollama.com/library",
    "https://huggingface.co/models?library=gguf",
    "https://lmstudio.ai/docs/app/basics/download-model",
    "https://lmstudio.ai/docs/developer/core/headless_llmster",
    "https://extensions.gnome.org/extension/1414/unblank/",
}


class RelayDesktop(Gtk.Application):
    update_running = False
    restart_requested = False

    def do_startup(self):
        Gtk.Application.do_startup(self)
        style = Gtk.CssProvider()
        if hasattr(style, "load_from_string"):
            style.load_from_string(WINDOW_STYLE)
        else:
            style.load_from_data(WINDOW_STYLE.encode("utf-8"))
        Gtk.StyleContext.add_provider_for_display(
            Gdk.Display.get_default(), style, Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION,
        )

    def do_activate(self):
        window = self.get_active_window()
        if window:
            window.present()
            return

        window = Gtk.ApplicationWindow(application=self, title="AI Relay")
        window.add_css_class("relay-window")
        window.set_icon_name(ICON_NAME)
        window.set_titlebar(Gtk.HeaderBar())
        window.set_default_size(1000, 700)
        self.web = WebKit.WebView()
        content = self.web.get_user_content_manager()
        content.connect("script-message-received::relayWindowTheme", self.set_window_theme)
        content.register_script_message_handler("relayWindowTheme", None)
        if ARCH and Path(__file__).parent == Path.home() / ".local/lib/ai-relay":
            content.connect("script-message-received::relayInstallUpdate", self.request_update)
            content.register_script_message_handler("relayInstallUpdate", None)
        self.web.connect("decide-policy", self.decide_policy)
        self.status = Gtk.Label(label="Starting AI Relay…", wrap=True)
        self.status.set_margin_start(24)
        self.status.set_margin_end(24)
        window.set_child(self.status)
        window.present()
        threading.Thread(target=self.start_relay, daemon=True).start()

    def set_window_theme(self, _content, value):
        window = self.web.get_root()
        if not window or not (self.web.get_uri() or "").startswith(ORIGIN + "/") or not value.is_string():
            return
        theme = value.to_string()
        if theme in ("dark", "graphite", "light"):
            for name in ("graphite", "light"):
                if theme == name:
                    window.add_css_class(name)
                else:
                    window.remove_css_class(name)

    def request_update(self, _content, value):
        window = self.web.get_root()
        if (self.update_running or not window or self.web.get_uri() != ORIGIN + "/"
                or not value.is_string()):
            return
        language, _, version = value.to_string().partition(" ")
        if language not in ("en", "ru") or not VERSION.fullmatch(version):
            return
        self.update_running = True
        russian = language == "ru"
        message = f"Установить AI Relay {version}?" if russian else f"Install AI Relay {version}?"
        detail = ("Relay перезапустится. Текущие запросы к моделям прервутся."
                  if russian else "Relay will restart and interrupt active model requests.")
        dialog = Gtk.AlertDialog(message=message, detail=detail, modal=True)
        dialog.set_buttons(["Отмена", "Установить"] if russian else ["Cancel", "Install"])
        dialog.set_cancel_button(0)
        dialog.set_default_button(0)

        def confirmed(source, result, _data):
            try:
                accepted = source.choose_finish(result) == 1
            except GLib.Error:
                accepted = False
            if not accepted:
                self.update_running = False
                return
            self.hold()
            self.update_progress("downloading")
            threading.Thread(target=self.run_update, args=(version,), daemon=True).start()

        dialog.choose(window, None, confirmed, None)

    def update_progress(self, phase):
        if self.web.get_root() and self.web.get_uri() == ORIGIN + "/":
            script = f"window.relayUpdateProgress?.('{phase}')"
            self.web.evaluate_javascript(script, -1, None, None, None, None, None)

    def run_update(self, version):
        try:
            install_update(Path(__file__).parent, version, lambda: GLib.idle_add(self.update_progress, "installing"))
        except Exception as error:
            print(f"AI Relay update failed: {error}", flush=True)
            GLib.idle_add(self.finish_update, False)
        else:
            GLib.idle_add(self.finish_update, True)

    def finish_update(self, success):
        self.update_running = False
        if success:
            self.restart_requested = True
            self.quit()
        else:
            self.update_progress("failed")
        self.release()

    def start_relay(self):
        try:
            subprocess.run(
                ["systemctl", "--user", "start", SERVICE],
                check=True, capture_output=True, text=True, timeout=15,
            )
            for _ in range(35):
                connection = http.client.HTTPConnection("127.0.0.1", 8080, timeout=0.25)
                try:
                    connection.request("GET", "/healthz")
                    response = connection.getresponse()
                    healthy = response.status == 200 and response.read(128).strip() == b'{"status":"ok"}'
                except (OSError, http.client.HTTPException):
                    healthy = False
                finally:
                    connection.close()
                if healthy:
                    subprocess.run(
                        ["systemctl", "--user", "is-active", "--quiet", SERVICE],
                        check=True, capture_output=True, timeout=5,
                    )
                    GLib.idle_add(self.show_dashboard)
                    return
                time.sleep(0.2)
        except (OSError, subprocess.SubprocessError):
            pass
        GLib.idle_add(
            self.status.set_text,
            "AI Relay could not start. If an earlier Relay is running in a terminal, stop it and reopen the app.\n\n"
            "Logs: journalctl --user -u ai-relay.service -n 30 --no-pager",
        )

    def show_dashboard(self):
        window = self.get_active_window()
        if window:
            window.set_child(self.web)
            self.web.load_uri(ORIGIN + "/")

    @staticmethod
    def decide_policy(_web, decision, kind):
        if kind in (WebKit.PolicyDecisionType.NEW_WINDOW_ACTION, WebKit.PolicyDecisionType.NAVIGATION_ACTION):
            navigation = decision.get_navigation_action()
            uri = navigation.get_request().get_uri()
            if (navigation.get_navigation_type() == WebKit.NavigationType.LINK_CLICKED
                    and (uri in EXTERNAL_LINKS or re.fullmatch(
                        r"https://github\.com/shintonami/AI_Relay/releases/(?:tag/v[0-9.]+|download/v[0-9.]+/[A-Za-z0-9.-]+)",
                        uri or "",
                    ))):
                decision.ignore()
                Gio.AppInfo.launch_default_for_uri_async(uri, None, None, None)
                return True
            if kind == WebKit.PolicyDecisionType.NEW_WINDOW_ACTION or not uri.startswith(ORIGIN + "/"):
                decision.ignore()
                return True
        return False


if __name__ == "__main__":
    GLib.set_prgname(APP_ID)
    GLib.set_application_name("AI Relay")
    desktop = RelayDesktop(application_id=APP_ID)
    desktop.run()
    if desktop.restart_requested:
        subprocess.Popen(("/usr/bin/python3", str(Path(__file__).resolve())), start_new_session=True)
