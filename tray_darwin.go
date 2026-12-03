//go:build darwin && cgo

package main

/*
#cgo CFLAGS: -x objective-c -fno-objc-arc
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>
#include <stdlib.h>

void ferryTrayClicked(char *id);
void ferryShareFolder(char *path);

// FerryServices answers "Share with Ferry" from Finder (NSServices in
// packaging/Info.plist).
@interface FerryServices : NSObject
@end

@implementation FerryServices
- (void)shareWithFerry:(NSPasteboard *)pb userData:(NSString *)data error:(NSString **)err {
	NSArray *urls = [pb readObjectsForClasses:@[[NSURL class]]
		options:@{NSPasteboardURLReadingFileURLsOnlyKey: @YES}];
	if ([urls count] == 0) return;
	ferryShareFolder((char *)[[(NSURL *)urls[0] path] fileSystemRepresentation]);
}
@end

static FerryServices *ferryServices;

@interface FerryTrayTarget : NSObject
@end

@implementation FerryTrayTarget
- (void)clicked:(NSMenuItem *)item {
	ferryTrayClicked((char *)[(NSString *)[item representedObject] UTF8String]);
}
@end

static NSStatusItem *ferryTrayItem;
static FerryTrayTarget *ferryTrayTarget;
static NSImage *ferryTrayIdle, *ferryTraySharing;

static NSImage *ferryTrayImage(const void *png, int n) {
	NSData *d = [NSData dataWithBytes:png length:n];
	NSImage *img = [[NSImage alloc] initWithData:d];
	[img setSize:NSMakeSize(18, 18)];
	[img setTemplate:YES]; // drawn in the menu bar's own colour, light or dark
	return img;
}

// The status item lives on the main thread with the window; this only
// queues the work, which runs once [NSApp run] has started.
static void ferryTrayStart(const void *idle, int idleLen, const void *sharing, int sharingLen) {
	NSData *a = [[NSData alloc] initWithBytes:idle length:idleLen];
	NSData *b = [[NSData alloc] initWithBytes:sharing length:sharingLen];
	dispatch_async(dispatch_get_main_queue(), ^{
		ferryTrayIdle = ferryTrayImage([a bytes], (int)[a length]);
		ferryTraySharing = ferryTrayImage([b bytes], (int)[b length]);
		[a release];
		[b release];
		ferryTrayTarget = [[FerryTrayTarget alloc] init];
		ferryTrayItem = [[[NSStatusBar systemStatusBar] statusItemWithLength:NSSquareStatusItemLength] retain];
		ferryTrayItem.button.image = ferryTrayIdle;
		ferryTrayItem.button.toolTip = @"Ferry";
		ferryServices = [[FerryServices alloc] init];
		[NSApp setServicesProvider:ferryServices];
		NSUpdateDynamicServices();
	});
}

// ferryTrayUpdate takes the menu as lines of "id<TAB>label".
static void ferryTrayUpdate(const char *tip, int sharing, const char *items) {
	NSString *t = [[NSString alloc] initWithUTF8String:tip];
	NSString *list = [[NSString alloc] initWithUTF8String:items];
	dispatch_async(dispatch_get_main_queue(), ^{
		if (ferryTrayItem != nil) {
			NSMenu *menu = [[[NSMenu alloc] init] autorelease];
			[menu setAutoenablesItems:NO];
			for (NSString *line in [list componentsSeparatedByString:@"\n"]) {
				NSArray *parts = [line componentsSeparatedByString:@"\t"];
				if ([parts count] != 2) continue;
				NSString *ident = parts[0], *label = parts[1];
				if ([ident isEqualToString:@"-"]) { [menu addItem:[NSMenuItem separatorItem]]; continue; }
				NSMenuItem *it = [[[NSMenuItem alloc] initWithTitle:label action:@selector(clicked:) keyEquivalent:@""] autorelease];
				if ([ident length] == 0) {
					[it setEnabled:NO]; // the status line
				} else {
					[it setTarget:ferryTrayTarget];
					[it setRepresentedObject:ident];
				}
				[menu addItem:it];
			}
			ferryTrayItem.menu = menu;
			ferryTrayItem.button.image = sharing ? ferryTraySharing : ferryTrayIdle;
			ferryTrayItem.button.toolTip = t;
		}
		[t release];
		[list release];
	});
}

static void ferryCopy(const char *text) {
	NSString *s = [[NSString alloc] initWithUTF8String:text];
	dispatch_async(dispatch_get_main_queue(), ^{
		NSPasteboard *pb = [NSPasteboard generalPasteboard];
		[pb clearContents];
		[pb setString:s forType:NSPasteboardTypeString];
		[s release];
	});
}
*/
import "C"

import (
	_ "embed"
	"strings"
	"unsafe"
)

//go:embed packaging/icons/menubar.png
var menubarPNG []byte

//go:embed packaging/icons/menubar-sharing.png
var menubarSharingPNG []byte

var trayClickHook func(id string)

// shareFolderHook offers a folder from "Share with Ferry"; the app sets it.
var shareFolderHook func(path string)

func trayStart(click func(id string)) bool {
	trayClickHook = click
	C.ferryTrayStart(unsafe.Pointer(&menubarPNG[0]), C.int(len(menubarPNG)),
		unsafe.Pointer(&menubarSharingPNG[0]), C.int(len(menubarSharingPNG)))
	return true
}

func trayUpdate(m trayMenu) {
	var b strings.Builder
	for _, it := range m.Items {
		label := strings.NewReplacer("\t", " ", "\n", " ").Replace(it.Label)
		b.WriteString(it.ID + "\t" + label + "\n")
	}
	tip, items := C.CString(m.Tip), C.CString(b.String())
	defer C.free(unsafe.Pointer(tip))
	defer C.free(unsafe.Pointer(items))
	sharing := C.int(0)
	if m.Sharing {
		sharing = 1
	}
	C.ferryTrayUpdate(tip, sharing, items)
}

func copyToClipboard(text string) bool {
	c := C.CString(text)
	defer C.free(unsafe.Pointer(c))
	C.ferryCopy(c)
	return true
}
