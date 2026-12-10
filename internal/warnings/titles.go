package warnings

import (
	"encoding/json"
	"strconv"
	"strings"
)

// A short title per warning, in German and English (occulited task 166), for programs that report
// warnings elsewhere - lite-addon-notify, a monitoring check, a script - so they need no table of
// their own that goes stale with every warning added here. The Status page keeps its long sentences
// (ui/src/lib/warnings.ts). A title is one line with the params filled in: {list} names the addons,
// units, devices or disks the params carry (the variant without them), {variant} is the variant, any
// other {name} the param of that name; a placeholder that stays empty takes its brackets and its
// separator with it. "<id>:<variant>" is a title of its own for one variant.
var titles = map[string][2]string{
	"rega":                       {"Addons brauchen die ReGa und laufen hier nicht: {list}", "Addons need the ReGa and do not run here: {list}"},
	"arch":                       {"Addons sind für eine andere Architektur gebaut: {list}", "Addons are built for another architecture: {list}"},
	"addon-payload":              {"Addons ohne Programmdateien nach einer Wiederherstellung: {list}", "Addons without their program files after a restore: {list}"},
	"addon-ended":                {"Addon-Programm hat sich beendet: {list}", "Addon program has ended: {list}"},
	"addon-failed":               {"Addon fehlgeschlagen: {list}", "Addon failed: {list}"},
	"addon-adopted-root":         {"Addon läuft als root, obwohl es das nicht braucht: {list}", "Addon runs as root although it need not: {list}"},
	"crash-loop":                 {"Dienst scheitert und startet immer wieder neu: {list}", "Service keeps failing and restarting: {list}"},
	"occulited-crash-loop":       {"Der Systemdienst occulited ist wiederholt gescheitert", "The system service occulited kept failing"},
	"hmipserver-tasks":           {"hmipserver wurde an seiner Thread-Grenze neu gestartet", "hmipserver was restarted at its thread limit"},
	"meta":                       {"Der Metadatenspeicher wurde aus seiner Sicherung wiederhergestellt", "The metadata store was recovered from its backup"},
	"trust-ca":                   {"Ein Server zeigt ein Zertifikat einer unbekannten Zertifizierungsstelle", "A server presents a certificate of an unknown authority"},
	"trust-pin":                  {"Ein Server zeigt ein anderes Zertifikat als das hinterlegte", "A server presents another certificate than the one on file"},
	"app-public":                 {"Die Bedienung ist öffentlich: ohne Anmeldung, als {account}", "Control is public: without a login, as {account}"},
	"ssh-addon-key":              {"Ein Addon hält einen SSH-Schlüssel für root", "An addon holds an SSH key for root"},
	"unclean":                    {"Das System wurde nicht sauber heruntergefahren (Stromausfall oder harter Reset)", "The system was not shut down cleanly (power loss or hard reset)"},
	"backup-target":              {"Kein Sicherungsziel: {path} ist nicht lesbar", "No backup target: {path} cannot be read"},
	"backup-userfs":              {"Die nächtliche Sicherung schreibt auf das System selbst ({path})", "The nightly backup writes onto the system itself ({path})"},
	"backup-unencrypted":         {"Die Sicherung ist nicht verschlüsselt", "Backups are not encrypted"},
	"backup-addon":               {"Addon-Schnappschuss für die Sicherung fehlgeschlagen: {list}", "Addon snapshot for the backup failed: {list}"},
	"backup-age":                 {"Seit {days} Tagen keine Sicherung", "No backup for {days} days"},
	"backup-delivery":            {"Das Sicherungsziel {name} funktioniert nicht", "The backup target {name} does not work"},
	"certificate":                {"Das Zertifikat des Systems läuft in {days} Tagen ab", "The system's certificate expires in {days} days"},
	"certificate:expired":        {"Das Zertifikat des Systems ist abgelaufen", "The system's certificate has expired"},
	"certificate:renewal-failed": {"Die Erneuerung des Zertifikats ist fehlgeschlagen", "The certificate's renewal failed"},
	"storage":                    {"Der Speicher des Systems altert", "The system's storage is wearing"},
	"usb-unchecked":              {"Ein USB-Stick wurde nicht sauber getrennt und nicht geprüft", "A USB stick was not unmounted cleanly and is not checked"},
	"soc-hot":                    {"Der Prozessor ist heiß", "The processor is hot"},
	"disk-hot":                   {"Ein Datenträger ist heiß: {list}", "A disk runs hot: {list}"},
	"power-throttle":             {"Die Stromversorgung reicht nicht: das System wird gedrosselt", "The power supply is too weak: the system is throttled"},
	"addon-ownership":            {"Dateien eines Addons gehören root: {list}", "Files of an addon belong to root: {list}"},
	"addon-parents":              {"Ein Verzeichnis über den Addons ist nicht geschützt", "A directory above the addons is not protected"},
	"security-key":               {"BidCos-RF verwendet den Standard-Sicherheitsschlüssel", "BidCos-RF uses the default security key"},
	"hmip-adapter":               {"HmIP-RF ist ausgefallen: das Funkmodul fehlt oder wurde abgelehnt", "HmIP-RF is down: the radio module is missing or was rejected"},
	"hmip-local-swap":            {"HmIP-RF läuft ohne den Schlüssel des HmIP-Netzes", "HmIP-RF runs without the HmIP network's key"},
	"hmip-module-missing":        {"HmIP-RF ist ausgefallen: das Funkmodul des HmIP-Netzes fehlt", "HmIP-RF is down: the radio module that holds the HmIP network is missing"},
	"hmip-security-counter":      {"Der HmIP-Sicherheitszähler ist zu niedrig: Geräte verweigern das System", "The HmIP security counter is too low: devices refuse the system"},
	"hmip-clock-hold":            {"HmIP-RF wartet auf eine vertrauenswürdige Uhrzeit", "HmIP-RF is waiting for a trusted clock"},
	"hmip-local-key":             {"HmIP: der eingegebene lokale Schlüssel passt vermutlich nicht", "HmIP: the local key entered is probably not the network's"},
	"hmip-key-declined":          {"HmIP: ein Geräteschlüssel wurde beim Anlernen abgelehnt", "HmIP: a device key was declined at pairing"},
	"hmip-pairing-failed":        {"HmIP: ein Anlernen ist fehlgeschlagen", "HmIP: a pairing failed"},
	"hmip-port-open":             {"Der HmIP-Port {port} ist aus dem Netz erreichbar", "The HmIP port {port} is reachable from the network"},
	"devices-import":             {"Importierte HmIP-Geräte warten auf ein Funkmodul", "Imported HmIP devices are waiting for a radio module"},
	"hb-rf-eth":                  {"Das HB-RF-ETH unter {address} hat die Verbindung verloren", "The HB-RF-ETH at {address} lost its connection"},
	"radio-load":                 {"Die Funklast ist hoch: {interface}", "The radio load is high: {interface}"},
	"radio-writes":               {"Ein Programm sendet sehr viele Funkbefehle: {client}", "A program sends very many radio commands: {client}"},
	"radio-writes-duty-cycle":    {"Ein Programm treibt den Duty Cycle hoch: {client}", "A program drives the duty cycle up: {client}"},
	"radio-module-unusable":      {"Das Funkmodul {device} ist nicht nutzbar", "The radio module {device} is not usable"},
	"radio-firmware":             {"Neuere Firmware für das Funkmodul {device} liegt bereit ({newest})", "Newer firmware for the radio module {device} is on the system ({newest})"},
	"addon-update":               {"Addon-Update verfügbar: {list}", "Addon update available: {list}"},
	"system-update-available":    {"Systemupdate verfügbar: {version}", "System update available: {version}"},
	"system-update-health":       {"Nach dem Update auf {target} weicht etwas ab", "After the update to {target} something differs"},
	"device-update-ready":        {"Geräte-Firmware bereit zur Installation: {list}", "Device firmware ready to install: {list}"},
	"catalog-check":              {"Der Addon-Katalog konnte wiederholt nicht geladen werden", "The addon catalogue could not be loaded repeatedly"},
	"rpc-stalled":                {"Ein Schnittstellenprozess hängt: {interface}", "An interface process is stalled: {interface}"},
	"firewall":                   {"Die Firewall-Regeln sind nicht geladen", "The firewall rules are not loaded"},
	"classic-rpc-open":           {"Klassisches RPC ist ohne Anmeldung offen", "Classic RPC is open without authentication"},
	"journal-target":             {"Der Speicherort des Journals fehlt: es liegt im RAM", "The journal's location is missing: it is kept in RAM"},
	"journal-ram":                {"Das Journal liegt nur im RAM", "The journal is kept in RAM only"},
	"journal-sync":               {"Die letzte Kopie des Journals ist fehlgeschlagen", "The last copy of the journal failed"},
	"store-target":               {"Der USB-Stick für die Datenbank fehlt oder die Kopie ist fehlgeschlagen", "The USB stick for the database is missing or the copy failed"},
	"legacy-session":             {"Addon bekommt die Sitzung in der URL: {list}", "Addon receives the session in its URL: {list}"},
	"console-reset":              {"Ein Zugang wurde an der Konsole zurückgesetzt", "Access was reset on the console"},
	"bootloader-update":          {"Ein Bootloader-Update liegt bereit", "A bootloader update is available"},
}

