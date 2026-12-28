// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

//go:build darwin && e2e

#import <Cocoa/Cocoa.h>

#include <math.h>

// CoreGraphics has these classes but no header for them. They are looked up at
// run time, so that a macOS without them fails to create a display rather than
// to load the program.
@interface CGVirtualDisplayDescriptor : NSObject
@property(retain, nonatomic) dispatch_queue_t queue;
@property(retain, nonatomic) NSString* name;
@property(nonatomic) CGPoint whitePoint;
@property(nonatomic) CGPoint redPrimary;
@property(nonatomic) CGPoint greenPrimary;
@property(nonatomic) CGPoint bluePrimary;
@property(nonatomic) unsigned int maxPixelsWide;
@property(nonatomic) unsigned int maxPixelsHigh;
@property(nonatomic) CGSize sizeInMillimeters;
@property(nonatomic) unsigned int serialNum;
@property(nonatomic) unsigned int productID;
@property(nonatomic) unsigned int vendorID;
@property(copy, nonatomic) void (^terminationHandler)(id, id);
@end

@interface CGVirtualDisplayMode : NSObject
- (instancetype)initWithWidth:(NSUInteger)width height:(NSUInteger)height refreshRate:(CGFloat)refreshRate;
@end

@interface CGVirtualDisplaySettings : NSObject
@property(retain, nonatomic) NSArray* modes;
@property(nonatomic) unsigned int hiDPI;
@end

@interface CGVirtualDisplay : NSObject
@property(readonly, nonatomic) unsigned int displayID;
- (instancetype)initWithDescriptor:(CGVirtualDisplayDescriptor*)descriptor;
- (BOOL)applySettings:(CGVirtualDisplaySettings*)settings;
@end

void* _glfwTestCreateVirtualDisplay(uint32_t serial, uint32_t* displayID)
{
    @autoreleasepool {

    Class descriptorClass = NSClassFromString(@"CGVirtualDisplayDescriptor");
    Class displayClass = NSClassFromString(@"CGVirtualDisplay");
    Class settingsClass = NSClassFromString(@"CGVirtualDisplaySettings");
    Class modeClass = NSClassFromString(@"CGVirtualDisplayMode");
    if (!descriptorClass || !displayClass || !settingsClass || !modeClass)
        return NULL;

    CGVirtualDisplayDescriptor* descriptor = [[[descriptorClass alloc] init] autorelease];
    descriptor.queue = dispatch_get_main_queue();
    descriptor.name = [NSString stringWithFormat:@"Ebitengine test %u", serial];
    // sRGB and its D65 white point.
    descriptor.whitePoint = CGPointMake(0.3127, 0.3290);
    descriptor.redPrimary = CGPointMake(0.64, 0.33);
    descriptor.greenPrimary = CGPointMake(0.30, 0.60);
    descriptor.bluePrimary = CGPointMake(0.15, 0.06);
    descriptor.maxPixelsWide = 1280;
    descriptor.maxPixelsHigh = 800;
    descriptor.sizeInMillimeters = CGSizeMake(500, 300);
    descriptor.serialNum = serial;
    descriptor.productID = 0xeb17;
    descriptor.vendorID = 0xeb17;
    descriptor.terminationHandler = ^(id display, id reason) {};

    CGVirtualDisplay* display = [[displayClass alloc] initWithDescriptor:descriptor];
    if (!display)
        return NULL;

    CGVirtualDisplaySettings* settings = [[[settingsClass alloc] init] autorelease];
    settings.modes = @[[[[modeClass alloc] initWithWidth:1280 height:800 refreshRate:60] autorelease]];
    if (![display applySettings:settings])
    {
        [display release];
        return NULL;
    }

    *displayID = display.displayID;
    return display;

    } // autoreleasepool
}

void _glfwTestReleaseVirtualDisplay(void* display)
{
    [(id) display release];
}

int32_t _glfwTestPlaceDisplay(uint32_t displayID)
{
    CGDirectDisplayID displays[32];
    uint32_t count = 0;
    CGGetOnlineDisplayList(32, displays, &count);

    double right = 0;
    for (uint32_t i = 0;  i < count;  i++)
    {
        if (displays[i] != displayID)
            right = fmax(right, CGRectGetMaxX(CGDisplayBounds(displays[i])));
    }

    CGDisplayConfigRef config;
    CGError err = CGBeginDisplayConfiguration(&config);
    if (err != kCGErrorSuccess)
        return err;
    err = CGConfigureDisplayOrigin(config, displayID, (int32_t) right, 0);
    if (err != kCGErrorSuccess)
    {
        CGCancelDisplayConfiguration(config);
        return err;
    }
    return CGCompleteDisplayConfiguration(config, kCGConfigureForAppOnly);
}

int32_t _glfwTestMirrorDisplay(uint32_t displayID, uint32_t masterID)
{
    CGDisplayConfigRef config;
    CGError err = CGBeginDisplayConfiguration(&config);
    if (err != kCGErrorSuccess)
        return err;
    err = CGConfigureDisplayMirrorOfDisplay(config, displayID, masterID);
    if (err != kCGErrorSuccess)
    {
        CGCancelDisplayConfiguration(config);
        return err;
    }
    return CGCompleteDisplayConfiguration(config, kCGConfigureForAppOnly);
}

void _glfwTestRestoreDisplays(void)
{
    CGRestorePermanentDisplayConfiguration();
}

int _glfwTestScreenListsDisplay(uint32_t displayID)
{
    @autoreleasepool {

    for (NSScreen* screen in [NSScreen screens])
    {
        if ([[screen deviceDescription][@"NSScreenNumber"] unsignedIntValue] == displayID)
            return 1;
    }
    return 0;

    } // autoreleasepool
}

double _glfwTestDisplayModeScale(uint32_t displayID)
{
    CGDisplayModeRef mode = CGDisplayCopyDisplayMode(displayID);
    if (!mode)
        return 0;
    const size_t width = CGDisplayModeGetWidth(mode);
    const double scale = width ? (double) CGDisplayModeGetPixelWidth(mode) / width : 0;
    CGDisplayModeRelease(mode);
    return scale;
}