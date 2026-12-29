#import "_cgo_export.h"
#import <Cocoa/Cocoa.h>
#import <UniformTypeIdentifiers/UniformTypeIdentifiers.h>
#import <WebKit/WebKit.h>

@interface YearApp : NSObject <NSApplicationDelegate, WKScriptMessageHandler, WKNavigationDelegate,
                               NSSharingServicePickerDelegate, NSSharingServiceDelegate>
@property(retain) NSWindow *window;
@property(retain) WKWebView *web;
@end
static YearApp *controller;

static NSString *preferredLanguage(void) {
    NSString *choice = [NSUserDefaults.standardUserDefaults stringForKey:@"reportLanguage"];
    return [@[@"zh", @"en"] containsObject:choice] ? choice : @"system";
}
static NSString *systemLanguage(void) {
    return [NSLocale.preferredLanguages.firstObject.lowercaseString hasPrefix:@"zh"] ? @"zh" : @"en";
}
static NSString *localized(NSString *zh, NSString *en) {
    NSString *choice = preferredLanguage();
    if ([choice isEqual:@"system"]) choice = systemLanguage();
    return [choice isEqual:@"zh"] ? zh : en;
}


char *installationID(void) {
    @autoreleasepool {
        NSUserDefaults *prefs = NSUserDefaults.standardUserDefaults;
        NSString *key = [prefs stringForKey:@"deviceID"];
        if (!key.length) {
            // Keep imports from older builds attributed to the same Mac.
            NSString *previous = [prefs persistentDomainForName:@"us.ppcode.wrapped"][@"deviceID"];
            key = [previous isKindOfClass:NSString.class] && previous.length
                      ? previous : NSUUID.UUID.UUIDString;
            [prefs setObject:key forKey:@"deviceID"];
        }
        return strdup(key.UTF8String);
    }
}

static void sendCommand(NSString *action, NSArray<NSURL *> *urls) {
    NSMutableArray *paths = [NSMutableArray array];
    for (NSURL *url in urls)
        if (url.isFileURL)
            [paths addObject:url.path];
    NSData *data = [NSJSONSerialization dataWithJSONObject:@{@"Action" : action, @"Paths" : paths}
                                                   options:0
                                                     error:nil];
    NSString *json = [[NSString alloc] initWithData:data encoding:NSUTF8StringEncoding];
    command((char *)json.UTF8String);
}

void deliver(const char *bytes) {
    @autoreleasepool {
        NSString *payload = [NSString stringWithUTF8String:bytes];
        dispatch_async(dispatch_get_main_queue(), ^{
          [controller.web evaluateJavaScript:[NSString stringWithFormat:@"window.update(%@)", payload]
                           completionHandler:nil];
        });
    }
}

