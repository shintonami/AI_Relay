#import <AppKit/AppKit.h>
#import <WebKit/WebKit.h>
#import <ServiceManagement/ServiceManagement.h>

@interface RelayDesktop : NSObject <NSApplicationDelegate, WKNavigationDelegate, WKScriptMessageHandler, WKScriptMessageHandlerWithReply>
@property NSWindow *window;
@property WKWebView *webView;
@property NSTask *relay;
@property NSPipe *output;
@property NSMutableData *logBuffer;
@property NSURL *endpoint;
@property BOOL closing;
@property NSArray<NSString *> *peerArguments;
@end

@implementation RelayDesktop

- (void)fail:(NSString *)message {
    NSAlert *alert = [NSAlert new];
    alert.messageText = @"AI Relay could not start";
    alert.informativeText = message;
    [alert runModal];
    [NSApp terminate:nil];
}

- (void)readLog:(NSData *)data {
    if (self.endpoint) return;
    [self.logBuffer appendData:data];
    const unsigned char newline = '\n';
    NSData *delimiter = [NSData dataWithBytes:&newline length:1];
    while (self.logBuffer.length) {
        NSRange lineEnd = [self.logBuffer rangeOfData:delimiter options:0 range:NSMakeRange(0, self.logBuffer.length)];
        if (lineEnd.location == NSNotFound) return;
        NSString *line = [[NSString alloc] initWithData:[self.logBuffer subdataWithRange:NSMakeRange(0, lineEnd.location)] encoding:NSUTF8StringEncoding];
        [self.logBuffer replaceBytesInRange:NSMakeRange(0, NSMaxRange(lineEnd)) withBytes:NULL length:0];
        NSRange marker = [line rangeOfString:@"AI Relay listening on "];
        if (!line || marker.location == NSNotFound) continue;
        NSURL *url = [NSURL URLWithString:[line substringFromIndex:NSMaxRange(marker)]];
        if ([url.scheme isEqualToString:@"http"] && [url.host isEqualToString:@"127.0.0.1"] && url.port) {
            self.endpoint = url;
            [NSUserDefaults.standardUserDefaults setObject:self.peerArguments forKey:@"RelayPeerArguments"];
            [self.webView loadRequest:[NSURLRequest requestWithURL:url]];
            [self startCompanions];
            return;
        }
    }
}

- (void)zoom:(NSMenuItem *)item {
    double scale = item.tag == 0 ? 1.0 : self.webView.pageZoom + item.tag * 0.1;
    scale = fmax(0.7, fmin(1.5, scale));
    self.webView.pageZoom = scale;
    [NSUserDefaults.standardUserDefaults setDouble:scale forKey:@"RelayZoom"];
}

- (void)installMenus {
    NSMenu *bar = [NSMenu new];
    NSMenuItem *app = [NSMenuItem new];
    [bar addItem:app];
    app.submenu = [[NSMenu alloc] initWithTitle:@"AI Relay"];
    [app.submenu addItemWithTitle:@"Quit AI Relay" action:@selector(terminate:) keyEquivalent:@"q"];
    NSMenuItem *view = [NSMenuItem new];
    [bar addItem:view];
    view.submenu = [[NSMenu alloc] initWithTitle:@"View"];
    NSArray *titles = @[@"Zoom In", @"Zoom Out", @"Actual Size"];
    NSArray *keys = @[@"=", @"-", @"0"];
    NSInteger tags[] = {1, -1, 0};
    for (NSUInteger i = 0; i < titles.count; i++) {
        NSMenuItem *item = [view.submenu addItemWithTitle:titles[i] action:@selector(zoom:) keyEquivalent:keys[i]];
        item.target = self;
        item.tag = tags[i];
    }
    NSApp.mainMenu = bar;
}

- (void)applyTheme:(NSString *)theme {
    if ([theme isEqualToString:@"system"]) {
        self.window.appearance = nil;
        return;
    }
    self.window.appearance = [NSAppearance appearanceNamed:
        [theme isEqualToString:@"light"] ? NSAppearanceNameAqua : NSAppearanceNameDarkAqua];
}

- (NSString *)loginState {
    if (@available(macOS 13.0, *)) {
        switch (SMAppService.mainAppService.status) {
            case SMAppServiceStatusEnabled: return @"enabled";
            case SMAppServiceStatusRequiresApproval: return @"approval";
            case SMAppServiceStatusNotRegistered: return @"disabled";
            case SMAppServiceStatusNotFound: return @"unavailable";
        }
    }
    return @"unavailable";
}

