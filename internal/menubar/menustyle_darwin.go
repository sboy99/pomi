//go:build darwin

package menubar

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

// pomiMenuWidth is the minimum width of the dropdown, in points. Tune by eye.
static const CGFloat pomiMenuWidth = 250.0;

// pomiMenuPadding is the gap between the check mark and the menu's right edge.
static const CGFloat pomiMenuPadding = 28.0;

// pomiFindMenu returns fyne.io/systray's private menu through its ivar.
static NSMenu *pomiFindMenu(void) {
	id menu = nil;
	@try {
		menu = [(NSObject *)NSApp.delegate valueForKey:@"menu"];
	} @catch (NSException *e) {
		return nil;
	}
	return [menu isKindOfClass:[NSMenu class]] ? menu : nil;
}

// pomiRestyleItem moves the check mark to the right edge: the item's own state
// is switched off (which frees the left gutter) and a trailing mark is drawn
// through a right aligned tab stop. The text and check come from the caller;
// nothing is read back from the item, whose title systray updates separately.
static void pomiRestyleItem(NSMenuItem *item, NSString *label, BOOL checked) {
	item.state = NSControlStateValueOff;
	NSMutableParagraphStyle *style = [[NSMutableParagraphStyle alloc] init];
	style.tabStops = @[[[NSTextTab alloc] initWithTextAlignment:NSTextAlignmentRight
	                                                    location:pomiMenuWidth - pomiMenuPadding
	                                                     options:@{}]];
	NSString *text = checked ? [label stringByAppendingString:@"\t\u2713"] : label;
	NSColor *color = item.enabled ? [NSColor labelColor] : [NSColor disabledControlTextColor];
	item.attributedTitle = [[NSAttributedString alloc]
		initWithString:text
		    attributes:@{NSFontAttributeName: [NSFont menuFontOfSize:0],
		                 NSParagraphStyleAttributeName: style,
		                 NSForegroundColorAttributeName: color}];
}

// pomiApplyMenuStyle styles row i with labels[i] and checked[i]. labels is one
// string with a row per line.
static int pomiApplyMenuStyle(NSString *labels, const char *checked) {
	NSMenu *menu = pomiFindMenu();
	if (menu == nil) {
		return 0;
	}
	menu.minimumWidth = pomiMenuWidth;
	NSArray<NSString *> *rows = [labels componentsSeparatedByString:@"\n"];
	NSArray<NSMenuItem *> *items = menu.itemArray;
	for (NSUInteger i = 0; i < items.count && i < rows.count; i++) {
		if (items[i].isSeparatorItem) {
			continue;
		}
		pomiRestyleItem(items[i], rows[i], checked[i] != 0);
	}
	return 1;
}

static int pomiStyleMenu(const char *labels, const char *checked) {
	NSString *joined = [NSString stringWithUTF8String:labels];
	__block int ok = 0;
	if ([NSThread isMainThread]) {
		return pomiApplyMenuStyle(joined, checked);
	}
	dispatch_sync(dispatch_get_main_queue(), ^{ ok = pomiApplyMenuStyle(joined, checked); });
	return ok;
}
*/
import "C"

import (
	"strings"
	"unsafe"
)

// styleMenu gives the dropdown its width and right-hand check marks. labels
// and checked hold one entry per row, in menu order. It reports whether it
// worked; on failure the stock menu stays.
func styleMenu(labels []string, checked []bool) bool {
	flags := make([]byte, len(checked)+1)
	for i, c := range checked {
		if c {
			flags[i] = 1
		}
	}
	cl := C.CString(strings.Join(labels, "\n"))
	defer C.free(unsafe.Pointer(cl))
	return C.pomiStyleMenu(cl, (*C.char)(unsafe.Pointer(&flags[0]))) == 1
}
