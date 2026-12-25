# Window of `kxf env resolve` on Linux: GTK 3 + WebKitGTK. Exits with 3 when they are not installed.
import os, sys
try:
    import gi
    gi.require_version("Gtk", "3.0")
    try:
        gi.require_version("WebKit2", "4.1")
    except ValueError:
        gi.require_version("WebKit2", "4.0")
    from gi.repository import Gio, GLib, Gtk, WebKit2
except (ImportError, ValueError):
    sys.exit(3)

GLib.set_prgname("kxf-env")
if not Gtk.init_check(None)[0]:
    sys.exit(3)
# GTK 3 does not follow the desktop's dark preference by itself.
schema = "org.gnome.desktop.interface"
source = Gio.SettingsSchemaSource.get_default()
found = source.lookup(schema, True) if source else None
if found and found.has_key("color-scheme"):
    dark = Gio.Settings.new(schema).get_string("color-scheme") == "prefer-dark"
    Gtk.Settings.get_default().set_property("gtk-application-prefer-dark-theme", dark)

window = Gtk.Window(title="KaxaFirme — .env")
window.set_default_size(1100, 820)
window.set_position(Gtk.WindowPosition.CENTER)
try:
    window.set_icon_from_file(os.environ["KXF_ENV_ICON"])
except (KeyError, GLib.Error):
    pass
view = WebKit2.WebView.new_with_context(WebKit2.WebContext.new_ephemeral())
view.load_uri(os.environ["KXF_ENV_URL"])
window.add(view)
window.connect("destroy", Gtk.main_quit)
window.show_all()
window.present()
Gtk.main()
