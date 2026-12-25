// Window of `kxf env resolve` on Linux for systems with GJS and without the Python GTK bindings.
const { GLib } = imports.gi;
const versions = imports.gi.versions;
versions.Gtk = '3.0';
let Gtk, WebKit2;
try {
  versions.WebKit2 = '4.1';
  ({ Gtk, WebKit2 } = imports.gi);
} catch (error) {
  imports.system.exit(3);
}
GLib.set_prgname('kxf-env');
if (!Gtk.init_check(null)[0]) imports.system.exit(3);
const window = new Gtk.Window({ title: 'KaxaFirme — .env', default_width: 1100, default_height: 820, window_position: Gtk.WindowPosition.CENTER });
try { window.set_icon_from_file(GLib.getenv('KXF_ENV_ICON')); } catch (error) { /* no icon */ }
const view = WebKit2.WebView.new_with_context(WebKit2.WebContext.new_ephemeral());
view.load_uri(GLib.getenv('KXF_ENV_URL'));
window.add(view);
window.connect('destroy', () => Gtk.main_quit());
window.show_all();
window.present();
Gtk.main();
