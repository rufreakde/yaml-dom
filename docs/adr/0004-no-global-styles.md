# No global styles

Every stylesheet belongs to a Component and is scoped to that Component's root by the compiler; the Document has no global stylesheet. We chose this because global styles are what lead to clashing rules and `!important` everywhere. The rule is enforced by the compiler and not left as a convention, since a single unscoped `p { … }` in any file would otherwise break it.

## Consequences

- Design tokens (CSS custom properties and font declarations, no selectors) are the one exception, declared in the head. Without them, colours and fonts would be copied into every Component.
- Only Components the Document actually uses contribute styles, so unused imports add nothing to the output.
- Scoped styles can be merged safely into a single output stylesheet.
