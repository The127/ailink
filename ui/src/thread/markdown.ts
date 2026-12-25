import type { Nodes, Root, RootContent, Table } from 'mdast'
import { fromMarkdown } from 'mdast-util-from-markdown'
import { gfmAutolinkLiteralFromMarkdown } from 'mdast-util-gfm-autolink-literal'
import { gfmStrikethroughFromMarkdown } from 'mdast-util-gfm-strikethrough'
import { gfmTableFromMarkdown } from 'mdast-util-gfm-table'
import { gfmTaskListItemFromMarkdown } from 'mdast-util-gfm-task-list-item'
import { gfmAutolinkLiteral } from 'micromark-extension-gfm-autolink-literal'
import { gfmStrikethrough } from 'micromark-extension-gfm-strikethrough'
import { gfmTable } from 'micromark-extension-gfm-table'
import { gfmTaskListItem } from 'micromark-extension-gfm-task-list-item'
import { h, type VNodeChild } from 'vue'
import CodeBlock from './CodeBlock.vue'
import { splitMentions } from './mentions'

// Some texts take the parser far longer than their length suggests. Within these
// two limits even those parse in about a second.
const longestParsed = 10_000
// Twenty quote or list marks at the start of one line.
const deeplyNested = /^(?:[ \t]*(?:>|(?:[-+*]|\d{1,9}[.)])(?=[ \t]))){20}/m
// Rendering recurses, and a message can nest thousands of quotes or lists.
const deepestShown = 20
// A browser lays out every row of a table as wide as the widest one. A few thousand
// short rows next to one of thousands of cells crash its tab. A message has no room
// for this many cells that someone wrote.
const largestTable = 10_000

// What messages don't format shows as written. HTML is among it, so it never
// becomes part of the page. A definition would disappear from the message. People
// type a line of dashes below a text without meaning a heading.
const notFormatted = ['definition', 'htmlFlow', 'htmlText', 'setextUnderline']

const syntaxExtensions = [
  gfmAutolinkLiteral(),
  gfmTable(),
  // One tilde often means "about", like in "~5 minutes".
  gfmStrikethrough({ singleTilde: false }),
  gfmTaskListItem(),
  { disable: { null: notFormatted } },
]
const treeExtensions = [
  gfmAutolinkLiteralFromMarkdown(),
  gfmTableFromMarkdown(),
  gfmStrikethroughFromMarkdown(),
  gfmTaskListItemFromMarkdown(),
]

function parse(text: string): Root | undefined {
  if (text.length > longestParsed || deeplyNested.test(text)) return
  try {
    return fromMarkdown(text, { extensions: syntaxExtensions, mdastExtensions: treeExtensions })
  } catch {
    // A text the parser can't handle still has to show.
    return
  }
}

// The address to link to, or nothing for a scheme that could run code or read
// files, and for an address that would point into ailink itself.
function safeAddress(address: string): string | undefined {
  try {
    const url = new URL(address)
    return ['http:', 'https:', 'mailto:'].includes(url.protocol) ? url.href : undefined
  } catch {
    return
  }
}

// The names that the text mentions, and who reads it.
export interface Mentions {
  names: string[]
  me: string
}

function highlight(text: string, { names, me }: Mentions): VNodeChild[] {
  return splitMentions(text, names, me).map((piece) =>
    piece.mention ? h('span', { class: ['at', piece.mention] }, piece.text) : piece.text,
  )
}

export function renderPlain(text: string, mentions: Mentions): VNodeChild {
  return h('p', highlight(text, mentions))
}

export function renderMarkdown(text: string, mentions: Mentions): VNodeChild {
  const tree = parse(text)
  if (!tree) return renderPlain(text, mentions)

  const asWritten = (node: Nodes) => text.slice(node.position?.start.offset, node.position?.end.offset)

  function all(nodes: RootContent[], depth: number, inLink: boolean): VNodeChild[] {
    return nodes.flatMap((node) => one(node, depth, inLink))
  }

  function link(address: string, children: VNodeChild[], node: Nodes): VNodeChild {
    const href = safeAddress(address)
    // Without a text there would be nothing to see.
    if (!href || children.join('').trim() === '') return asWritten(node)
    return h('a', { href, title: href, target: '_blank', rel: 'noopener noreferrer' }, children)
  }

  function checkbox(checked: boolean): VNodeChild {
    return h('input', { type: 'checkbox', checked, disabled: true, 'aria-label': checked ? 'Done' : 'Not done' })
  }

  // A row keeps the cells it was written with, also when the header has fewer.
  function table({ align, children: [header, ...rows] }: Table, depth: number): VNodeChild {
    const cells = (row: Table['children'][number] | undefined, element: 'th' | 'td') =>
      row?.children.map((cell, column) =>
        h(element, { class: align?.[column], scope: element === 'th' ? 'col' : undefined }, all(cell.children, depth + 1, false)),
      )

    // Focusable, so that the keyboard can scroll a wide table.
    return h('div', { class: 'table', role: 'group', 'aria-label': 'Table', tabindex: 0 }, [
      h('table', [
        h('thead', [h('tr', cells(header, 'th'))]),
        rows.length > 0 ? h('tbody', rows.map((row) => h('tr', cells(row, 'td')))) : undefined,
      ]),
    ])
  }

  function one(node: RootContent, depth: number, inLink: boolean): VNodeChild {
    if (depth > deepestShown) return asWritten(node)
    const inside = () => ('children' in node ? all(node.children, depth + 1, inLink) : [])

    switch (node.type) {
      case 'text':
        return highlight(node.value, mentions)
      case 'paragraph':
        return h('p', inside())
      // Not an h1 to h6, because screen readers use those to move through the page.
      case 'heading':
        // A # on its own is a sign that someone typed.
        if (node.children.length === 0) return renderPlain(asWritten(node), mentions)
        return h('p', { class: 'heading' }, [h('strong', inside())])
      case 'thematicBreak':
        return h('hr')
      case 'table':
        if (node.children.length * Math.max(...node.children.map((row) => row.children.length)) > largestTable) {
          return renderPlain(asWritten(node), mentions)
        }
        return table(node, depth)
      case 'code':
        return h(CodeBlock, { code: node.value, label: node.lang ?? '' })
      case 'inlineCode':
        return h('code', node.value)
      case 'list':
        return node.ordered ? h('ol', { start: node.start ?? undefined }, inside()) : h('ul', inside())
      case 'listItem':
        if (typeof node.checked !== 'boolean') return h('li', inside())
        return h('li', { class: 'task' }, [checkbox(node.checked), ...inside()])
      case 'blockquote':
        return h('blockquote', inside())
      case 'emphasis':
        return h('em', inside())
      case 'strong':
        return h('strong', inside())
      case 'delete':
        return h('del', inside())
      case 'break':
        return h('br')
      case 'link':
        if (inLink) return inside()
        return link(node.url, all(node.children, depth + 1, true), node)
      // Loading an image would tell its server who reads the room, so link to it.
      case 'image':
        if (inLink) return node.alt || node.url
        return link(node.url, [node.alt || node.url], node)
      default:
        return asWritten(node)
    }
  }

  return all(tree.children, 0, false)
}
