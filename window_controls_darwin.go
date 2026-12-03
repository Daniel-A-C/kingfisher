//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa -framework QuartzCore
#import <Cocoa/Cocoa.h>
#import <QuartzCore/QuartzCore.h>
#import <dlfcn.h>

extern void kfOnWindowSummoned(char *source);

typedef int CGSConnectionID;
typedef CGSConnectionID (*kfCGSDefaultConnFn)(void);
typedef OSStatus (*kfCGSSetBlurRadiusFn)(CGSConnectionID cid, NSInteger wid, int radius);

static BOOL kfReopenObserverInstalled = NO;
static NSString *kfLastExternalBundleID = nil;
static CFAbsoluteTime kfLastDeactivateTime = 0;

static const CGFloat kfWindowCornerRadius = 14.0;

static NSImage *kfRoundedMaskImage(CGFloat radius) {
    CGFloat edge = radius * 2.0 + 1.0;
    NSSize size = NSMakeSize(edge, edge);
    NSImage *img = [NSImage imageWithSize:size flipped:NO drawingHandler:^BOOL(NSRect dstRect) {
        [[NSColor blackColor] setFill];
        NSBezierPath *path = [NSBezierPath bezierPathWithRoundedRect:dstRect xRadius:radius yRadius:radius];
        [path fill];
        return YES;
    }];
    img.capInsets = NSEdgeInsetsMake(radius, radius, radius, radius);
    img.resizingMode = NSImageResizingModeStretch;
    return img;
}

static void kfClipWindowToRoundedShell(NSWindow *win) {
    [win setOpaque:NO];
    [win setBackgroundColor:[NSColor clearColor]];

    NSView *content = [win contentView];
    if (content != nil) {
        [content setWantsLayer:YES];
        if (content.layer != nil) {
            content.layer.backgroundColor = [[NSColor clearColor] CGColor];
            content.layer.cornerRadius = kfWindowCornerRadius;
            content.layer.masksToBounds = YES;
        }
        NSImage *mask = kfRoundedMaskImage(kfWindowCornerRadius);
        for (NSView *sub in [content subviews]) {
            [sub setWantsLayer:YES];
            if (sub.layer != nil) {
                sub.layer.cornerRadius = kfWindowCornerRadius;
                sub.layer.masksToBounds = YES;
            }
            if ([sub isKindOfClass:[NSVisualEffectView class]]) {
                NSVisualEffectView *vev = (NSVisualEffectView *)sub;
                vev.blendingMode = NSVisualEffectBlendingModeBehindWindow;
                vev.state = NSVisualEffectStateActive;
                vev.material = NSVisualEffectMaterialPopover;
                vev.maskImage = mask;
            }
        }
    }
    [win invalidateShadow];
}

static void kfApplyWindowBlur(double blur) {
    dispatch_async(dispatch_get_main_queue(), ^{
        double clamped = blur < 0.0 ? 0.0 : (blur > 1.0 ? 1.0 : blur);

        // Explicitly disable raw SkyLight CGS window blur, which always blurs a
        // sharp 90-degree rectangle on borderless windows and leaks pointy corners.
        kfCGSDefaultConnFn defaultConn = (kfCGSDefaultConnFn)dlsym(RTLD_DEFAULT, "CGSDefaultConnectionForThread");
        kfCGSSetBlurRadiusFn setBlur = (kfCGSSetBlurRadiusFn)dlsym(RTLD_DEFAULT, "CGSSetWindowBackgroundBlurRadius");

        for (NSWindow *win in [NSApp windows]) {
            kfClipWindowToRoundedShell(win);

            if (defaultConn != NULL && setBlur != NULL) {
                setBlur(defaultConn(), [win windowNumber], 0);
            }

            NSView *content = [win contentView];
            for (NSView *sub in [content subviews]) {
                if ([sub isKindOfClass:[NSVisualEffectView class]]) {
                    [sub setHidden:(clamped <= 0.001)];
                    [sub setAlphaValue:clamped];
                }
            }

            [win invalidateShadow];
        }
    });
}

static void kfRestoreMainWindow(void) {
    for (NSWindow *win in [NSApp windows]) {
        if ([win isMiniaturized]) {
            [win deminiaturize:nil];
        }
        if (![win isVisible]) {
            [win makeKeyAndOrderFront:nil];
        }
    }
}

static const char *kfDetectSummonSource(void) {
    CFAbsoluteTime now = CFAbsoluteTimeGetCurrent();
    if (kfLastExternalBundleID != nil && (now - kfLastDeactivateTime) < 3.0) {
        NSString *lower = [kfLastExternalBundleID lowercaseString];
        if ([lower containsString:@"raycast"]) {
            return "raycast";
        }
        if ([lower containsString:@"spotlight"]) {
            return "spotlight";
        }
    }
    return "activate";
}

