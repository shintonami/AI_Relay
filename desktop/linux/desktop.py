#!/usr/bin/python3

import http.client
import re
import subprocess
import threading
import time

import gi

gi.require_version("Gtk", "4.0")
gi.require_version("WebKit", "6.0")
from gi.repository import Gio, GLib, Gtk, WebKit

ORIGIN = "http://127.0.0.1:8080"
SERVICE = "ai-relay.service"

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
    def do_activate(self):
        window = self.get_active_window()
        if window:
            window.present()
            return

        window = Gtk.ApplicationWindow(application=self, title="AI Relay")
        window.set_default_size(1000, 700)
        self.web = WebKit.WebView()
        self.web.connect("decide-policy", self.decide_policy)
        self.status = Gtk.Label(label="Starting AI Relay…", wrap=True)
        self.status.set_margin_start(24)
        self.status.set_margin_end(24)
        window.set_child(self.status)
        window.present()
        threading.Thread(target=self.start_relay, daemon=True).start()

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
    RelayDesktop(application_id="dev.ai_relay.desktop").run()
