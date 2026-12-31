# Email templates

Edit the short Inky files in this folder. Docker builds the private theme tree in the image. Contact uses the shared styles and `frontend/default/emails/contact.scss`. See [the build and contact form guide](../../../docs/frontend.md#build-email-templates).

## Dispatch

Create an email in Studio, select **Foundation Inky - Dispatch**, save and edit the headline, story, team update and tip. Set the subject for the title and hidden preview text. The unsubscribe link appears when the sending application supplies Data.UnsubscribeURL. Replace the example.org button URL before real delivery.

Edit `templates/site/emails/dispatch.inky.html` and `frontend/default/email.scss` (see [frontend build](../../../frontend/README.md)) and run `sh scripts/build-email.sh` from the project root with [Foundation Inky v2.0.0-beta.11](https://github.com/foundation/inky/releases/tag/v2.0.0-beta.11) on PATH or set INKY_BIN to its absolute path. Reload templates in Studio or restart. Commit only the sources. Set `TONKAGO_THEMES_DIR=./var/build/themes` for local runs.

The build inlines CSS and creates responsive columns and static Outlook fallbacks. Keep the button label and URL static for VML. Inky may warn about rounded corners in Outlook. Test your target mail clients before sending a campaign.

Hybrid rows use zero-size type between columns. Keep a nonzero font size on wrappers around dynamic fields. Inky cannot inline styles into paragraphs added later by the CMS.
