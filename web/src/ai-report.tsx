import Markdown from 'react-markdown'
import remarkGfm from 'remark-gfm'

function reportURL(value: string) {
  try {
    const url = new URL(value)
    return url.protocol === 'http:' || url.protocol === 'https:' ? url.href : undefined
  } catch {
    return undefined
  }
}

export function AIReport({ content }: { content: string }) {
  return <div className="ai-report">
    <Markdown
      remarkPlugins={[remarkGfm]}
      skipHtml
      urlTransform={reportURL}
      components={{
        a: ({ href, children }) => href
          ? <a href={href} target="_blank" rel="noopener noreferrer">{children}</a>
          : <span>{children}</span>,
        img: ({ alt }) => <span className="ai-report-image">{alt ? `[图片：${alt}]` : '[图片]'}</span>,
        table: ({ children }) => <div className="ai-report-table" role="region" aria-label="报告表格" tabIndex={0}><table>{children}</table></div>,
      }}
    >{content}</Markdown>
  </div>
}
