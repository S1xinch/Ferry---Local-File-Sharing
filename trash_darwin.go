//go:build darwin && cgo

package main

/*
#cgo CFLAGS: -x objective-c -fno-objc-arc
#cgo LDFLAGS: -framework Foundation
#import <Foundation/Foundation.h>
#include <stdlib.h>

static int ferryTrash(const char *path) {
	@autoreleasepool {
		NSURL *url = [NSURL fileURLWithPath:[NSString stringWithUTF8String:path]];
		return [[NSFileManager defaultManager] trashItemAtURL:url resultingItemURL:nil error:nil] ? 0 : 1;
	}
}
*/
import "C"

import "unsafe"

// moveToTrash moves a file or folder to the Trash like Finder does, so
// "Put Back" works.
func moveToTrash(p string) error {
	cs := C.CString(p)
	defer C.free(unsafe.Pointer(cs))
	if C.ferryTrash(cs) != 0 {
		return errNoTrash
	}
	return nil
}
