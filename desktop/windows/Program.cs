using System.Diagnostics;
using Microsoft.Web.WebView2.Core;
using Microsoft.Web.WebView2.WinForms;

internal static class Program
{
    [STAThread]
    private static void Main(string[] args)
    {
        ApplicationConfiguration.Initialize();
        using var instance = new Mutex(true, @"Local\AI-Relay-Desktop", out var first);
        if (!first)
        {
            MessageBox.Show("AI Relay is already running.", "AI Relay");
            return;
        }

        Application.Run(new RelayWindow(args));
    }
}

internal sealed class RelayWindow : Form
{
    private static readonly Uri Origin = new("http://127.0.0.1:8080/");
    private static readonly HashSet<string> Links = new(StringComparer.Ordinal)
    {
        "https://ollama.com/download",
        "https://opencode.ai/download",
        "https://lmstudio.ai/download",
        "https://ollama.com/library",
        "https://huggingface.co/models?library=gguf",
        "https://lmstudio.ai/docs/app/basics/download-model",
        "https://lmstudio.ai/docs/developer/core/headless_llmster",
        "https://tailscale.com/download",
        "https://github.com/shintonami/AI_Relay/releases/latest"
    };

    private readonly CancellationTokenSource stopping = new();
    private readonly string[] arguments;
    private Process? relay;

    public RelayWindow(string[] arguments)
    {
        this.arguments = arguments;
        Text = "AI Relay";
        Size = new Size(1080, 770);
        MinimumSize = new Size(390, 350);
        StartPosition = FormStartPosition.CenterScreen;
        Icon = System.Drawing.Icon.ExtractAssociatedIcon(Application.ExecutablePath);
        Controls.Add(new Label { Text = "Starting AI Relay…", Dock = DockStyle.Fill, TextAlign = ContentAlignment.MiddleCenter });
        Shown += async (_, _) => await StartAsync();
    }

    private async Task StartAsync()
    {
        try
        {
            var start = new ProcessStartInfo(Path.Combine(AppContext.BaseDirectory, "relay.exe"))
            {
                UseShellExecute = false,
                CreateNoWindow = true,
                RedirectStandardError = true
            };
            start.ArgumentList.Add("-desktop");
            start.ArgumentList.Add("-listen");
            start.ArgumentList.Add(Origin.Authority);
            for (int i = 0; i + 1 < arguments.Length; i += 2)
            {
                if (arguments[i] is not ("-secure-node" or "-peer-key-dir"))
                    throw new InvalidOperationException("Unsupported AI Relay launch option.");
                start.ArgumentList.Add(arguments[i]);
                start.ArgumentList.Add(arguments[i + 1]);
            }

            relay = Process.Start(start) ?? throw new InvalidOperationException("Could not start relay.exe.");
            using var timeout = CancellationTokenSource.CreateLinkedTokenSource(stopping.Token);
            timeout.CancelAfter(TimeSpan.FromSeconds(15));
            string? line = null;
            while ((line = await relay.StandardError.ReadLineAsync(timeout.Token)) != null)
            {
                if (line.EndsWith("AI Relay listening on " + Origin.GetLeftPart(UriPartial.Authority), StringComparison.Ordinal))
                    break;
            }
            if (line is null)
                throw new InvalidOperationException("The Relay service exited. Check its device configuration and local port 8080.");

            _ = relay.StandardError.BaseStream.CopyToAsync(Stream.Null, stopping.Token);
            var profile = Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData), "AI Relay", "WebView2");
            var environment = await CoreWebView2Environment.CreateAsync(userDataFolder: profile);
            if (stopping.IsCancellationRequested)
                return;
            var web = new WebView2 { Dock = DockStyle.Fill };
            var status = Controls[0];
            Controls.Add(web);
            await web.EnsureCoreWebView2Async(environment);
            if (stopping.IsCancellationRequested)
            {
                web.Dispose();
                return;
            }
            web.CoreWebView2.Settings.AreDevToolsEnabled = false;
            web.CoreWebView2.Settings.IsWebMessageEnabled = false;
            web.CoreWebView2.NavigationStarting += (_, e) =>
            {
                if (Uri.TryCreate(e.Uri, UriKind.Absolute, out var uri) && Origin.IsBaseOf(uri))
                    return;
                e.Cancel = true;
                if (e.IsUserInitiated)
                    OpenExternal(e.Uri);
            };
            web.CoreWebView2.NewWindowRequested += (_, e) =>
            {
                e.Handled = true;
                if (e.IsUserInitiated)
                    OpenExternal(e.Uri);
            };
            status.Dispose();
            web.Source = Origin;
        }
        catch (OperationCanceledException) when (stopping.IsCancellationRequested)
        {
        }
        catch (Exception error)
        {
            if (stopping.IsCancellationRequested)
                return;
            MessageBox.Show(error.Message + "\n\nAI Relay on Windows requires the Microsoft Edge WebView2 Runtime.",
                "AI Relay", MessageBoxButtons.OK, MessageBoxIcon.Error);
            Close();
        }
    }

    private static void OpenExternal(string address)
    {
        if (Links.Contains(address) || System.Text.RegularExpressions.Regex.IsMatch(address,
            @"\Ahttps://github[.]com/shintonami/AI_Relay/releases/(tag/v[0-9.]+|download/v[0-9.]+/[A-Za-z0-9.-]+)\z"))
            Process.Start(new ProcessStartInfo(address) { UseShellExecute = true });
    }

    protected override void OnFormClosed(FormClosedEventArgs e)
    {
        stopping.Cancel();
        if (relay is { HasExited: false })
        {
            try { relay.Kill(); relay.WaitForExit(3000); }
            catch (InvalidOperationException) { }
        }
        relay?.Dispose();
        base.OnFormClosed(e);
    }
}
