//go:build darwin

package menubar

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

// pomiFontPointSize sizes the digits to match the system timer item. Tune by eye.
static const CGFloat pomiFontPointSize = 11.3;

// pomiSymbolPointSize sizes the timer symbol, intentionally 0.5pt larger than
// the digits.
static const CGFloat pomiSymbolPointSize = pomiFontPointSize + 1.2;

// pomiBaselineOffset moves the time down (negative, in points) so its digits
// sit vertically centred against the timer symbol. Tune by eye.
static const CGFloat pomiBaselineOffset = 0.0;


// pomiPreferredPosition is where a first-run item lands, in points from the
// right edge of the menu bar: just left of the battery. Approximate; tune by eye.
static const int pomiPreferredPosition = 150;

// pomiPinNextToBattery stores a first-run position for the item. AppKit names
// fyne's unnamed item "Item-0". An existing value, such as one from the user
// dragging the item, is never overwritten.
static void pomiPinNextToBattery(void) {
	NSString *key = @"NSStatusItem Preferred Position Item-0";
	NSUserDefaults *defaults = [NSUserDefaults standardUserDefaults];
	if ([defaults objectForKey:key] == nil) {
		[defaults setInteger:pomiPreferredPosition forKey:key];
	}
}

// pomiFindButton returns the status bar button of this process's status
// item. fyne.io/systray keeps the item private, so find it in the window tree.
static NSStatusBarButton *pomiFindButton(NSView *view) {
	if ([view isKindOfClass:[NSStatusBarButton class]]) {
		return (NSStatusBarButton *)view;
	}
	for (NSView *sub in view.subviews) {
		NSStatusBarButton *found = pomiFindButton(sub);
		if (found != nil) {
			return found;
		}
	}
	return nil;
}

// pomiMenuBarDigitFont returns the system menu bar font at its own size with
// monospaced digits, which is what the system timer item uses.
static NSFont *pomiMenuBarDigitFont(void) {
	NSFont *base = [NSFont menuBarFontOfSize:pomiFontPointSize];
	NSFontDescriptor *descriptor = [base.fontDescriptor fontDescriptorByAddingAttributes:@{
		NSFontFeatureSettingsAttribute: @[@{
			NSFontFeatureTypeIdentifierKey: @(kNumberSpacingType),
			NSFontFeatureSelectorIdentifierKey: @(kMonospacedNumbersSelector),
		}],
	}];
	return [NSFont fontWithDescriptor:descriptor size:base.pointSize] ?: base;
}

static int pomiApplyTitle(const char *text) {
	NSString *title = [NSString stringWithUTF8String:text];
	for (NSWindow *window in [NSApp windows]) {
		NSStatusBarButton *button = pomiFindButton(window.contentView);
		if (button == nil) {
			continue;
		}
		NSImage *image = [NSImage imageWithSystemSymbolName:@"timer"
		                          accessibilityDescription:@"Pomi"];
		NSImageSymbolConfiguration *config = [NSImageSymbolConfiguration
			configurationWithPointSize:pomiSymbolPointSize
			                    weight:NSFontWeightRegular
			                     scale:NSImageSymbolScaleMedium];
		image = [image imageWithSymbolConfiguration:config];
		image.template = YES;
		button.image = image;
		button.imagePosition = [title length] == 0 ? NSImageOnly : NSImageLeft;
		// System menu bar font, monospaced digits, no colour attribute: the
		// default label colour follows light/dark and the click highlight.
		NSFont *font = pomiMenuBarDigitFont();
		button.attributedTitle = [[NSAttributedString alloc]
			initWithString:title
			    attributes:@{NSFontAttributeName: font,
			                 NSBaselineOffsetAttributeName: @(pomiBaselineOffset)}];
		return 1;
	}
	return 0;
}

// pomiSetStatusTitle returns 1 when the button was styled, 0 otherwise.
static int pomiSetStatusTitle(const char *text) {
	__block int ok = 0;
	if ([NSThread isMainThread]) {
		return pomiApplyTitle(text);
	}
	dispatch_sync(dispatch_get_main_queue(), ^{ ok = pomiApplyTitle(text); });
	return ok;
}
*/
import "C"

import "unsafe"

// pinNextToBattery gives the item a first-run position next to the battery.
// Call it before the tray starts.
func pinNextToBattery() { C.pomiPinNextToBattery() }

// setStatusTitle draws the timer symbol and title on the menu bar button with
// the system font and monospaced digits. It reports whether it worked.
func setStatusTitle(title string) bool {
	cs := C.CString(title)
	defer C.free(unsafe.Pointer(cs))
	return C.pomiSetStatusTitle(cs) == 1
}
