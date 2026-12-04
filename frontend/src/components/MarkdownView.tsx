import React from "react";
import { ExternalLink } from "lucide-react";
import { cn } from "../lib/utils";
import {
  parseMarkdownBlocks,
  type ListBlock,
  type MarkdownBlock,
} from "../lib/markdownParser";

interface MarkdownViewProps {
  content: string;
  className?: string;
}

function getUnorderedListStyleClass(depth: number): string {
  if (depth === 0) return "list-disc";
  if (depth === 1) return "list-[circle]";
  return "list-[square]";
}

function renderList(block: ListBlock, key: string, depth = 0): React.ReactNode {
  const listClass = cn(
    "pl-6 text-base text-graphite-200 leading-relaxed",
    depth === 0 ? "my-2.5 space-y-1.5" : "mt-1.5 space-y-1",
    block.ordered ? "list-decimal" : getUnorderedListStyleClass(depth),
  );

  const items = block.items.map((item, idx) => (
    <li key={`${key}-item-${idx}`} className="leading-relaxed">
      {renderInline(item.text)}
      {item.children.map((child, childIdx) =>
        renderList(child, `${key}-item-${idx}-child-${childIdx}`, depth + 1),
      )}
    </li>
  ));

  if (block.ordered) {
    return (
      <ol key={key} start={block.start !== 1 ? block.start : undefined} className={listClass}>
        {items}
      </ol>
    );
  }

  return (
    <ul key={key} className={listClass}>
      {items}
    </ul>
  );
}