// HasTitle reports whether id has a title of its own (the test that every warning raised has one).
func HasTitle(id string) bool {
	if id == AddonNoticeID {
		return true // the addon's own words
	}
	_, ok := titles[id]
	return ok
}

// Title is the warning's short title {de, en}; an addon's notice carries its own (prefixed with the
// addon's name), and an id without a title is named by itself (with a variant other than plain).
func Title(w Warning) map[string]string {
	out := map[string]string{}
	w.Params = plainParams(w.Params)
	if w.ID == AddonNoticeID {
		for _, l := range []string{"de", "en"} {
			t := paramText(w.Params["title"], l)
			if t == "" {
				t = w.Variant
			}
			if a := paramText(w.Params["addon_name"], l); a != "" {
				t = a + ": " + t
			} else if a := paramText(w.Params["addon"], l); a != "" {
				t = a + ": " + t
			}
			out[l] = t
		}
		return out
	}
	t, ok := titles[w.ID+":"+w.Variant]
	if !ok {
		t, ok = titles[w.ID]
	}
	if !ok {
		s := w.ID
		if w.Variant != "" && w.Variant != "plain" {
			s += " (" + w.Variant + ")"
		}
		return map[string]string{"de": s, "en": s}
	}
	out["de"], out["en"] = fillTitle(t[0], "de", w), fillTitle(t[1], "en", w)
	return out
}

