# Video site reference

![The home page of this example](assets/preview.png)

The home page and watch page of an invented video site, "Tidepane", built to see how yamldom copes with a busy page. Only the kind of features and page organisation of a large video-sharing site were taken as a reference. The brand, channels, videos, people, comments, pictures (generated SVG), colours and layout are invented here. There is no short-video section and there are no video files.

```
yamldom watch examples/video-prototype
```

## What it covers

| Feature of such a site | How it is done here |
|---|---|
| Top bar: menu, brand, search, upload, notifications, account | `topBar`; the three panels are native `popover`s, no script |
| Collapsible side navigation | `appFrame` with `scripts/appFrame.js`; an overlay on narrow screens |
| Sections, subscribed channels, explore | `sideNav` filled by the `sidebar` Feature from a data file and two queries |
| Subscriptions, Library, History | `/?view=…`, filtered by `scripts/videoGrid.js` from what `localStorage` holds |
| Topic chips, live title search, "no results" | `videoGrid.js`, reading `data-` attributes on each card |
| Video cards with duration, avatar, two-line title, views, age, Live/New | `videoCard`, looped over `data/videos.query.yaml` |
| Watch page | `pages/watch.page.yaml`, one Document per video |
| Player | `<video controls>` with a generated poster and no source |
| Subscribe, like, dislike, share, save | `subscribeButton`, `videoActions`; all state in `localStorage` |
| Expanding description | `details` / `summary` |
| Comments | `commentList` and `comment`; the add field is `disabled` |
| Up next, without the current video | Every video is built into the list; `scripts/upNext.js` removes the current one and moves the same topic to the top |
| Channel pages | `pages/channel.page.yaml`, one Document per channel; the grid holds all videos and `videoGrid.js` hides the others |

The project is 22 Components, 8 Features, one Index and 2 looped Pages, and builds to 28 Documents (home, 20 videos, 7 channels). The catalogue is a SQLite database (`data/site.sqlite`, rebuilt from `data/site.seed.sql`; the command is at the top of that file).

`yamldom check` and `build` pass and the scripts pass `node --check`. The pages have not been tried in a browser yet.

Without JavaScript, channel pages show every video and "Up next" includes the current one.

## How it went

What worked well:

- **The Index is 41 lines** and reads as the page: frame, title, chips, grid.
- **One frame for three page types.** `features/shell.feature.yaml` holds the top bar and side navigation; each page fills `main`.
- **Looped Pages.** 27 Documents come from two short files.
- **A query row can be passed whole** as a `map` Input (`video: ${video}`), which keeps `pages/watch.page.yaml` short.
- **SQL covers much of what templates lack**: thousands separators, plurals, lower-casing, derived labels.
- **Missing values behave.** A `NULL` duration or badge drops through optional Inputs and `$if` with no special cases.
- **Checking against Specs** allows `popover`, `details` and `video` with confidence, and scoped styles let 22 stylesheets use bare `img`, `a` and `h2`.

Where the format struggled:

1. **A list cannot be filtered per Document.** A watch page cannot pick its video's comments, so `data/watch.query.yaml` pivots them into 15 columns and `features/comments.feature.yaml` repeats one block three times. Three comments is a hard limit.
2. **No lists inside a data item from a query.** Tags are `tag1`–`tag3` columns and three `li`s in `components/videoDescription.comp.yaml`.
3. **Channel pages and "Up next" fall back to the browser.** `pages/channel.page.yaml` ships all 20 cards on each of 7 pages; `scripts/videoGrid.js` and `scripts/upNext.js` do what a build-time filter would.
4. **No comparisons, and SQLite has no booleans.** `data/channels.query.yaml` produces `'true'`/`'false'`, the button label and `'hidden'`/`NULL` in SQL. Returning `0` for `hidden` would have hidden the element.
5. **No counting.** `notificationCount` in `data/site.data.yaml` is typed by hand next to the list it counts.
6. **Every field is passed by hand.** `features/videoFeed.feature.yaml` lists ten `name: ${video.name}` lines; `features/watchView.feature.yaml` is mostly the same. There is no way to spread a map into Inputs.
7. **Components cannot nest.** The subscribe button needs a Slot in both `channelOwner` and `channelHeader`, and its four Inputs are written out in two places.
8. **A plain script cannot share a helper.** Each `$script` file is copied alone, so `import "./helper.js"` builds and then fails to load. The `localStorage` readers are repeated in `scripts/`.
9. **Behaviour across Components has no owner.** `videoGrid.js` reads the search box in `topBar`, the title in `pageTitle`, the chips and the subscription defaults from the side navigation.
10. **Layout of a Slot needs a wrapper.** `components/appFrame.comp.yaml` has a `div` around the side Slot only so that it can be positioned and collapsed.
11. **An Element's name cannot be an Input.** `components/videoCard.comp.yaml` is always an `h2`, whatever page it is on.
12. **The page-wide reset is repeated** as `style: "margin: 0"` in the Index and both Pages.
13. **No inline SVG.** The icons are Unicode glyphs and the brand mark is a CSS shape.
14. **YAML flow maps bite on URLs.** `{ href: /?view=history }` is a parse error until quoted (`data/site.data.yaml`), and the reported line was one above the real one.

Not exercised: TypeScript, fonts, Packages.

## Fixed in the compiler since

Building this project exposed a compiler problem that is fixed now: a script that imports a neighbour (`import "./helper.js"`) built without error, but the neighbour was not copied to `dist/`, so the import failed in the browser. Plain script files in the same top folder are now copied alongside. The duplicated `localStorage` readers in `scripts/` could therefore be moved into one shared file.

## Added to the format since

Three of the struggles above led to changes in yamldom, and this project uses the reset:

- **Counting a list**: `${list.length}` is available; the hand-typed notification count could use it.
- **A page-wide baseline**: `reset: true` in the Index's `$head` replaced the `margin: 0` on every `$body`.
- **Equality in `$if`** (`==` and `!=`) now exists, so the channel pages and "Up next" could be filtered at build time instead of in the browser.

A Feature may also own a script now, which suits the scripts here that span several Components.
