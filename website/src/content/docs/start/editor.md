---
title: Your editor
summary: The yamldom program contains a language server, so an editor can show mistakes as you type and complete names from your own data.
order: 3
---

## What you get

- **Problems as you type.** The same messages a build prints, shown on the line before you save, with a one-click fix where the fix is mechanical.
- **Completion.** The words of yamldom that fit the file you are in, your Components, their Inputs and Slots, HTML Elements and attributes. Inside `${…}` it lists the names you can read, each with a sample of its real value.
- **Hover.** Point at a `${…}` to see what it will actually say.
- **Go to definition.** From a use to its Component, from an Input to where it is declared.

While it serves an editor, yamldom never goes online, never runs another program and never writes a file.

## VS Code

Install yamldom first, so that `yamldom` is on your PATH. Then download `yamldom-vscode-<version>.vsix` from the [releases](https://github.com/rufreakde/yaml-dom/releases) and install it:

```sh
code --install-extension yamldom-vscode-<version>.vsix
```

The extension is a thin wrapper that starts the `yamldom` you installed. If that program lives somewhere unusual, set `yamldom.path` in the settings.

Your files stay plain YAML; there is no new language to choose. A file gets help when it lies in a yamldom Project, and every other YAML file is left alone.

## Other editors

Any editor that speaks the Language Server Protocol can use the server. Start `yamldom lsp` for YAML files, and give it the folder that holds `index.yaml` as the root.

In Neovim:

```lua
vim.api.nvim_create_autocmd("FileType", {
  pattern = "yaml",
  callback = function(args)
    local root = vim.fs.root(args.buf, "index.yaml")
    if root then
      vim.lsp.start({ name = "yamldom", cmd = { "yamldom", "lsp" }, root_dir = root })
    end
  end,
})
```

## How it finds your Project

A file belongs to the nearest folder above it that is a yamldom Project: one whose `index.yaml` has a `$body`, `$head`, `$import` or `$state`, or that has a `yamldom.config.yaml`. Several Projects in one workspace work side by side.
