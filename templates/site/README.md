# Site-Templates (SSR)

Die Seitentemplates liegen unter `pages/`, das gemeinsame Seitenlayout in
`layout.html`. E-Mail-Templates liegen getrennt unter `emails/`; sie sind
vollständige HTML-Dokumente und können Editables wie `.Doc.Editable.Input` und
`.Doc.Editable.Wysiwyg` enthalten. `emails/newsletter.html` ist ein Ausgangspunkt.
Änderungen an Template-Dateien werden beim Neustart des Core geladen.
Personalisierung und Abmeldelinks für den Newsletter sind noch nicht
implementiert.
