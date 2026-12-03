//go:build darwin && cgo

package main

/*
#cgo CFLAGS: -x objective-c -fno-objc-arc
#cgo LDFLAGS: -framework Foundation -framework UserNotifications
#import <Foundation/Foundation.h>
#import <UserNotifications/UserNotifications.h>
#include <stdlib.h>

void ferryNoteClicked(void);

@interface FerryNoteDelegate : NSObject <UNUserNotificationCenterDelegate>
@end

@implementation FerryNoteDelegate
// Show it even when Ferry is the app in front (its window may be closed).
- (void)userNotificationCenter:(UNUserNotificationCenter *)c willPresentNotification:(UNNotification *)n
	withCompletionHandler:(void (^)(UNNotificationPresentationOptions))done {
	done(UNNotificationPresentationOptionBanner | UNNotificationPresentationOptionList);
}
// Clicking a notification opens the Ferry window.
- (void)userNotificationCenter:(UNUserNotificationCenter *)c didReceiveNotificationResponse:(UNNotificationResponse *)r
	withCompletionHandler:(void (^)(void))done {
	ferryNoteClicked();
	done();
}
@end

static id ferryNoteDel;

// ferryNotify returns 0 when the system notifications cannot be used,
// which is the case outside Ferry.app (go run, a bare binary).
static int ferryNotify(const char *title, const char *body) {
	if ([[NSBundle mainBundle] bundleIdentifier] == nil) return 0;
	NSString *t = [[NSString alloc] initWithUTF8String:title];
	NSString *b = [[NSString alloc] initWithUTF8String:body];
	dispatch_async(dispatch_get_main_queue(), ^{
		UNUserNotificationCenter *c = [UNUserNotificationCenter currentNotificationCenter];
		if (ferryNoteDel == nil) {
			ferryNoteDel = [[FerryNoteDelegate alloc] init];
			c.delegate = ferryNoteDel;
		}
		// Asks the first time only; macOS remembers the answer.
		[c requestAuthorizationWithOptions:(UNAuthorizationOptionAlert | UNAuthorizationOptionSound)
			completionHandler:^(BOOL granted, NSError *err) {
			if (granted) {
				UNMutableNotificationContent *n = [[[UNMutableNotificationContent alloc] init] autorelease];
				n.title = t;
				n.body = b;
				n.threadIdentifier = @"ferry";
				UNNotificationRequest *req = [UNNotificationRequest requestWithIdentifier:[[NSUUID UUID] UUIDString]
					content:n trigger:nil];
				[c addNotificationRequest:req withCompletionHandler:nil];
			}
			[t release];
			[b release];
		}];
	});
	return 1;
}
*/
import "C"

import "unsafe"

// noteClicked opens the window; the app sets it.
var noteClicked func()

func systemNotify(title, body string) {
	ct, cb := C.CString(title), C.CString(body)
	defer C.free(unsafe.Pointer(ct))
	defer C.free(unsafe.Pointer(cb))
	if C.ferryNotify(ct, cb) == 0 {
		if cmd := osascriptNote(title, body); cmd.Start() == nil {
			go cmd.Wait()
		}
	}
}

func closeNotifications() {}
