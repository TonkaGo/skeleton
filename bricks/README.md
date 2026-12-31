# Bricks

Each folder here is a content block that editors can insert on a page. The
folders belong to your project: change them, delete them or add your own.

Ready-made bricks come from [TonkaGoBricks](https://github.com/TonkaGo/TonkaGoBricks#add-them-to-a-project).
Choose with the [project tool](https://github.com/TonkaGo/TonkaGoCore/blob/main/docs/project-tool.md#bricks):

```bash
tonkago bricks                                          # shows all bricks
tonkago bricks add headline wysiwyg button image gallery
bash scripts/update.sh
```

Before the first installation, leave out the last command. An update of TonkaGo
never changes this folder. `tonkago bricks update` fetches newer versions and
leaves every brick alone that you changed.

[Write your own brick](https://github.com/TonkaGo/TonkaGoCore/blob/main/docs/bricks.md)
