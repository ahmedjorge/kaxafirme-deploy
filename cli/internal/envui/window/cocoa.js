// Window of `kxf env resolve` on macOS: Cocoa + WKWebView.
ObjC.import('Cocoa');
ObjC.import('WebKit');
function run() {
  const url = ObjC.unwrap($.NSProcessInfo.processInfo.environment.objectForKey('KXF_ENV_URL'));
  const app = $.NSApplication.sharedApplication;
  app.setActivationPolicy($.NSApplicationActivationPolicyRegular);
  ObjC.registerSubclass({
    name: 'KxfWindowDelegate', protocols: ['NSWindowDelegate'],
    methods: { 'windowWillClose:': { types: ['void', ['id']], implementation: () => app.terminate(null) } },
  });
  // Copy and paste need an Edit menu.
  const bar = $.NSMenu.alloc.init, holder = $.NSMenuItem.alloc.init, edit = $.NSMenu.alloc.initWithTitle('Edit');
  for (const [title, action, key] of [['Undo', 'undo:', 'z'], ['Cut', 'cut:', 'x'], ['Copy', 'copy:', 'c'], ['Paste', 'paste:', 'v'], ['Select All', 'selectAll:', 'a'], ['Quit', 'terminate:', 'q']]) {
    edit.addItemWithTitleActionKeyEquivalent(title, action, key);
  }
  holder.submenu = edit; bar.addItem(holder); app.mainMenu = bar;
  const frame = $.NSMakeRect(0, 0, 1100, 820);
  const window = $.NSWindow.alloc.initWithContentRectStyleMaskBackingDefer(frame, 15, $.NSBackingStoreBuffered, false);
  const view = $.WKWebView.alloc.initWithFrameConfiguration(frame, $.WKWebViewConfiguration.alloc.init);
  const delegate = $.KxfWindowDelegate.alloc.init;
  window.delegate = delegate;
  window.title = 'KaxaFirme — .env';
  window.contentView = view;
  view.loadRequest($.NSURLRequest.requestWithURL($.NSURL.URLWithString(url)));
  window.center;
  window.makeKeyAndOrderFront(null);
  app.activateIgnoringOtherApps(true);
  app.run;
}
