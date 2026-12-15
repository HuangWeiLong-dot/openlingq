/** The documentation's props, as handlers/docspages renders them. */

export interface DocsNode {
    type: 'page' | 'folder' | 'separator';
    title: string;
    url?: string;
    icon?: string;
    /** A folder's own index page. */
    overview?: boolean;
    children?: DocsNode[];
}

export interface DocsHeading {
    depth: number;
    text: string;
    id: string;
}

export interface DocsPage {
    /** The MDX file, relative to resources/docs. */
    file: string;
    /** The page's language: the reader's, else English. */
    locale: string;
    title: string;
    description: string;
    url: string;
    markdownUrl: string;
    editUrl: string;
    toc: DocsHeading[] | null;
}

export interface DocsSite {
    title: string;
    tree: DocsNode[];
    /** The server's public URL. */
    origin: string;
}

export interface DocsLink {
    title: string;
    url: string;
}

export interface SearchEntry {
    url: string;
    page: string;
    heading?: string;
    text: string;
}
