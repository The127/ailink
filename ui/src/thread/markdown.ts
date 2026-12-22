import type { Nodes, Root, RootContent } from 'mdast'
import { fromMarkdown } from 'mdast-util-from-markdown'
import { gfmAutolinkLiteralFromMarkdown } from 'mdast-util-gfm-autolink-literal'
import { gfmAutolinkLiteral } from 'micromark-extension-gfm-autolink-literal'
import { h, type VNodeChild } from 'vue'
import { splitMentions } from './mentions'

// Some texts take the parser far longer than their length suggests. Within these
// two limits even those parse in about a second.
const longestParsed = 10_000
// Twenty quote or list marks at the start of one line.
const deeplyNested = /^(?:[ \t]*(?:>|(?:[-+*]|\d{1,9}[.)])(?=[ \t]))){20}/m
// Rendering recurses, and a message can nest thousands of quotes or lists.
const deepestShown = 20

// What messages don't format shows as written. HTML is among it, so it never
// becomes part of the page. A definition would disappear from the message.
const notFormatted = ['definition', 'headingAtx', 'htmlFlow', 'htmlText', 'setextUnderline', 'thematicBreak']

function parse(text: string): Root | undefined {
  if (text.length > longestParsed || deeplyNested.test(text)) return
  try {
    return fromMarkdown(text, {
      extensions: [gfmAutolinkLiteral(), { disable: { null: notFormatted } }],
      mdastExtensions: [gfmAutolinkLiteralFromMarkdown()],
    })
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

// An @ at the start of a piece of text only counts if nothing but space comes
// before it, which is how the server decides who a message wakes.
function highlight(text: string, me: string, startsAfterSpace: boolean): VNodeChild[] {
  // The stand-in keeps an @ at the start from counting.
  const pieces = splitMentions(startsAfterSpace ? text : `.${text}`, me)
  if (!startsAfterSpace) pieces[0] = { text: pieces[0].text.slice(1) }
  return pieces.map((piece) => (piece.mention ? h('span', { class: ['at', piece.mention] }, piece.text) : piece.text))
}

export function renderPlain(text: string, me: string): VNodeChild {
  return h('p', highlight(text, me, true))
}

export function renderMarkdown(text: string, me: string): VNodeChild {
  const tree = parse(text)
  if (!tree) return renderPlain(text, me)

  const asWritten = (node: Nodes) => text.slice(node.position?.start.offset, node.position?.end.offset)

  function all(nodes: RootContent[], depth: number, inLink: boolean, startsBlock = false): VNodeChild[] {
    return nodes.flatMap((node, i) =>
      one(node, depth, inLink, i === 0 ? startsBlock : nodes[i - 1].type === 'break'),
    )
  }

  function link(address: string, children: VNodeChild[], node: Nodes): VNodeChild {
    const href = safeAddress(address)
    // Without a text there would be nothing to see.
    if (!href || children.join('').trim() === '') return asWritten(node)
    return h('a', { href, title: href, target: '_blank', rel: 'noopener noreferrer' }, children)
  }

  function one(node: RootContent, depth: number, inLink: boolean, startsAfterSpace: boolean): VNodeChild {
    if (depth > deepestShown) return asWritten(node)
    const inside = (startsBlock = false) => ('children' in node ? all(node.children, depth + 1, inLink, startsBlock) : [])

    switch (node.type) {
      case 'text':
        return highlight(node.value, me, startsAfterSpace)
      case 'paragraph':
        return h('p', inside(true))
      case 'code':
        // Focusable, so that the keyboard can scroll a long line into view.
        return h('pre', { tabindex: 0 }, [h('code', node.value)])
      case 'inlineCode':
        return h('code', node.value)
      case 'list':
        return node.ordered ? h('ol', { start: node.start ?? undefined }, inside()) : h('ul', inside())
      case 'listItem':
        return h('li', inside())
      case 'blockquote':
        return h('blockquote', inside())
      case 'emphasis':
        return h('em', inside())
      case 'strong':
        return h('strong', inside())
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
