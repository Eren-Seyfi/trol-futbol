// Oyunu tam ekran açar; oyunun kendisi Go kütüphanesindedir (Futbol.xcframework).
#import <UIKit/UIKit.h>
#import <Futbol/Mobile.objc.h>
#import <Futbol/MobileEbitenViewController.h>

@interface OyunEkrani : MobileEbitenViewController
@end

@implementation OyunEkrani
- (BOOL)prefersStatusBarHidden { return YES; }
- (BOOL)prefersHomeIndicatorAutoHidden { return YES; }
@end

@interface Uygulama : UIResponder <UIApplicationDelegate>
@property(strong, nonatomic) UIWindow *window;
@property(strong, nonatomic) OyunEkrani *oyun;
@end

@implementation Uygulama
- (BOOL)application:(UIApplication *)app didFinishLaunchingWithOptions:(NSDictionary *)options {
    self.oyun = [OyunEkrani new];
    self.window = [[UIWindow alloc] initWithFrame:UIScreen.mainScreen.bounds];
    self.window.rootViewController = self.oyun;
    [self.window makeKeyAndVisible];
    app.idleTimerDisabled = YES; // maçta ekran kararmasın
    return YES;
}

- (void)applicationWillResignActive:(UIApplication *)app {
    MobileSuspend();
    [self.oyun suspendGame];
}

- (void)applicationDidBecomeActive:(UIApplication *)app {
    [self.oyun resumeGame];
}
@end

int main(int argc, char *argv[]) {
    @autoreleasepool {
        return UIApplicationMain(argc, argv, nil, NSStringFromClass(Uygulama.class));
    }
}
