# Equality and list length are the only expressions

`$if` originally tested only whether a value was present, to keep YAML from turning into a programming language. Three example sites then hit the same wall independently: a list could not be filtered, counted or looked up, so one site spread comments over fifteen database columns and another stored the same facts in several data files. We added exactly two things, `==` and `!=` in `$if` and `${list.length}`, because together they remove those workarounds.

## Considered options

- **Stay with presence only.** Rejected: the workarounds it forced were worse than the feature.
- **A small expression language** (`<`, `>`, `and`, `or`, arithmetic, functions). Rejected: each addition is individually reasonable and there is no natural place to stop.
- **List keywords** such as a `$where` on `$each`. Rejected as a second mechanism: `$each` with an `$if` inside already expresses a filter.

## Consequences

- Filtering is written as an `$if` inside an `$each`.
- Ordering, slicing, ranges and formatting still belong in the data, where SQL does them well.
- Any proposal to add a further operator should be weighed against this record, not against the single case that prompted it.
