// Colours the compiler's output the way a terminal shows it. Returns HTML.
export function escape(text) {
  return text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
}

export function colour(text) {
  return escape(text)
    .replace(/^(error)(:.*)$/gm, '<span class="e">$1</span><b>$2</b>')
    .replace(/^(warning)(:.*)$/gm, '<span class="w">$1</span><b>$2</b>')
    .replace(/^(help)(:)/gm, '<span class="h">$1</span>$2')
    .replace(/^( *\d* +\|| +--&gt;)/gm, '<span class="g">$1</span>')
    .replace(/(\^+(?: .*)?)$/gm, '<span class="m">$1</span>');
}

export function problemHTML(text) {
  return `<pre class="problem"><code>${colour(text)}</code></pre>`;
}
