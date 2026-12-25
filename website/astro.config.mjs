import { defineConfig } from 'astro/config';
import panes from './src/lib/panes.mjs';
import examples from './src/lib/examples.mjs';

// The site is served from https://rufreakde.github.io/yaml-dom/.
export default defineConfig({
  site: 'https://rufreakde.github.io',
  base: '/yaml-dom',
  trailingSlash: 'always',
  markdown: {
    // The colours of VS Code's own dark theme.
    shikiConfig: { theme: 'dark-plus' },
    remarkPlugins: [examples],
    rehypePlugins: [panes],
  },
});
