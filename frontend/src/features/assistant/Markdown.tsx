import { createElement, type ReactNode } from 'react'
import ReactMarkdown, { type Components } from 'react-markdown'
import remarkGfm from 'remark-gfm'

/**
 * Styles of the rendered answer. Elements use tokens only; nothing is raw HTML: `skipHtml` drops
 * tags the model writes, images are never loaded (a model-chosen URL would be a tracking pixel),
 * and links open in a new tab without giving the page back (`noopener`).
 */
function Link({ href, children }: { href?: string; children?: ReactNode }) {
  return (
    <a href={href} target="_blank" rel="noopener noreferrer" className="text-brand underline">
      {children}
    </a>
  )
}

function Table({ children }: { children?: ReactNode }) {
  return (
    <div className="overflow-x-auto">
      <table className="w-full border-collapse text-sm">{children}</table>
    </div>
  )
}

/** An element with fixed classes; react-markdown's syntax-tree `node` prop must not reach the DOM. */
function styled(tag: string, className: string) {
  return function Styled({ node, ...props }: { node?: unknown } & Record<string, unknown>) {
    void node
    return createElement(tag, { ...props, className })
  }
}

const components = {
  p: styled('p', 'leading-relaxed'),
  ul: styled('ul', 'ml-5 list-disc space-y-1'),
  ol: styled('ol', 'ml-5 list-decimal space-y-1'),
  strong: styled('strong', 'font-semibold'),
  h1: styled('h3', 'text-section-title'),
  h2: styled('h3', 'text-section-title'),
  h3: styled('h4', 'font-semibold'),
  blockquote: styled('blockquote', 'text-muted-foreground border-l-2 pl-3'),
  code: styled('code', 'bg-muted rounded px-1 py-0.5 text-sm'),
  pre: styled('pre', 'bg-muted overflow-x-auto rounded-md p-3 text-sm'),
  th: styled('th', 'border-b px-2 py-1 text-left font-medium'),
  td: styled('td', 'border-b px-2 py-1'),
  hr: styled('hr', 'border-t'),
  a: Link,
  img: () => null,
  table: Table,
} as unknown as Components // `styled` accepts any element's props; the map is checked by the render tests

/** Links written by the model: web pages, mail and paths inside the app; nothing else (no javascript:, data:, file:). */
function safeUrl(url: string): string {
  return /^(https?:\/\/|mailto:|\/(?!\/))/i.test(url) ? url : ''
}

export function Markdown({ children }: { children: string }) {
  return (
    <div className="flex flex-col gap-3 break-words">
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        skipHtml
        urlTransform={safeUrl}
        components={components}
      >
        {children}
      </ReactMarkdown>
    </div>
  )
}
