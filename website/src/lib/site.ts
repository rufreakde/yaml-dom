import { getCollection } from 'astro:content';

// The parts of the site, in the order they are listed.
export const PARTS = [
  { id: 'start', title: 'Start' },
  { id: 'guides', title: 'Guides' },
  { id: 'reference', title: 'Reference' },
  { id: 'problems', title: 'Problems' },
  { id: 'background', title: 'Background' },
];

export const REPO = 'https://github.com/rufreakde/yaml-dom';

const base = import.meta.env.BASE_URL.replace(/\/$/, '');

// url turns a path of the site into a link that works under the base path.
export function url(path = '') {
  const clean = path.replace(/^\/|\/$/g, '');
  return clean ? `${base}/${clean}/` : `${base}/`;
}

export interface Entry {
  id: string;
  part: string;
  title: string;
  href: string;
  order: number;
  group?: string;
}

// sidebar lists every page under its part, in order.
export async function sidebar() {
  const pages = await getCollection('docs');
  const entries: Entry[] = pages.map((page) => ({
    id: page.id,
    part: page.id.split('/')[0],
    title: page.data.title,
    href: url(page.id),
    order: page.data.order,
    group: page.data.group,
  }));
  return PARTS.map((part) => ({
    ...part,
    pages: entries
      .filter((entry) => entry.part === part.id)
      .sort((a, b) => a.order - b.order || a.title.localeCompare(b.title)),
  })).filter((part) => part.pages.length > 0);
}