@implementation YearApp
- (BOOL)applicationShouldTerminateAfterLastWindowClosed:(NSApplication *)app {
    return YES;
}
- (void)updateMenu {
    NSMenu *menu = [NSMenu new];
    NSMenuItem *root = [menu addItemWithTitle:@"" action:nil keyEquivalent:@""];
    NSMenu *appMenu = [NSMenu new];
    [appMenu addItemWithTitle:localized(@"关于 Agent 年度回顾", @"About AgentYear")
                       action:@selector(orderFrontStandardAboutPanel:)
                keyEquivalent:@""];
    [appMenu addItem:[NSMenuItem separatorItem]];
    [appMenu addItemWithTitle:localized(@"隐藏 Agent 年度回顾", @"Hide AgentYear") action:@selector(hide:) keyEquivalent:@"h"];
    [appMenu addItemWithTitle:localized(@"退出 Agent 年度回顾", @"Quit AgentYear") action:@selector(terminate:) keyEquivalent:@"q"];
    root.submenu = appMenu;
    NSMenu *edit = [[NSMenu alloc] initWithTitle:localized(@"编辑", @"Edit")];
    [edit addItemWithTitle:localized(@"全选", @"Select All") action:@selector(selectAll:) keyEquivalent:@"a"];
    [edit addItemWithTitle:localized(@"剪切", @"Cut") action:@selector(cut:) keyEquivalent:@"x"];
    [edit addItemWithTitle:localized(@"复制", @"Copy") action:@selector(copy:) keyEquivalent:@"c"];
    [edit addItemWithTitle:localized(@"粘贴", @"Paste") action:@selector(paste:) keyEquivalent:@"v"];
    [menu addItemWithTitle:localized(@"编辑", @"Edit") action:nil keyEquivalent:@""].submenu = edit;
    NSMenu *window = [[NSMenu alloc] initWithTitle:localized(@"窗口", @"Window")];
    [window addItemWithTitle:localized(@"最小化", @"Minimize") action:@selector(performMiniaturize:) keyEquivalent:@"m"];
    [window addItemWithTitle:localized(@"关闭", @"Close") action:@selector(performClose:) keyEquivalent:@"w"];
    [menu addItemWithTitle:localized(@"窗口", @"Window") action:nil keyEquivalent:@""].submenu = window;
    NSApp.mainMenu = menu;

}
- (void)applicationDidFinishLaunching:(NSNotification *)notification {
    [self updateMenu];
    NSRect screen = NSScreen.mainScreen.visibleFrame;
    NSRect content = NSMakeRect(0, 0, MIN(1100, screen.size.width - 60), MIN(730, screen.size.height - 72));
    self.window =
        [[NSWindow alloc] initWithContentRect:content
                                    styleMask:(NSWindowStyleMaskTitled | NSWindowStyleMaskClosable |
                                               NSWindowStyleMaskMiniaturizable | NSWindowStyleMaskResizable)
                                      backing:NSBackingStoreBuffered
                                        defer:NO];
    self.window.title = localized(@"你和Agent的年度回顾", @"Your Year with Agents");
    self.window.contentMinSize = NSMakeSize(760, 525);
    self.window.releasedWhenClosed = NO;
    self.window.backgroundColor = [NSColor colorWithSRGBRed:0.835 green:0.769 blue:1 alpha:1];
    [self.window center];
    WKWebViewConfiguration *config = [WKWebViewConfiguration new];
    config.websiteDataStore = [WKWebsiteDataStore nonPersistentDataStore];
    [config.userContentController addScriptMessageHandler:self name:@"annual"];
    self.web = [[WKWebView alloc] initWithFrame:content configuration:config];
    self.web.navigationDelegate = self;
    self.window.contentView = self.web;
    [self loadPage];
    [self.window makeKeyAndOrderFront:nil];
    [NSApp activateIgnoringOtherApps:YES];
}
- (void)loadPage {
    WKUserContentController *scripts = self.web.configuration.userContentController;
    [scripts removeAllUserScripts];
    NSString *source = [NSString stringWithFormat:@"window.agentPreferences={choice:'%@',system:'%@'};",
                        preferredLanguage(), systemLanguage()];
    [scripts addUserScript:[[WKUserScript alloc] initWithSource:source
               injectionTime:WKUserScriptInjectionTimeAtDocumentStart forMainFrameOnly:YES]];
    NSURL *page = [NSBundle.mainBundle URLForResource:@"index" withExtension:@"html"];
    [self.web loadFileURL:page allowingReadAccessToURL:page.URLByDeletingLastPathComponent];
}
- (void)webViewWebContentProcessDidTerminate:(WKWebView *)view {
    [self loadPage];
}
- (void)webView:(WKWebView *)view
    decidePolicyForNavigationAction:(WKNavigationAction *)action
                    decisionHandler:(void (^)(WKNavigationActionPolicy))decision {
    decision(action.request.URL.isFileURL && [action.request.URL.lastPathComponent isEqual:@"index.html"]
                 ? WKNavigationActionPolicyAllow
                 : WKNavigationActionPolicyCancel);
}
- (id<NSSharingServiceDelegate>)sharingServicePicker:(NSSharingServicePicker *)picker
                          delegateForSharingService:(NSSharingService *)service {
    return self;
}
- (void)sharingService:(NSSharingService *)service didShareItems:(NSArray *)items {
    imageExported("share");
}
- (void)userContentController:(WKUserContentController *)controller
      didReceiveScriptMessage:(WKScriptMessage *)msg {
    if (!msg.frameInfo.isMainFrame || ![msg.body isKindOfClass:NSDictionary.class])
        return;
    NSString *action = msg.body[@"action"];
    if ([action isEqual:@"openRepository"]) {
        [NSWorkspace.sharedWorkspace openURL:[NSURL URLWithString:@"https://github.com/JASON-QWeb/AgentYear"]];
        return;
    }
    if ([action isEqual:@"language"]) {
        NSString *choice = msg.body[@"choice"];
        if (![@[@"system", @"zh", @"en"] containsObject:choice]) return;
        [NSUserDefaults.standardUserDefaults setObject:choice forKey:@"reportLanguage"];
        self.window.title = localized(@"你和Agent的年度回顾", @"Your Year with Agents");
        [self updateMenu];
        return;
    }
    if ([action isEqual:@"nameImport"] && [msg.body[@"names"] isKindOfClass:NSDictionary.class]) {
        NSData *data = [NSJSONSerialization dataWithJSONObject:@{@"Action": action, @"Names": msg.body[@"names"]}
                                                       options:0 error:nil];
        NSString *json = [[NSString alloc] initWithData:data encoding:NSUTF8StringEncoding];
        if (json) command((char *)json.UTF8String);
        return;
    }
    if ([@[ @"discardImport", @"skipNames", @"scan", @"refresh", @"cancel", @"clear" ] containsObject:action]) {
        sendCommand(action, @[]);
        return;
    }
    if ([action isEqual:@"import"] || [action isEqual:@"folder"]) {
        NSOpenPanel *panel = [NSOpenPanel openPanel];
        BOOL folder = [action isEqual:@"folder"];
        panel.allowsMultipleSelection = YES;
        panel.canChooseDirectories = folder;
        panel.canChooseFiles = !folder;
        panel.showsHiddenFiles = folder;
        if (!folder)
            panel.allowedContentTypes = @[ UTTypeCommaSeparatedText ];
        panel.message = folder ? localized(@"选择会话目录，仅读取已支持的日志。", @"Select folders containing supported session logs.")
                               : localized(@"选择其他电脑导出的年度回顾 CSV，可一次选择多份。", @"Select one or more CSV files to import.");
        [panel beginSheetModalForWindow:self.window
                      completionHandler:^(NSModalResponse result) {
                        if (result == NSModalResponseOK)
                            sendCommand(@"import", panel.URLs);
                      }];
        return;
    }
    if ([action isEqual:@"saveAll"]) {
        NSString *images = msg.body[@"png"];
        if (![images isKindOfClass:NSString.class] || images.length > 64000000) {
            deliver("{\"imageExport\":\"failed\"}");
            return;
        }
        NSSavePanel *panel = [NSSavePanel savePanel];
        panel.nameFieldStringValue =
            [NSString stringWithFormat:localized(@"你和Agent的年度回顾 %ld.zip", @"AgentYear %ld.zip"),
                                       (long)[msg.body[@"year"] integerValue]];
        panel.allowedContentTypes = @[ UTTypeZIP ];
        [panel beginSheetModalForWindow:self.window
                      completionHandler:^(NSModalResponse result) {
                        if (result == NSModalResponseOK)
                            saveImageZIP((char *)panel.URL.path.UTF8String, (char *)images.UTF8String);
                        else
                            saveImageZIP(NULL, NULL);
                      }];
        return;
    }
    BOOL csv = [action isEqual:@"export"];
    NSData *png = nil;
    if (!csv) {
        if (![action isEqual:@"save"] && ![action isEqual:@"share"])
            return;
        NSString *base64 = msg.body[@"png"];
        if (![base64 isKindOfClass:NSString.class] || base64.length > 24000000)
            return;
        png = [[NSData alloc] initWithBase64EncodedString:base64 options:0];
        if (png.length < 8 || memcmp(png.bytes, "\x89PNG\r\n\x1a\n", 8))
            return;
        if ([action isEqual:@"share"]) {
            NSImage *image = [[NSImage alloc] initWithData:png];
            if (!image)
                return;
            NSSharingServicePicker *picker = [[NSSharingServicePicker alloc] initWithItems:@[ image ]];
            picker.delegate = self;
            [picker showRelativeToRect:NSMakeRect(NSMidX(self.web.bounds), 55, 1, 1)
                                ofView:self.web
                         preferredEdge:NSRectEdgeMaxY];
            return;
        }
    }
    NSSavePanel *panel = [NSSavePanel savePanel];
    panel.nameFieldStringValue =
        csv ? localized(@"你和Agent的年度回顾 · 全部年份.csv", @"AgentYear - All years.csv")
            : [NSString stringWithFormat:localized(@"你和Agent的年度回顾 %ld.png", @"AgentYear %ld.png"), (long)[msg.body[@"year"] integerValue]];
    panel.allowedContentTypes = csv ? @[ UTTypeCommaSeparatedText ] : @[ UTTypePNG ];
    [panel beginSheetModalForWindow:self.window
                  completionHandler:^(NSModalResponse result) {
                    if (result != NSModalResponseOK)
                        return;
                    if (csv) {
                        sendCommand(@"export", @[ panel.URL ]);
                        return;
                    }
                    NSError *error = nil;
                    if (![png writeToURL:panel.URL options:NSDataWritingAtomic error:&error]) {
                        [NSApp presentError:error];
                        return;
                    }
                    imageExported("save");
                  }];
}
@end
void startApp(void) {
    @autoreleasepool {
        [NSApplication sharedApplication];
        [NSApp setActivationPolicy:NSApplicationActivationPolicyRegular];
        controller = [YearApp new];
        NSApp.delegate = controller;
        [NSApp run];
    }
}