- (void)openCompanion:(NSString *)bundleIdentifier {
    NSWorkspace *workspace = NSWorkspace.sharedWorkspace;
    NSURL *url = [workspace URLForApplicationWithBundleIdentifier:bundleIdentifier];
    if (url) {
        NSWorkspaceOpenConfiguration *config = NSWorkspaceOpenConfiguration.configuration;
        config.activates = NO;
        [workspace openApplicationAtURL:url configuration:config completionHandler:nil];
    }
}

- (void)startCompanions {
    if (![NSUserDefaults.standardUserDefaults boolForKey:@"RelayStartCompanions"]) return;
    if ([NSUserDefaults.standardUserDefaults arrayForKey:@"RelayPeerArguments"].count) {
        if ([NSWorkspace.sharedWorkspace URLForApplicationWithBundleIdentifier:@"io.tailscale.ipn.macsys"]) {
            [self openCompanion:@"io.tailscale.ipn.macsys"];
        } else {
            [self openCompanion:@"io.tailscale.ipn.macos"];
        }
    }
    NSURL *setup = [NSURL URLWithString:@"/api/setup" relativeToURL:self.endpoint].absoluteURL;
    NSMutableURLRequest *request = [NSMutableURLRequest requestWithURL:setup];
    request.timeoutInterval = 5;
    [request setValue:@"1" forHTTPHeaderField:@"X-Relay-Control"];
    [[[NSURLSession sharedSession] dataTaskWithRequest:request completionHandler:^(NSData *data, NSURLResponse *response, NSError *error) {
        if (error || !data || ((NSHTTPURLResponse *)response).statusCode != 200) return;
        NSDictionary *settings = [NSJSONSerialization JSONObjectWithData:data options:0 error:NULL];
        if (![settings isKindOfClass:NSDictionary.class]) return;
        dispatch_async(dispatch_get_main_queue(), ^{
            if (self.closing) return;
            [self openCompanion:[settings[@"engine"] isEqual:@"lmstudio"] ? @"ai.elementlabs.lmstudio" : @"com.electron.ollama"];
        });
    }] resume];
}