func fillTitle(s, lang string, w Warning) string {
	fill := func(name string) string {
		switch name {
		case "list":
			if l := listOf(w.Params); l != "" {
				return l
			}
			return w.Variant
		case "variant":
			return w.Variant
		}
		return paramText(w.Params[name], lang)
	}
	for {
		i := strings.IndexByte(s, '{')
		if i < 0 {
			break
		}
		j := strings.IndexByte(s[i:], '}')
		if j < 0 {
			break
		}
		s = s[:i] + "\x00" + fill(s[i+1:i+j]) + "\x01" + s[i+j+1:]
	}
	// a placeholder that stayed empty takes its brackets and its separator with it
	for _, empty := range []string{" (\x00\x01)", ": \x00\x01", " \x00\x01", "\x00\x01"} {
		s = strings.ReplaceAll(s, empty, "")
	}
	return strings.TrimSpace(strings.NewReplacer("\x00", "", "\x01", "").Replace(s))
}

// paramText is a param as text: a string, a {de, en} object (the language asked for, else English,
// else German), a number or a boolean.
func paramText(v any, lang string) string {
	switch x := v.(type) {
	case string:
		return x
	case map[string]string:
		for _, l := range []string{lang, "en", "de"} {
			if s := x[l]; s != "" {
				return s
			}
		}
	case map[string]any:
		for _, l := range []string{lang, "en", "de"} {
			if s, ok := x[l].(string); ok && s != "" {
				return s
			}
		}
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	}
	return ""
}

// listOf joins the names of the first list of things the params carry.
func listOf(params map[string]any) string {
	for _, k := range []string{"addons", "units", "updates", "disks", "devices", "sticks"} {
		names := namesOf(params[k])
		if len(names) > 0 {
			return strings.Join(names, ", ")
		}
	}
	return ""
}

// plainParams is the params as a client reads them: their JSON, decoded (a struct list becomes a
// list of objects).
func plainParams(p map[string]any) map[string]any {
	if len(p) == 0 {
		return p
	}
	b, err := json.Marshal(p)
	if err != nil {
		return p
	}
	var out map[string]any
	if json.Unmarshal(b, &out) != nil {
		return p
	}
	return out
}

// namesOf names the things of a list: a string each, or an object's name, unit, label, model, id,
// address or device.
func namesOf(v any) []string {
	l, ok := v.([]any)
	if !ok {
		return nil
	}
	var names []string
	for _, e := range l {
		switch x := e.(type) {
		case string:
			names = append(names, x)
		case map[string]any:
			for _, f := range []string{"name", "unit", "label", "model", "id", "address", "device"} {
				if s, ok := x[f].(string); ok && s != "" {
					names = append(names, s)
					break
				}
			}
		}
	}
	return names
}
