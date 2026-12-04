export interface CodeBlock {
  type: "code";
  lang: string;
  content: string;
}

export interface TableBlock {
  type: "table";
  headers: string[];
  rows: string[][];
}

export interface HrBlock {
  type: "hr";
}

export interface HeadingBlock {
  type: "heading";
  level: 1 | 2 | 3 | 4;
  text: string;
}

export interface BlockquoteBlock {
  type: "blockquote";
  lines: string[];
}

export interface ListItemNode {
  text: string;
  children: ListBlock[];
}

export interface ListBlock {
  type: "list";
  ordered: boolean;
  start: number;
  items: ListItemNode[];
}

export interface ParagraphBlock {
  type: "paragraph";
  text: string;
}

export type MarkdownBlock =
  | CodeBlock
  | TableBlock
  | HrBlock
  | HeadingBlock
  | BlockquoteBlock
  | ListBlock
  | ParagraphBlock;

interface ListFrame {
  indent: number;
  list: ListBlock;
}

function measureIndent(rawIndent: string): number {
  let width = 0;
  for (const ch of rawIndent) {
    width += ch === "\t" ? 2 : 1;
  }
  return width;
}

export function parseMarkdownBlocks(content: string): MarkdownBlock[] {
  if (!content) return [];

  const lines = content.replace(/\r\n/g, "\n").split("\n");
  const blocks: MarkdownBlock[] = [];

  let inCodeBlock = false;
  let codeBlockLang = "";
  let codeBlockLines: string[] = [];

  let tableRows: string[][] = [];
  let blockquoteLines: string[] = [];
  let listStack: ListFrame[] = [];

  const flushTable = () => {
    if (tableRows.length === 0) return;
    const headers = tableRows[0].map((c) => c.trim());
    const rows = tableRows
      .slice(1)
      .filter((r) => !r.every((c) => /^[ -:]+$/.test(c)))
      .map((r) => r.map((c) => c.trim()));
    blocks.push({ type: "table", headers, rows });
    tableRows = [];
  };

  const flushBlockquote = () => {
    if (blockquoteLines.length === 0) return;
    blocks.push({ type: "blockquote", lines: blockquoteLines });
    blockquoteLines = [];
  };

  const flushList = () => {
    listStack = [];
  };

  const flushAllOpen = () => {
    flushTable();
    flushBlockquote();
    flushList();
  };

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];

    // Fenced code blocks ```
    if (line.trimStart().startsWith("```")) {
      if (inCodeBlock) {
        blocks.push({
          type: "code",
          lang: codeBlockLang,
          content: codeBlockLines.join("\n"),
        });
        codeBlockLines = [];
        codeBlockLang = "";
        inCodeBlock = false;
      } else {
        flushAllOpen();
        inCodeBlock = true;
        codeBlockLang = line.trimStart().slice(3).trim();
      }
      continue;
    }

    if (inCodeBlock) {
      codeBlockLines.push(line);
      continue;
    }

    // Markdown table rows (| ... | ... |)
    const trimmed = line.trim();
    if (trimmed.startsWith("|") && trimmed.endsWith("|") && trimmed.length >= 2) {
      flushBlockquote();
      flushList();
      const cells = trimmed.slice(1, -1).split("|");
      tableRows.push(cells);
      continue;
    } else if (tableRows.length > 0) {
      flushTable();
    }

    // Blank line
    if (!trimmed) {
      flushBlockquote();
      flushList();
      continue;
    }

    // Horizontal rule ---
    if (/^-{3,}$/.test(trimmed)) {
      flushAllOpen();
      blocks.push({ type: "hr" });
      continue;
    }

    // Headings (# to ####)
    const headingMatch = line.match(/^(#{1,4})\s+(.+)$/);
    if (headingMatch) {
      flushAllOpen();
      blocks.push({
        type: "heading",
        level: headingMatch[1].length as 1 | 2 | 3 | 4,
        text: headingMatch[2],
      });
      continue;
    }

    // Blockquote (> ...)
    const quoteMatch = line.match(/^>\s?(.*)$/);
    if (quoteMatch) {
      flushList();
      blockquoteLines.push(quoteMatch[1]);
      continue;
    } else if (blockquoteLines.length > 0) {
      flushBlockquote();
    }

    // Unordered or ordered list item (supports arbitrary leading indentation)
    const ulMatch = line.match(/^([ \t]*)[-*]\s+(.*)$/);
    const olMatch = ulMatch ? null : line.match(/^([ \t]*)(\d+)\.\s+(.*)$/);
    if (ulMatch || olMatch) {
      const indent = measureIndent(ulMatch ? ulMatch[1] : olMatch![1]);
      const ordered = Boolean(olMatch);
      const start = olMatch ? Number.parseInt(olMatch[2], 10) : 1;
      const text = ulMatch ? ulMatch[2] : olMatch![3];

      if (listStack.length === 0) {
        const rootList: ListBlock = {
          type: "list",
          ordered,
          start,
          items: [{ text, children: [] }],
        };
        blocks.push(rootList);
        listStack.push({ indent, list: rootList });
      } else {
        const top = listStack[listStack.length - 1];
        if (indent > top.indent) {
          const parentItem = top.list.items[top.list.items.length - 1];
          const childList: ListBlock = {
            type: "list",
            ordered,
            start,
            items: [{ text, children: [] }],
          };
          parentItem.children.push(childList);
          listStack.push({ indent, list: childList });
        } else {
          while (listStack.length > 1 && indent < listStack[listStack.length - 1].indent) {
            listStack.pop();
          }
          const current = listStack[listStack.length - 1];
          if (current.list.ordered !== ordered) {
            if (listStack.length === 1) {
              const nextRoot: ListBlock = {
                type: "list",
                ordered,
                start,
                items: [{ text, children: [] }],
              };
              blocks.push(nextRoot);
              listStack = [{ indent, list: nextRoot }];
            } else {
              listStack.pop();
              const parentFrame = listStack[listStack.length - 1];
              const parentItem = parentFrame.list.items[parentFrame.list.items.length - 1];
              const siblingList: ListBlock = {
                type: "list",
                ordered,
                start,
                items: [{ text, children: [] }],
              };
              parentItem.children.push(siblingList);
              listStack.push({ indent, list: siblingList });
            }
          } else {
            current.list.items.push({ text, children: [] });
          }
        }
      }
      continue;
    }

    // Standard paragraph
    flushList();
    blocks.push({ type: "paragraph", text: line });
  }

  // Flush any trailing open structures
  if (inCodeBlock) {
    blocks.push({
      type: "code",
      lang: codeBlockLang,
      content: codeBlockLines.join("\n"),
    });
  }
  flushAllOpen();

  return blocks;
}
