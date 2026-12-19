import { marked } from "marked";
import sanitize from "sanitize-html";

export function reading(body: string) {
  if (!body) return "";
  return sanitize(marked.parse(body, { async: false }), {
    allowedTags: [
      "p",
      "br",
      "h2",
      "h3",
      "h4",
      "h5",
      "hr",
      "pre",
      "code",
      "strong",
      "em",
      "blockquote",
      "ul",
      "ol",
      "li",
      "a",
      "img",
      "table",
      "thead",
      "tbody",
      "td",
      "th",
      "tr",
      "sup",
      "sub",
      "del",
      "div",
    ],
    allowedAttributes: {
      a: ["href", "rel"],
      img: ["src", "alt", "loading"],
      ol: ["start"],
    },
    allowedSchemes: ["https"],
    allowProtocolRelative: false,
    transformTags: {
      a: (_tag, attrs) => ({
        tagName: "a",
        attribs: {
          href: attrs.href?.startsWith("https://") ? attrs.href : "",
          rel: "noopener noreferrer",
        },
      }),
      img: (_tag, attrs) => ({
        tagName: "img",
        attribs: {
          src: attrs.src,
          alt: attrs.alt || "Chapter diagram",
          loading: "lazy",
        },
      }),
    },
    exclusiveFilter: (frame) =>
      frame.tag === "img" &&
      !/^\/figures\/[0-9a-f]{64}$/.test(frame.attribs.src),
  });
}
