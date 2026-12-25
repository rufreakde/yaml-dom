---
title: Spec
summary: A Spec is the definition of one Element - its tag, its attributes, and what may be inside it. HTML, SVG and MathML come with Specs; you write one only for an Element of your own.
order: 16
group: Files
pane: Example
---

## What it is

Every Element a Component writes is checked against a Spec. For the Elements of HTML the Specs ship with yamldom, as the **Standard library**, and need no import: [HTML Elements](../../elements/html/) lists them. You write a Spec file when a page needs an Element the Standard library does not have, most often a custom element such as `<user-card>` that a script defines.

A Spec is a file in `specs/` whose name ends in `.spec.yaml`. It defines exactly one Element.

| Keyword | Holds | When left out |
|---|---|---|
| [`$name`](../../keywords/spec-keywords/) | The tag as it is written in the HTML: `user-card` | required |
| [`$void`](../../keywords/spec-keywords/) | `true` for an Element with no content and no closing tag, like `<br>` | `false` |
| [`$categories`](../../keywords/spec-keywords/) | Where the Element may be placed | `[flow, phrasing]`: wherever a `div` or a `span` may go |
| [`$attributes`](../../keywords/spec-keywords/) | The attributes it takes, each with a type | none of its own |
| [`$content`](../../keywords/content/) | What may be inside it | `flow`: any block or inline Element, and text |

## Using a custom Element

A Spec is imported by the Component that writes the Element, and by no other kind of file, since Elements are written only in Components:

```yaml
$import:
  userCard: specs/userCard.spec.yaml
```

The Element is then written under its **import name**, `userCard`, and comes out under its `$name`, `<user-card>`. From there on it is checked like any HTML Element.

## `$categories`

A list saying what kind of content the Element is, which decides where it may stand. The categories are those of the HTML standard:

| Category | Elements of this kind |
|---|---|
| `flow` | May stand where blocks stand: in `div`, `section`, `main` |
| `phrasing` | May stand inside a run of text: in `p`, `span`, `h1` |
| `heading` | Headings |
| `sectioning` | `section`, `article`, `nav`, `aside` |
| `embedded` | `img`, `video`, `svg` |
| `interactive` | `a`, `button`, `input` |
| `metadata` | Elements of the head |

An Element is allowed inside another when the parent's `$content` names one of its categories, or names its tag.

## `$content`

What may be inside the Element. Either one word or a list:

| Value | Allows |
|---|---|
| `flow` | Elements of category `flow`, and text |
| `phrasing` | Elements of category `phrasing`, and text |
| `text` | Text only |
| `transparent` | Anything |
| `none` | Nothing |
| a list, such as `[li, script, template]` or `[summary, flow]` | The Elements named by tag, and the Elements of the categories named |

Text is allowed when `flow`, `phrasing`, `text` or `transparent` is among the values. `$void: true` sets the content to `none`.

## `$attributes`

A map from attribute name to type. The types are `string`, `number`, `boolean`, `any`, and an `enum` of allowed texts; [Types](../../types/) describes each and what it writes.

```yaml
$attributes:
  href: string                              # short form
  size: { enum: [small, large] }            # one of these
  userId: { type: string, required: true }  # must be given
```

- The long form takes `type`, `enum`, `required` and `name`.
- Names are camelCase where the HTML has a hyphen, and the hyphens are put back for you: `userId` is written `user-id`. When the real spelling is something else, `name` gives it: `viewBox: { type: string, name: viewBox }`.
- These need not be declared, on any Element: HTML's global attributes (`id`, `class`, `hidden`, `title` and so on), and every name beginning with `data` or `aria`, and lowercase event handlers beginning with `on`.

## What is checked

For every Element in every Component:

- the Element exists: in the Standard library, or as a Spec the Component imports;
- each attribute is declared, or is a global one;
- each value has the attribute's type, and an `enum` value is one of those listed;
- every `required` attribute is there;
- each child is allowed by `$content`, and text is there only where text is allowed.

## The Standard library

The Standard library is part of the yamldom program, so it has the same version as the program and is never downloaded or pinned. It has three packages:

| Package | Holds | Available |
|---|---|---|
| `html5` | Every Element of HTML | always |
| `svg` | The Elements of inline SVG | when listed under `stdlib` in the config file |
| `mathml` | The Elements of MathML | when listed under `stdlib` in the config file |

The `html5` Specs are checked against the index of the WHATWG HTML Living Standard by a test of the compiler: Elements, categories, content and attributes. The `svg` and `mathml` Specs were written from those standards by hand and are not checked by machine.

## SVG and MathML

To write inline SVG or MathML, switch the package on in [yamldom.config.yaml](../config/): `stdlib: [html5, svg, mathml]`. Using `svg` or `math` without it is an error that says which line to add.

- **Elements keep the spelling of their standard**: `linearGradient`, `clipPath`, `feGaussianBlur`, `mfrac`. [SVG Elements](../../elements/svg/) and [MathML Elements](../../elements/mathml/) list them.
- **Attributes are camelCase keys**, and the Spec knows the real spelling: `viewBox` stays `viewBox`, `strokeWidth` becomes `stroke-width`, `xlinkHref` becomes `xlink:href`.
- **Position decides what a name means.** Inside `svg`, every name is an SVG Element, so `a`, `title`, `script` and `style` there are the SVG ones. Inside `math`, names are MathML. Inside `foreignObject`, names are HTML again.
- An HTML Element directly inside `svg` is therefore an error: `div` is not an SVG Element.
- For SVG and MathML, yamldom checks that each Element and attribute exists and that values have the right type. It does not yet check which SVG Element may contain which.

<!-- pane -->

## An Element of your own

@file ref-spec specs/userCard.spec.yaml

The Component imports the Spec and writes the Element under its import name:

@file ref-spec components/profile.comp.yaml

`userId` came out as `user-id`, and the boolean `compact` as a bare attribute:

@output ref-spec

## Breaking the Spec

A missing required attribute, a value outside the enum, and a `div` where only inline content is allowed:

@file ref-spec-broken components/profile.comp.yaml

@problems ref-spec-broken

## SVG and MathML

@file ref-svg yamldom.config.yaml

@file ref-svg components/figure.comp.yaml

@output ref-svg

Without the config file above, the same Component fails:

@problems ref-svg-broken
