---
title: yamldom.config.yaml
summary: The settings of the compiler for one Project - how deep folders may nest, which Standard library packages are on, how names are spelt in HTML, and which commands turn SCSS or TypeScript into CSS and JavaScript.
order: 18
group: Files
pane: Example
---

## What it is

`yamldom.config.yaml` lies beside `index.yaml`. Everything that changes how a Project is built is written in the Project's own files, and the settings that are not part of a page are written here. `yamldom init` creates the file with every setting spelled out.

Its keys are plain lowercase words without `$`: the whole file belongs to yamldom, so there is nothing to tell apart.

| Setting | Value | When left out |
|---|---|---|
| `depth` | a whole number above zero | `10` |
| `stdlib` | a list of package names | `html5` only |
| `names` | a map from a yamldom name to its HTML spelling | no overrides |
| `preprocess` | a map from a file ending to a command | files are used as they are |

A setting that is not one of these four is an error, as is a value of the wrong shape.

## `depth`

How many folders deep a Project may nest, counted from the folder that holds `index.yaml`. A folder deeper than the limit is an error. The limit keeps a Project easy to find your way in.

The environment variable `YAML_DOM_PROJ_DEPTH` overrides the setting for one run:

```sh
YAML_DOM_PROJ_DEPTH=12 yamldom build
```

## `stdlib`

Which packages of the Standard library the Project uses.

| Package | Gives |
|---|---|
| `html5` | Every HTML Element. Always on, listed or not |
| `svg` | Inline SVG: `svg` and everything inside it |
| `mathml` | MathML: `math` and everything inside it |

The Standard library is part of the yamldom program. Listing a package downloads nothing; it only allows the Elements. [Spec](../spec/) describes how SVG and MathML are written.

## `names`

yamldom turns a camelCase name into its HTML spelling by putting a hyphen before every capital letter and making it lowercase: `ariaLabel` becomes `aria-label`. `names` overrides that rule for the names you list:

```yaml
names:
  dataUserID: data-user-id      # the rule alone would write data-user-i-d
```

The mapping is used for attribute names, for Design tokens (`colorBrand` to `--color-brand`) and for the descriptors of `fonts`. Keep it one-to-one: two names with the same HTML spelling would write the same attribute twice.

## `preprocess`

yamldom never reads the content of a stylesheet or a script. When one is written in a language a browser does not run, `preprocess` names the command that translates it. The key is a file ending with its dot, the value is the command:

```yaml
preprocess:
  .scss: sass --no-source-map ${in} ${out}
  .ts: esbuild ${in} --outfile=${out}
```

In the command, `${in}` is replaced by the source file and `${out}` by the file the command must write. A Component then simply names the real source:

```yaml
$style: styles/card.scss
$script: scripts/card.ts
```

- The command is run as written, once per file, during every build, `yamldom watch` included. Under `watch` its output is kept, and it runs again only when a file in the source's top folder (`styles/`, `scripts/`) has changed.
- A translated script is written to `dist/` with the ending `.js`. Translated stylesheets are merged into `dist/styles.css` like any other.
- The program must be installed and on the PATH. yamldom installs nothing.
- **If the program is not installed**, the build goes on with a warning and the files of that ending are left out of the site.
- **If the command fails**, the build stops. What the command printed is shown untouched, above the Problem.
- A stylesheet may pull in its neighbours with the language's own import (`@use` in SCSS). That is also how two Components share rules, since a stylesheet file can belong to only one Component.
- An editor never runs these commands.

## Without a config file

A Project builds without the file: the depth limit is 10, only `html5` is on, names follow the rule, and nothing is preprocessed. Writing the file anyway, as `init` does, keeps those facts visible in the Project.

<!-- pane -->

## A config file

@file ref-config yamldom.config.yaml

The Component uses a name the rule would get wrong, and one it gets right:

@file ref-config components/user.comp.yaml

@output ref-config

## Wrong settings

@file ref-config-broken yamldom.config.yaml

@problems ref-config-broken