static void kfHideNativeWindowButtons(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        for (NSWindow *win in [NSApp windows]) {
            kfClipWindowToRoundedShell(win);
            NSButton *closeBtn = [win standardWindowButton:NSWindowCloseButton];
            NSButton *minBtn   = [win standardWindowButton:NSWindowMiniaturizeButton];
            NSButton *zoomBtn  = [win standardWindowButton:NSWindowZoomButton];
            if (closeBtn) [closeBtn setHidden:YES];
            if (minBtn)   [minBtn setHidden:YES];
            if (zoomBtn)  [zoomBtn setHidden:YES];
        }

        if (!kfReopenObserverInstalled) {
            kfReopenObserverInstalled = YES;

            NSNotificationCenter *wsNC = [[NSWorkspace sharedWorkspace] notificationCenter];
            [wsNC addObserverForName:NSWorkspaceDidDeactivateApplicationNotification
                              object:nil
                               queue:[NSOperationQueue mainQueue]
                          usingBlock:^(NSNotification *note) {
                              NSRunningApplication *app = note.userInfo[NSWorkspaceApplicationKey];
                              NSString *bid = app.bundleIdentifier;
                              if (bid && ![bid isEqualToString:[[NSBundle mainBundle] bundleIdentifier]]) {
                                  kfLastExternalBundleID = [bid copy];
                                  kfLastDeactivateTime = CFAbsoluteTimeGetCurrent();
                              }
                          }];

            NSNotificationCenter *nc = [NSNotificationCenter defaultCenter];
            [nc addObserverForName:NSApplicationDidBecomeActiveNotification
                            object:nil
                             queue:[NSOperationQueue mainQueue]
                        usingBlock:^(__unused NSNotification *note) {
                            kfRestoreMainWindow();
                            kfOnWindowSummoned((char *)kfDetectSummonSource());
                        }];
            [nc addObserverForName:NSApplicationDidUnhideNotification
                            object:nil
                             queue:[NSOperationQueue mainQueue]
                        usingBlock:^(__unused NSNotification *note) {
                            kfRestoreMainWindow();
                        }];
        }
    });
}
static void kfSetApplicationIcon(const void *bytes, int length) {
    @autoreleasepool {
        // When running from a bundled .app, let macOS load the bundle icon directly
        // instead of overriding NSApp.applicationIconImage at runtime — runtime bitmap
        // overrides opt out of macOS Liquid Glass Clear/Tinted monochrome rendering.
        if ([[[NSBundle mainBundle] bundlePath] hasSuffix:@".app"]) {
            return;
        }
        if (bytes == NULL || length <= 0) {
            return;
        }
        NSData *data = [NSData dataWithBytes:bytes length:(NSUInteger)length];
        dispatch_async(dispatch_get_main_queue(), ^{
            NSImage *img = [[NSImage alloc] initWithData:data];
            if (img != nil) {
                [NSApp setApplicationIconImage:img];
            }
        });
    }
}
*/
import "C"

import (
	"sync"
	"unsafe"
)

var (
	summonMu       sync.RWMutex
	summonCallback func(source string)
)

func setSummonCallback(fn func(source string)) {
	summonMu.Lock()
	summonCallback = fn
	summonMu.Unlock()
}

//export kfOnWindowSummoned
func kfOnWindowSummoned(source *C.char) {
	src := "activate"
	if source != nil {
		src = C.GoString(source)
	}
	summonMu.RLock()
	fn := summonCallback
	summonMu.RUnlock()
	if fn != nil {
		go fn(src)
	}
}

// hideNativeWindowButtons hides macOS's built-in traffic lights while keeping
// NSWindowStyleMaskTitled (and therefore native macOS rounded window corners),
// ensures activating or unhiding Kingfisher always restores its window, and
// notifies the Go app whenever Kingfisher is summoned (including from Raycast).
func hideNativeWindowButtons() {
	C.kfHideNativeWindowButtons()
}

// setNativeWindowBlur sets the behind-window Gaussian blur intensity (0.0–1.0)
// independently of window opacity, hiding macOS's murky NSVisualEffectView material.
func setNativeWindowBlur(blur float64) {
	C.kfApplyWindowBlur(C.double(blur))
}

// setNativeAppIcon explicitly applies the PNG app icon to NSApp so macOS
// shows the Kingfisher icon in the Dock and Cmd+Tab switcher in both bundled
// builds and wails dev sessions.
func setNativeAppIcon(iconPNG []byte) {
	if len(iconPNG) == 0 {
		return
	}
	C.kfSetApplicationIcon(unsafe.Pointer(&iconPNG[0]), C.int(len(iconPNG)))
}
