# Bricks

Each folder here is a content block that editors can insert on a page. The
folders belong to your project: change them, delete them or add your own.

Ready-made bricks come from [TonkaGoBricks](https://github.com/TonkaGo/TonkaGoBricks#add-them-to-a-project).
Copy the ones you want:

```bash
git clone --depth 1 https://github.com/TonkaGo/TonkaGoBricks.git /tmp/bricks
cp -r /tmp/bricks/{headline,wysiwyg,button,image,gallery} bricks/
bash scripts/update.sh
```

Before the first installation, leave out the last command. An update of TonkaGo
never changes this folder.

[Write your own brick](https://github.com/TonkaGo/TonkaGoCore/blob/main/docs/bricks.md)
