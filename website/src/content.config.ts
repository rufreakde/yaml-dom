import { defineCollection, z } from 'astro:content';
import { glob } from 'astro/loaders';

// Every documentation page is a Markdown file under src/content/docs. Its
// folder is the part of the site it belongs to.
const docs = defineCollection({
  loader: glob({ pattern: '**/*.md', base: './src/content/docs' }),
  schema: z.object({
    title: z.string(),
    // One sentence under the title, and the page's description for search engines.
    summary: z.string().optional(),
    // The position within its part of the sidebar.
    order: z.number().default(100),
    // The label of the right-hand pane, on a page that has one.
    pane: z.string().default('Result'),
    // Small tags beside the title, such as "keyword".
    tags: z.array(z.string()).default([]),
    // A sub-heading in the sidebar that pages of one kind share.
    group: z.string().optional(),
    // Written by tools/docsgen, so there is no source file to edit.
    generated: z.boolean().default(false),
  }),
});

export const collections = { docs };
