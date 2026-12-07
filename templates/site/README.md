# Site-Templates (SSR)

Die Seitentemplates liegen unter `pages/`, das gemeinsame Seitenlayout in
`layout.html`. E-Mail-Templates liegen getrennt unter `emails/`; sie sind
vollständige HTML-Dokumente und können Editables wie `.Doc.Input` und
`.Doc.Wysiwyg` enthalten. `emails/newsletter.html` ist ein Ausgangspunkt.
Änderungen an Template-Dateien werden beim Neustart des Core geladen.
`emails/newsletter.html` zeigt einen Abmeldelink, wenn
`.Data.UnsubscribeURL` übergeben wird. Die Erstellung personalisierter
Newsletter-Snapshots ist vorbereitet, aber noch nicht an die
Studio-Bedienung und den automatischen Versand angeschlossen.

`pages/controller-demo.html` zeigt die Daten des im Projekt-Binary
registrierten lesenden Beispiel-Controllers. Die Objektliste enthält nur
veröffentlichte Objekte der Klasse `demo_article`. `pages/contact-demo.html`
demonstriert ein geschütztes POST-Formular und benötigt die Objektklasse
`demo_contact` mit den Feldern `name`, `email` und `message`. Neue Objekte
bleiben unveröffentlicht; E-Mails werden noch nicht versendet.

`pages/newsletter-demo.html` zeigt die Anmeldung mit ausdrücklicher
Zustimmung; `emails/newsletter-confirm.html` ist das zugehörige
Bestätigungstemplate für ein veröffentlichtes E-Mail-Dokument.
Konfiguration und Voraussetzungen stehen im Skeleton-README. Die
Newsletter-Warteschlange und der Massenversand fehlen noch.