- (void)applicationDidFinishLaunching:(NSNotification *)notification {
    self.window = [[NSWindow alloc] initWithContentRect:NSMakeRect(0, 0, 1060, 760)
                                             styleMask:NSWindowStyleMaskTitled | NSWindowStyleMaskClosable | NSWindowStyleMaskMiniaturizable | NSWindowStyleMaskResizable
                                               backing:NSBackingStoreBuffered defer:NO];
    self.window.title = @"AI Relay";
    self.window.contentMinSize = NSMakeSize(360, 330);
    NSString *savedTheme = [NSUserDefaults.standardUserDefaults stringForKey:@"RelayTheme"];
    NSString *theme = [@[@"dark", @"graphite", @"light", @"system"] containsObject:savedTheme ?: @""] ? savedTheme : @"dark";
    [self applyTheme:theme];
    [self.window setFrameAutosaveName:@"RelayMainWindow"];
    self.window.releasedWhenClosed = NO;
    WKWebViewConfiguration *config = [WKWebViewConfiguration new];
    NSString *saved = [NSUserDefaults.standardUserDefaults stringForKey:@"RelayLanguage"];
    NSString *language = [saved isEqualToString:@"ru"] ? @"'ru'" : [saved isEqualToString:@"en"] ? @"'en'" : @"null";
    NSString *source = [NSString stringWithFormat:@"window.relaySavedLanguage = %@; window.relaySavedTheme = '%@';", language, theme];
    WKUserScript *script = [[WKUserScript alloc] initWithSource:source injectionTime:WKUserScriptInjectionTimeAtDocumentStart forMainFrameOnly:YES];
    [config.userContentController addUserScript:script];
    [config.userContentController addScriptMessageHandler:self name:@"relayLanguage"];
    [config.userContentController addScriptMessageHandler:self name:@"relayTheme"];
    [config.userContentController addScriptMessageHandlerWithReply:self contentWorld:WKContentWorld.pageWorld name:@"relayStartup"];
    self.webView = [[WKWebView alloc] initWithFrame:NSZeroRect configuration:config];
    self.webView.navigationDelegate = self;
    double zoom = [NSUserDefaults.standardUserDefaults doubleForKey:@"RelayZoom"];
    self.webView.pageZoom = zoom >= 0.7 && zoom <= 1.5 ? zoom : 1;
    [self installMenus];
    self.window.contentView = self.webView;
    if (![self.window setFrameUsingName:@"RelayMainWindow"]) [self.window center];
    [self.window makeKeyAndOrderFront:nil];
    [NSApp activateIgnoringOtherApps:YES];

    NSURL *executable = [NSBundle.mainBundle URLForAuxiliaryExecutable:@"relay"];
    if (!executable) {
        [self fail:@"The Relay executable is missing from this application."];
        return;
    }
    self.logBuffer = [NSMutableData new];
    self.output = [NSPipe pipe];
    self.relay = [NSTask new];
    self.relay.executableURL = executable;
    NSMutableArray<NSString *> *arguments = [NSMutableArray arrayWithArray:@[@"-desktop", @"-listen", @"127.0.0.1:8787"]];
    NSMutableArray<NSString *> *peerArguments = [NSMutableArray new];
    NSArray<NSString *> *launchArgs = NSProcessInfo.processInfo.arguments;
    for (NSUInteger i = 1; i < launchArgs.count; i++) {
        NSString *argument = launchArgs[i];
        if (([argument isEqualToString:@"-secure-node"] ||
             [argument isEqualToString:@"-peer-key-dir"] || [argument isEqualToString:@"-engine"] ||
             [argument isEqualToString:@"-engine-url"] || [argument isEqualToString:@"-listen"]) && i + 1 < launchArgs.count) {
            NSString *value = launchArgs[++i];
            if ([argument isEqualToString:@"-secure-node"] || [argument isEqualToString:@"-peer-key-dir"]) {
                [peerArguments addObjectsFromArray:@[argument, value]];
                continue;
            }
            if (![argument isEqualToString:@"-listen"] || [value hasPrefix:@"127.0.0.1:"]) {
                [arguments addObjectsFromArray:@[argument, value]];
            }
        } else if ([argument hasPrefix:@"-secure-node="] ||
                   [argument hasPrefix:@"-peer-key-dir="] || [argument hasPrefix:@"-engine="] ||
                   [argument hasPrefix:@"-engine-url="] || [argument hasPrefix:@"-listen=127.0.0.1:"]) {
            if ([argument hasPrefix:@"-secure-node="] || [argument hasPrefix:@"-peer-key-dir="]) {
                [peerArguments addObject:argument];
            } else {
                [arguments addObject:argument];
            }
        }
    }
    if (!peerArguments.count) {
        [peerArguments addObjectsFromArray:[NSUserDefaults.standardUserDefaults arrayForKey:@"RelayPeerArguments"] ?: @[]];
    }
    self.peerArguments = peerArguments.copy;
    [arguments addObjectsFromArray:peerArguments];
    self.relay.arguments = arguments;
    self.relay.standardError = self.output;
    __weak RelayDesktop *desktop = self;
    self.output.fileHandleForReading.readabilityHandler = ^(NSFileHandle *handle) {
        NSData *data = handle.availableData;
        if (!data.length) { handle.readabilityHandler = nil; return; }
        dispatch_async(dispatch_get_main_queue(), ^{ [desktop readLog:data]; });
    };
    self.relay.terminationHandler = ^(NSTask *task) {
        dispatch_async(dispatch_get_main_queue(), ^{
            if (desktop && !desktop.closing) [desktop fail:@"The Relay server exited. Reopen AI Relay to start it again."];
        });
    };
    NSError *error = nil;
    if (![self.relay launchAndReturnError:&error]) [self fail:error.localizedDescription];
}

- (void)webView:(WKWebView *)webView decidePolicyForNavigationAction:(WKNavigationAction *)action
decisionHandler:(void (^)(WKNavigationActionPolicy))handler {
    NSURL *url = action.request.URL;
    BOOL sameServer = self.endpoint && [url.scheme isEqualToString:@"http"] &&
        [url.host isEqualToString:self.endpoint.host] && [url.port isEqual:self.endpoint.port];
    BOOL releaseLink = url && [url.absoluteString rangeOfString:
        @"^https://github[.]com/shintonami/AI_Relay/releases/(tag/v[0-9.]+|download/v[0-9.]+/[A-Za-z0-9.-]+)$"
        options:NSRegularExpressionSearch].location != NSNotFound;
    if (self.endpoint && action.navigationType == WKNavigationTypeLinkActivated && (releaseLink ||
        [@[@"https://ollama.com/download", @"https://opencode.ai/download", @"https://lmstudio.ai/download",
           @"https://ollama.com/library", @"https://huggingface.co/models?library=gguf",
           @"https://lmstudio.ai/docs/app/basics/download-model", @"https://lmstudio.ai/docs/developer/core/headless_llmster",
           @"https://tailscale.com/download", @"https://extensions.gnome.org/extension/1414/unblank/"] containsObject:url.absoluteString])) {
        [NSWorkspace.sharedWorkspace openURL:url];
    }
    handler(sameServer ? WKNavigationActionPolicyAllow : WKNavigationActionPolicyCancel);
}

