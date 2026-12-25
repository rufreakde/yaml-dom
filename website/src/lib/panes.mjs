// Gives a documentation page its shape.
//
// 1. The title, the tags and the summary from the page's front matter are put
//    at the top of the page, so no page repeats them in its text.
//
// 2. A page that contains the line
//
//      <!-- pane -->
//
//    is shown as two panes side by side: what is above the line on the left
//    (the explanation), what is below it on the right (the result). A page
//    without the line is one wide pane.
export default function panes() {
  const isMarker = (node) =>
    (node.type === 'comment' && node.value.trim() === 'pane') ||
    (node.type === 'raw' && /^<!--\s*pane\s*-->$/.test(node.value.trim()));
  const el = (tagName, properties, children) => ({ type: 'element', tagName, properties, children });
  const text = (value) => ({ type: 'text', value });

  return (tree, file) => {
    const front = file.data?.astro?.frontmatter ?? {};
    const head = [];
    if (front.title) {
      const chips = (front.tags ?? []).map((tag) => el('span', { className: ['chip'] }, [text(tag)]));
      const keyword = String(front.title).startsWith('$');
      head.push(el('h1', { className: keyword ? ['kw'] : [] }, [text(String(front.title)), ...chips]));
    }
    if (front.summary) head.push(el('p', { className: ['summary'] }, [text(String(front.summary))]));
    tree.children = [...head, ...tree.children];

    const at = tree.children.findIndex(isMarker);
    if (at < 0) return;
    tree.children = [
      el('div', { className: ['pane-left'] }, tree.children.slice(0, at)),
      el('div', { className: ['pane-right'] }, tree.children.slice(at + 1)),
    ];
  };
}