function renderBlock(block: MarkdownBlock, idx: number): React.ReactNode {
  switch (block.type) {
    case "code":
      return (
        <div
          key={`code-${idx}`}
          className="my-4 rounded-md bg-graphite-950 border border-graphite-800 overflow-hidden"
        >
          {block.lang && (
            <div className="px-3.5 py-1.5 bg-graphite-900/80 border-b border-graphite-800 text-xs font-mono text-graphite-400">
              {block.lang}
            </div>
          )}
          <pre className="p-3.5 text-log font-mono text-emerald-400 overflow-x-auto whitespace-pre leading-relaxed">
            {block.content}
          </pre>
        </div>
      );

    case "table":
      return (
        <div key={`table-${idx}`} className="overflow-x-auto my-4 rounded border border-graphite-800">
          <table className="w-full text-left text-sm border-collapse">
            <thead>
              <tr className="bg-graphite-900 border-b border-graphite-800">
                {block.headers.map((col, colIdx) => (
                  <th key={colIdx} className="p-3 font-semibold text-graphite-100 text-sm">
                    {renderInline(col)}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody className="divide-y divide-graphite-800/60 bg-graphite-950/40">
              {block.rows.map((row, rIdx) => (
                <tr key={rIdx} className="hover:bg-graphite-900/30 transition-colors">
                  {row.map((cell, cIdx) => (
                    <td key={cIdx} className="p-3 text-graphite-200 font-mono text-log">
                      {renderInline(cell)}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      );

    case "hr":
      return <hr key={`hr-${idx}`} className="my-5 border-graphite-800" />;

    case "heading":
      if (block.level === 1) {
        return (
          <h1
            key={`h1-${idx}`}
            className="text-2xl font-bold text-white mt-6 mb-3 pb-2 border-b border-graphite-800 tracking-tight"
          >
            {renderInline(block.text)}
          </h1>
        );
      }
      if (block.level === 2) {
        return (
          <h2
            key={`h2-${idx}`}
            className="text-xl font-bold text-white mt-6 mb-3 pb-1.5 border-b border-graphite-800 tracking-tight"
          >
            {renderInline(block.text)}
          </h2>
        );
      }
      if (block.level === 3) {
        return (
          <h3
            key={`h3-${idx}`}
            className="text-lg font-semibold text-white mt-5 mb-2 tracking-tight"
          >
            {renderInline(block.text)}
          </h3>
        );
      }
      return (
        <h4
          key={`h4-${idx}`}
          className="text-base font-semibold text-graphite-100 mt-4 mb-2 tracking-tight"
        >
          {renderInline(block.text)}
        </h4>
      );

    case "blockquote":
      return (
        <blockquote
          key={`quote-${idx}`}
          className="my-3 border-l-2 border-indigo-500 bg-indigo-950/20 px-4 py-2.5 rounded-r text-base text-graphite-200 leading-relaxed italic space-y-1.5"
        >
          {block.lines.map((quoteLine, lineIdx) => (
            <p key={lineIdx} className="leading-relaxed">
              {renderInline(quoteLine)}
            </p>
          ))}
        </blockquote>
      );

    case "list":
      return renderList(block, `list-${idx}`, 0);

    case "paragraph":
      return (
        <p key={`p-${idx}`} className="text-base text-graphite-200 leading-relaxed my-2">
          {renderInline(block.text)}
        </p>
      );
  }
}

export default function MarkdownView({ content, className }: MarkdownViewProps) {
  if (!content) return null;

  const blocks = parseMarkdownBlocks(content);
  return <div className={cn("space-y-1.5", className)}>{blocks.map(renderBlock)}</div>;
}

// Inline formatting helper (code, bold-italic, bold, italic, links)
function renderInline(text: string): React.ReactNode {
  const parts: React.ReactNode[] = [];
  let remaining = text;
  let keyIdx = 0;

  while (remaining.length > 0) {
    // Inline code `...`
    const codeMatch = remaining.match(/^`([^`]+)`/);
    if (codeMatch) {
      parts.push(
        <code
          key={keyIdx++}
          className="px-1.5 py-0.5 rounded bg-graphite-900 border border-graphite-800 text-log font-mono text-emerald-400"
        >
          {codeMatch[1]}
        </code>,
      );
      remaining = remaining.slice(codeMatch[0].length);
      continue;
    }

    // Bold + Italic ***...***
    const boldItalicMatch = remaining.match(/^\*\*\*([^*]+)\*\*\*/);
    if (boldItalicMatch) {
      parts.push(
        <strong key={keyIdx++} className="font-semibold italic text-white">
          {renderInline(boldItalicMatch[1])}
        </strong>,
      );
      remaining = remaining.slice(boldItalicMatch[0].length);
      continue;
    }

    // Bold **...**
    const boldMatch = remaining.match(/^\*\*([^*]+)\*\*/);
    if (boldMatch) {
      parts.push(
        <strong key={keyIdx++} className="font-semibold text-white">
          {renderInline(boldMatch[1])}
        </strong>,
      );
      remaining = remaining.slice(boldMatch[0].length);
      continue;
    }

    // Italic *...*
    const italicMatch = remaining.match(/^\*([^*]+)\*/);
    if (italicMatch) {
      parts.push(
        <em key={keyIdx++} className="italic text-graphite-200">
          {renderInline(italicMatch[1])}
        </em>,
      );
      remaining = remaining.slice(italicMatch[0].length);
      continue;
    }

    // Link [text](url) supporting balanced parentheses inside URLs
    const linkMatch = remaining.match(/^\[([^\]]+)\]\(((?:[^()\s]+|\([^()\s]*\))+)\)/);
    if (linkMatch) {
      const href = linkMatch[2];
      const isExternal = /^https?:\/\//i.test(href);
      parts.push(
        <a
          key={keyIdx++}
          href={href}
          target="_blank"
          rel="noopener noreferrer"
          className="inline-flex items-center gap-1 text-indigo-400 hover:text-indigo-300 underline underline-offset-2"
        >
          <span>{linkMatch[1]}</span>
          {isExternal && <ExternalLink className="w-3 h-3 inline shrink-0" />}
        </a>,
      );
      remaining = remaining.slice(linkMatch[0].length);
      continue;
    }

    // Plain text until next special character
    const nextSpecial = remaining.search(/[`*[]/);
    if (nextSpecial === -1) {
      parts.push(remaining);
      break;
    } else if (nextSpecial === 0) {
      // Special character wasn't part of a valid match, consume 1 char
      parts.push(remaining[0]);
      remaining = remaining.slice(1);
    } else {
      parts.push(remaining.slice(0, nextSpecial));
      remaining = remaining.slice(nextSpecial);
    }
  }

  return <>{parts}</>;
}