- (void)userContentController:(WKUserContentController *)controller didReceiveScriptMessage:(WKScriptMessage *)message {
    NSURL *url = message.frameInfo.request.URL;
    if (!message.frameInfo.mainFrame ||
        ![url.scheme isEqualToString:@"http"] || ![url.host isEqualToString:self.endpoint.host] ||
        ![url.port isEqual:self.endpoint.port] || ![message.body isKindOfClass:NSString.class]) return;
    NSString *value = message.body;
    if ([message.name isEqualToString:@"relayLanguage"] && [@[@"ru", @"en"] containsObject:value]) {
        [NSUserDefaults.standardUserDefaults setObject:value forKey:@"RelayLanguage"];
    } else if ([message.name isEqualToString:@"relayTheme"] && [@[@"dark", @"graphite", @"light", @"system"] containsObject:value]) {
        [NSUserDefaults.standardUserDefaults setObject:value forKey:@"RelayTheme"];
        [self applyTheme:value];
    }
}

- (void)userContentController:(WKUserContentController *)controller
      didReceiveScriptMessage:(WKScriptMessage *)message
                 replyHandler:(void (^)(id, NSString *))reply {
    NSURL *url = message.frameInfo.request.URL;
    if (!message.frameInfo.mainFrame || ![url.scheme isEqualToString:@"http"] ||
        ![url.host isEqualToString:self.endpoint.host] || ![url.port isEqual:self.endpoint.port] ||
        ![message.body isKindOfClass:NSString.class]) {
        reply(nil, @"Invalid origin or request");
        return;
    }
    NSString *command = message.body;
    if ([command isEqualToString:@"enable"] || [command isEqualToString:@"disable"]) {
        if (@available(macOS 13.0, *)) {
            SMAppService *service = SMAppService.mainAppService;
            BOOL enable = [command isEqualToString:@"enable"];
            BOOL registered = service.status == SMAppServiceStatusEnabled || service.status == SMAppServiceStatusRequiresApproval;
            NSError *error = nil;
            if (enable != registered && !(enable ? [service registerAndReturnError:&error] : [service unregisterAndReturnError:&error])) {
                reply(nil, error.localizedDescription ?: @"Could not change login item");
                return;
            }
        }
    } else if ([command isEqualToString:@"companions-on"] || [command isEqualToString:@"companions-off"]) {
        BOOL enabled = [command isEqualToString:@"companions-on"];
        [NSUserDefaults.standardUserDefaults setBool:enabled forKey:@"RelayStartCompanions"];
        if (enabled) [self startCompanions];
    } else if (![command isEqualToString:@"status"]) {
        reply(nil, @"Unknown request");
        return;
    }
    reply(@{@"login_state": [self loginState],
            @"companions": @([NSUserDefaults.standardUserDefaults boolForKey:@"RelayStartCompanions"])}, nil);
}

- (BOOL)applicationShouldTerminateAfterLastWindowClosed:(NSApplication *)sender { return YES; }

- (void)applicationWillTerminate:(NSNotification *)notification {
    self.closing = YES;
    [self.webView.configuration.userContentController removeScriptMessageHandlerForName:@"relayLanguage"];
    [self.webView.configuration.userContentController removeScriptMessageHandlerForName:@"relayTheme"];
    [self.webView.configuration.userContentController removeScriptMessageHandlerForName:@"relayStartup" contentWorld:WKContentWorld.pageWorld];
    self.output.fileHandleForReading.readabilityHandler = nil;
    if (self.relay.running) [self.relay terminate];
}

@end

int main(void) {
    @autoreleasepool {
        NSApplication *app = NSApplication.sharedApplication;
        RelayDesktop *desktop = [RelayDesktop new];
        [app setActivationPolicy:NSApplicationActivationPolicyRegular];
        app.delegate = desktop;
        [app run];
    }
    return 0;
}
